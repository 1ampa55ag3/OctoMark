package pdfengine

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/references"
	pdfcpuapi "github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

var ErrCancelled = errors.New("已取消导出")

type burnedPageJPEG struct {
	jpegBytes []byte
	pixelW    int
	pixelH    int
	pageW     float64
	pageH     float64
}

type auditRow struct {
	index        int
	recipient    string
	trackingCode string
	watermark    string
	fileName     string
	openPassword string
	exportedAt   string
}

// ExportSingle 导出单份防去除烧录 + AES-256 严格权限锁 PDF（原子写盘防坏档，绝不覆盖原文件）。
func ExportSingle(
	ctx context.Context,
	sourcePath string,
	destPath string,
	cfg WatermarkConfig,
	onProgress func(ExportProgress),
) (ExportResult, error) {
	started := time.Now()
	outPath, err := exportDocument(ctx, sourcePath, destPath, cfg, "", "", "", 0, 0, "", onProgress)
	if err != nil {
		return ExportResult{}, err
	}
	return ExportResult{
		OutputPaths: []string{outPath},
		Elapsed:     time.Since(started),
		TotalBytes:  fileSize(outPath),
	}, nil
}

// ExportBatch 批量溯源分发：支持追踪编号 #001…、一人一密独立密码及自动生成 UTF-8 BOM Excel 分发台账。
func ExportBatch(
	ctx context.Context,
	sourcePath string,
	destDir string,
	recipients []string,
	cfg WatermarkConfig,
	onProgress func(ExportProgress),
) (ExportResult, error) {
	started := time.Now()
	cleaned := deduplicate(recipients)
	if len(cleaned) == 0 {
		return ExportResult{}, errors.New("请至少保留一个已勾选的接收对象")
	}

	meta, err := SharedEngine().Inspect(sourcePath)
	if err != nil {
		return ExportResult{}, err
	}

	baseName := SanitizeFilename(strings.TrimSuffix(filepath.Base(sourcePath), filepath.Ext(sourcePath)), "document")
	totalUnits := len(cleaned) * meta.PageCount

	var outputs []string
	var ledger []auditRow
	var totalBytes int64

	for i, name := range cleaned {
		if ctx.Err() != nil {
			return ExportResult{}, ErrCancelled
		}
		code := ""
		if cfg.IncludeTrackingCode {
			code = fmt.Sprintf("#%03d", i+1)
		}
		overridePW := ""
		if cfg.PerRecipientPassword {
			overridePW = generateReadablePassword(6)
		}
		effectivePW := overridePW
		if effectivePW == "" {
			effectivePW = strings.TrimSpace(cfg.OpenPassword)
		}

		safeRec := SanitizeFilename(name, fmt.Sprintf("对象%d", i+1))
		suffix := ""
		if code != "" {
			suffix = "-" + strings.TrimPrefix(code, "#")
		}
		target := UniqueOutputPath(destDir, fmt.Sprintf("%s-%s%s", baseName, safeRec, suffix), sourcePath)
		prefix := fmt.Sprintf("[%d/%d %s] ", i+1, len(cleaned), name)

		outPath, err := exportDocument(
			ctx, sourcePath, target, cfg, name, code, overridePW,
			i*meta.PageCount, totalUnits, prefix, onProgress,
		)
		if err != nil {
			return ExportResult{}, err
		}
		outputs = append(outputs, outPath)
		totalBytes += fileSize(outPath)

		pwLabel := "无（直接阅读）"
		if effectivePW != "" {
			pwLabel = effectivePW
		}
		codeLabel := "-"
		if code != "" {
			codeLabel = code
		}
		ledger = append(ledger, auditRow{
			index:        i + 1,
			recipient:    name,
			trackingCode: codeLabel,
			watermark:    strings.Join(cfg.ResolvedLines(name, code), " / "),
			fileName:     filepath.Base(outPath),
			openPassword: pwLabel,
			exportedAt:   time.Now().Format("2006-01-02 15:04:05"),
		})
	}

	csvPath := ""
	if cfg.GenerateAuditCSV && len(ledger) > 0 {
		csvPath = filepath.Join(destDir, fmt.Sprintf("%s-分发台账_%s.csv", baseName, time.Now().Format("20060102_1504")))
		if err := writeAuditCSV(csvPath, ledger, cfg); err != nil {
			return ExportResult{}, err
		}
	}

	return ExportResult{
		OutputPaths: outputs,
		AuditCSV:    csvPath,
		Elapsed:     time.Since(started),
		TotalBytes:  totalBytes,
	}, nil
}

func exportDocument(
	ctx context.Context,
	sourcePath string,
	destPath string,
	cfg WatermarkConfig,
	recipient string,
	trackingCode string,
	overrideOpenPW string,
	unitOffset int,
	totalUnits int,
	labelPrefix string,
	onProgress func(ExportProgress),
) (string, error) {
	absSrc, _ := filepath.Abs(sourcePath)
	absDst, _ := filepath.Abs(destPath)
	finalPath := destPath
	if absSrc == absDst {
		base := strings.TrimSuffix(filepath.Base(destPath), filepath.Ext(destPath))
		finalPath = UniqueOutputPath(filepath.Dir(destPath), base+"-水印版", sourcePath)
	}

	parentDir := filepath.Dir(finalPath)
	if err := os.MkdirAll(parentDir, 0o755); err != nil {
		return "", fmt.Errorf("无法创建输出目录: %w", err)
	}

	// 1. 像素级渲染烧录每一页并编码为高质量 JPEG
	var pages []burnedPageJPEG
	err := SharedEngine().withOpenedDocument(sourcePath, func(inst pdfium.Pdfium, doc references.FPDF_DOCUMENT, pageCount int) error {
		effTotal := totalUnits
		if effTotal <= 0 {
			effTotal = pageCount
		}
		targetMax := cfg.Quality.TargetMaxPx()
		jpgQ := cfg.Quality.JPEGQuality()

		pages = make([]burnedPageJPEG, 0, pageCount)
		for i := 0; i < pageCount; i++ {
			if ctx.Err() != nil {
				return ErrCancelled
			}
			baseImg, pw, ph, err := renderDocPage(inst, doc, i, targetMax)
			if err != nil {
				return err
			}
			burned := ApplyWatermark(baseImg, pw, ph, cfg, recipient, trackingCode)

			var buf bytes.Buffer
			if err := jpeg.Encode(&buf, burned, &jpeg.Options{Quality: jpgQ}); err != nil {
				return fmt.Errorf("第 %d 页 JPEG 编码失败: %w", i+1, err)
			}
			pages = append(pages, burnedPageJPEG{
				jpegBytes: buf.Bytes(),
				pixelW:    burned.Bounds().Dx(),
				pixelH:    burned.Bounds().Dy(),
				pageW:     pw,
				pageH:     ph,
			})

			if onProgress != nil {
				onProgress(ExportProgress{
					Completed: unitOffset + i + 1,
					Total:     effTotal,
					Message:   fmt.Sprintf("%s%d / %d 页", labelPrefix, i+1, pageCount),
				})
			}
		}
		return nil
	})
	if err != nil {
		return "", err
	}

	// 2. 写入标准 PDF 1.7（1:1 保留每页原始 pt 尺寸，/DCTDecode 直通 JPEG 零重编）
	rawTmp := filepath.Join(parentDir, fmt.Sprintf(".octomark_raw_%d.pdf", time.Now().UnixNano()))
	finalTmp := filepath.Join(parentDir, fmt.Sprintf(".octomark_out_%d.pdf", time.Now().UnixNano()))
	defer os.Remove(rawTmp)
	defer os.Remove(finalTmp)

	if err := writeJPEGBackedPDF(rawTmp, pages, filepath.Base(sourcePath), recipient); err != nil {
		return "", err
	}

	// 3. 如启用权限锁或密码，调用 pdfcpu 进行原生 AES-256 严格权限加密
	openPW := strings.TrimSpace(overrideOpenPW)
	if openPW == "" {
		openPW = strings.TrimSpace(cfg.OpenPassword)
	}
	if cfg.LockPermissions || openPW != "" {
		ownerPW := generateStrongPassword(28)
		conf := model.NewAESConfiguration(openPW, ownerPW, 256)
		// 严格权限掩码：禁止修改、批注、复制提取；按需允许打印
		if cfg.AllowsPrinting {
			conf.Permissions = model.PermissionsPrint
		} else {
			conf.Permissions = model.PermissionsNone
		}
		if err := pdfcpuapi.EncryptFile(ctx, rawTmp, finalTmp, conf); err != nil {
			return "", fmt.Errorf("AES-256 加密失败: %w", err)
		}
	} else {
		if err := os.Rename(rawTmp, finalTmp); err != nil {
			return "", err
		}
	}

	// 4. 原子落盘至最终路径
	if err := os.Rename(finalTmp, finalPath); err != nil {
		return "", fmt.Errorf("保存最终文件失败: %w", err)
	}
	return finalPath, nil
}

// writeJPEGBackedPDF 生成规范的 PDF 1.7，直接以 /DCTDecode 嵌入每页烧录 JPEG，1:1 保留原页尺寸。
func writeJPEGBackedPDF(outPath string, pages []burnedPageJPEG, title, recipient string) error {
	var buf bytes.Buffer
	var offsets []int

	writeObj := func(id int, body []byte) {
		for len(offsets) <= id {
			offsets = append(offsets, 0)
		}
		offsets[id] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n", id)
		buf.Write(body)
		buf.WriteString("\nendobj\n")
	}

	buf.WriteString("%PDF-1.7\n%\xE2\xE3\xCF\xD3\n")

	// 对象规划：
	// 1 = Catalog, 2 = Pages, 3 = Info
	// 每页 i (0..N-1):
	//   pageObj    = 4 + i*3
	//   contentObj = 5 + i*3
	//   imageObj   = 6 + i*3
	var kids strings.Builder
	for i := range pages {
		if i > 0 {
			kids.WriteByte(' ')
		}
		fmt.Fprintf(&kids, "%d 0 R", 4+i*3)
	}

	writeObj(1, []byte("<< /Type /Catalog /Pages 2 0 R >>"))
	writeObj(2, []byte(fmt.Sprintf("<< /Type /Pages /Kids [ %s ] /Count %d >>", kids.String(), len(pages))))
	writeObj(3, []byte("<< /Creator (OctoMarkGo) /Producer (OctoMarkGo) >>"))

	for i, pg := range pages {
		pageObj := 4 + i*3
		contentObj := 5 + i*3
		imageObj := 6 + i*3

		pageDict := fmt.Sprintf(
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.3f %.3f] /Resources << /XObject << /Im0 %d 0 R >> >> /Contents %d 0 R >>",
			pg.pageW, pg.pageH, imageObj, contentObj,
		)
		writeObj(pageObj, []byte(pageDict))

		streamCmd := fmt.Sprintf("q %.3f 0 0 %.3f 0 0 cm /Im0 Do Q\n", pg.pageW, pg.pageH)
		contentBody := fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(streamCmd), streamCmd)
		writeObj(contentObj, []byte(contentBody))

		var imgObj bytes.Buffer
		fmt.Fprintf(&imgObj,
			"<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>\nstream\n",
			pg.pixelW, pg.pixelH, len(pg.jpegBytes),
		)
		imgObj.Write(pg.jpegBytes)
		imgObj.WriteString("\nendstream")
		writeObj(imageObj, imgObj.Bytes())
	}

	xrefPos := buf.Len()
	totalObjs := len(offsets)
	fmt.Fprintf(&buf, "xref\n0 %d\n", totalObjs)
	buf.WriteString("0000000000 65535 f \n")
	for id := 1; id < totalObjs; id++ {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offsets[id])
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R /Info 3 0 R >>\nstartxref\n%d\n%%%%EOF\n", totalObjs, xrefPos)

	return os.WriteFile(outPath, buf.Bytes(), 0o644)
}

func writeAuditCSV(outPath string, rows []auditRow, cfg WatermarkConfig) error {
	var protect []string
	if cfg.FlattenAntiRemoval {
		protect = append(protect, "像素烧录防去除")
	} else {
		protect = append(protect, "常规水印")
	}
	if cfg.LockPermissions {
		if cfg.AllowsPrinting {
			protect = append(protect, "AES-256禁改禁复制(可打印)")
		} else {
			protect = append(protect, "AES-256禁改禁复制禁打印")
		}
	}
	protectStr := strings.Join(protect, " + ")

	var sb strings.Builder
	sb.WriteString("\xEF\xBB\xBF") // UTF-8 BOM 确保 Excel 双击直开不乱码
	sb.WriteString("序号,接收对象,追踪编号,实际水印文案,输出文件名,阅读密码,防护策略,导出时间\r\n")
	for _, r := range rows {
		cols := []string{
			fmt.Sprintf("%d", r.index),
			csvCell(r.recipient),
			csvCell(r.trackingCode),
			csvCell(r.watermark),
			csvCell(r.fileName),
			csvCell(r.openPassword),
			csvCell(protectStr),
			csvCell(r.exportedAt),
		}
		sb.WriteString(strings.Join(cols, ",") + "\r\n")
	}
	return os.WriteFile(outPath, []byte(sb.String()), 0o644)
}

func csvCell(raw string) string {
	val := raw
	if len(val) > 0 && strings.ContainsRune("=+-@", rune(val[0])) {
		val = "'" + val
	}
	return `"` + strings.ReplaceAll(val, `"`, `""`) + `"`
}

func deduplicate(list []string) []string {
	seen := make(map[string]struct{}, len(list))
	var out []string
	for _, s := range list {
		t := strings.TrimSpace(s)
		if t == "" {
			continue
		}
		if _, ok := seen[t]; !ok {
			seen[t] = struct{}{}
			out = append(out, t)
		}
	}
	return out
}

func SanitizeFilename(raw, fallback string) string {
	replacer := strings.NewReplacer(
		"/", "_", "\\", "_", ":", "_", "?", "_",
		"%", "_", "*", "_", "|", "_", "\"", "_",
		"<", "_", ">", "_", "\r", "", "\n", "", "\t", " ",
	)
	cleaned := strings.Trim(strings.TrimSpace(replacer.Replace(raw)), ".")
	runes := []rune(cleaned)
	if len(runes) > 60 {
		cleaned = string(runes[:60])
	}
	if cleaned == "" {
		return fallback
	}
	return cleaned
}

func UniqueOutputPath(dir, preferredBase, avoidSource string) string {
	absAvoid, _ := filepath.Abs(avoidSource)
	candidate := filepath.Join(dir, preferredBase+".pdf")
	for n := 2; ; n++ {
		absCand, _ := filepath.Abs(candidate)
		_, err := os.Stat(candidate)
		if os.IsNotExist(err) && absCand != absAvoid {
			return candidate
		}
		candidate = filepath.Join(dir, fmt.Sprintf("%s_%d.pdf", preferredBase, n))
	}
}

func generateStrongPassword(n int) string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789!@#$%&*"
	return randomFromAlphabet(alphabet, n)
}

func generateReadablePassword(n int) string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	return randomFromAlphabet(alphabet, n)
}

func randomFromAlphabet(alphabet string, n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	out := make([]byte, n)
	for i, b := range buf {
		out[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(out)
}

func fileSize(path string) int64 {
	if fi, err := os.Stat(path); err == nil {
		return fi.Size()
	}
	return 0
}
