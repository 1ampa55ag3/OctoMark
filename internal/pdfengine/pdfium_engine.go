package pdfengine

import (
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/references"
	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/webassembly"
)

var (
	ErrLockedPDF  = errors.New("源 PDF 受打开密码保护，请先解锁后再加水印")
	ErrCorruptPDF = errors.New("无法读取源 PDF 文件，请确认文件完整且未损坏")
	ErrEmptyPDF   = errors.New("源 PDF 不包含任何页面")
)

type DocumentMeta struct {
	Path      string
	PageCount int
	FileSize  int64
	FirstW    float64
	FirstH    float64
}

// Engine 封装纯 Go WebAssembly (wazero) PDFium 实例池，零 cgo、跨 macOS/Windows/Linux。
type Engine struct {
	mu   sync.Mutex
	pool pdfium.Pool
	inst pdfium.Pdfium
}

var (
	globalEngine     *Engine
	globalEngineOnce sync.Once
)

func SharedEngine() *Engine {
	globalEngineOnce.Do(func() {
		globalEngine = &Engine{}
	})
	return globalEngine
}

func (e *Engine) ensureReady() (pdfium.Pdfium, error) {
	if e.inst != nil {
		return e.inst, nil
	}
	// 显式使用 io.Discard 替代默认 os.Stdout/os.Stderr：
	// 在 Windows GUI (-H=windowsgui) 子系统下进程无控制台句柄，
	// 传 os.Stdout 会触发 wazero GetFileType /dev/stdout: The handle is invalid 报错。
	pool, err := webassembly.Init(webassembly.Config{
		MinIdle:  1,
		MaxIdle:  1,
		MaxTotal: 1,
		Stdout:   io.Discard,
		Stderr:   io.Discard,
	})
	if err != nil {
		return nil, fmt.Errorf("初始化内置 PDFium WASM 引擎失败: %w", err)
	}
	inst, err := pool.GetInstance(time.Second * 30)
	if err != nil {
		_ = pool.Close()
		return nil, fmt.Errorf("获取 PDFium 实例失败: %w", err)
	}
	e.pool = pool
	e.inst = inst
	return inst, nil
}

func (e *Engine) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.inst != nil {
		_ = e.inst.Close()
		e.inst = nil
	}
	if e.pool != nil {
		_ = e.pool.Close()
		e.pool = nil
	}
}

func (e *Engine) Inspect(path string) (DocumentMeta, error) {
	info, err := os.Stat(path)
	if err != nil {
		return DocumentMeta{}, ErrCorruptPDF
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) < 8 {
		return DocumentMeta{}, ErrCorruptPDF
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	inst, err := e.ensureReady()
	if err != nil {
		return DocumentMeta{}, err
	}

	doc, err := inst.OpenDocument(&requests.OpenDocument{File: &data})
	if err != nil {
		if isPasswordError(err) {
			return DocumentMeta{}, ErrLockedPDF
		}
		return DocumentMeta{}, ErrCorruptPDF
	}
	defer inst.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: doc.Document})

	cntRes, err := inst.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: doc.Document})
	if err != nil || cntRes.PageCount <= 0 {
		return DocumentMeta{}, ErrEmptyPDF
	}

	szRes, err := inst.FPDF_GetPageSizeByIndex(&requests.FPDF_GetPageSizeByIndex{
		Document: doc.Document,
		Index:    0,
	})
	w, h := 595.0, 842.0
	if err == nil && szRes.Width > 0 && szRes.Height > 0 {
		w, h = szRes.Width, szRes.Height
	}

	return DocumentMeta{
		Path:      path,
		PageCount: cntRes.PageCount,
		FileSize:  info.Size(),
		FirstW:    w,
		FirstH:    h,
	}, nil
}

// RenderPage 渲染指定页为干净 *image.RGBA 及逻辑尺寸（pt），内置 16M 像素面积上限防 OOM。
func (e *Engine) RenderPage(path string, pageIndex int, targetMaxPx float64) (*image.RGBA, float64, float64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, 0, ErrCorruptPDF
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	inst, err := e.ensureReady()
	if err != nil {
		return nil, 0, 0, err
	}

	doc, err := inst.OpenDocument(&requests.OpenDocument{File: &data})
	if err != nil {
		if isPasswordError(err) {
			return nil, 0, 0, ErrLockedPDF
		}
		return nil, 0, 0, ErrCorruptPDF
	}
	defer inst.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: doc.Document})

	return renderDocPage(inst, doc.Document, pageIndex, targetMaxPx)
}

func (e *Engine) withOpenedDocument(path string, fn func(inst pdfium.Pdfium, doc references.FPDF_DOCUMENT, pageCount int) error) error {
	data, err := os.ReadFile(path)
	if err != nil || len(data) < 8 {
		return ErrCorruptPDF
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	inst, err := e.ensureReady()
	if err != nil {
		return err
	}

	doc, err := inst.OpenDocument(&requests.OpenDocument{File: &data})
	if err != nil {
		if isPasswordError(err) {
			return ErrLockedPDF
		}
		return ErrCorruptPDF
	}
	defer inst.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: doc.Document})

	cntRes, err := inst.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: doc.Document})
	if err != nil || cntRes.PageCount <= 0 {
		return ErrEmptyPDF
	}
	return fn(inst, doc.Document, cntRes.PageCount)
}

func renderDocPage(inst pdfium.Pdfium, doc references.FPDF_DOCUMENT, pageIndex int, targetMaxPx float64) (*image.RGBA, float64, float64, error) {
	szRes, err := inst.FPDF_GetPageSizeByIndex(&requests.FPDF_GetPageSizeByIndex{
		Document: doc,
		Index:    pageIndex,
	})
	pageW, pageH := 595.0, 842.0
	if err == nil && szRes.Width > 0 && szRes.Height > 0 {
		pageW, pageH = szRes.Width, szRes.Height
	}
	dpi := ComputeSafeDPI(pageW, pageH, targetMaxPx)

	res, err := inst.RenderPageInDPI(&requests.RenderPageInDPI{
		DPI: dpi,
		Page: requests.Page{
			ByIndex: &requests.PageByIndex{
				Document: doc,
				Index:    pageIndex,
			},
		},
	})
	if err != nil {
		return nil, 0, 0, fmt.Errorf("第 %d 页渲染失败: %w", pageIndex+1, err)
	}
	defer res.Cleanup()

	if res.Result.Image == nil {
		return nil, 0, 0, fmt.Errorf("第 %d 页渲染结果为空", pageIndex+1)
	}
	// 深拷贝脱离 WASM 缓冲，确保 Cleanup() 后安全使用
	src := res.Result.Image
	cp := image.NewRGBA(image.Rect(0, 0, src.Bounds().Dx(), src.Bounds().Dy()))
	copy(cp.Pix, src.Pix)
	return cp, pageW, pageH, nil
}

// ComputeSafeDPI 根据页面 pt 尺寸和最大目标像素计算安全渲染 DPI（含 16M 像素上限防 OOM）。
func ComputeSafeDPI(pageW, pageH, targetMaxPx float64) int {
	if pageW <= 1 || math.IsNaN(pageW) || math.IsInf(pageW, 0) {
		pageW = 595
	}
	if pageH <= 1 || math.IsNaN(pageH) || math.IsInf(pageH, 0) {
		pageH = 842
	}
	maxSide := math.Max(pageW, pageH)
	scale := targetMaxPx / maxSide
	if scale < 1.1 {
		scale = 1.1
	}
	if scale > 3.0 {
		scale = 3.0
	}
	const maxArea = 16_000_000.0
	if (pageW*scale)*(pageH*scale) > maxArea {
		scale = math.Sqrt(maxArea / (pageW * pageH))
	}
	dpi := int(math.Round(72.0 * scale))
	if dpi < 72 {
		dpi = 72
	}
	if dpi > 240 {
		dpi = 240
	}
	return dpi
}

func isPasswordError(err error) bool {
	if err == nil {
		return false
	}
	low := strings.ToLower(err.Error())
	return strings.Contains(low, "password")
}
