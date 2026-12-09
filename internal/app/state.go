package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/1ampa55ag3/OctoMark/internal/pdfengine"
)

type cachedPage struct {
	img    *image.RGBA
	wPt    float64
	hPt    float64
	loaded int64
}

// State 持有 OctoMarkGo 全应用的细粒度 Signal 状态与异步预览/导出引擎。
type State struct {
	uiCtx *ui.Context
	win   *mygo.Window

	// 文档状态
	docPath   *ui.Signal[string]
	docName   *ui.Signal[string]
	docMeta   *ui.Signal[string]
	pageCount *ui.Signal[int]
	pageIndex *ui.Signal[int]
	pageW     *ui.Signal[float64]
	pageH     *ui.Signal[float64]
	zoom      *ui.Signal[float64]
	dragOver  *ui.Signal[bool]

	// 预览位图（原子替换，绝不清空闪白）
	previewBmp *ui.Signal[*ui.Bitmap]
	previewErr *ui.Signal[string]

	// 分发模式与水印配置
	mode                 *ui.Signal[int] // 0 单份, 1 批量
	primaryText          *ui.Signal[string]
	includeDate          *ui.Signal[bool]
	includeSecondary     *ui.Signal[bool]
	secondaryText        *ui.Signal[string]
	includeTrackingCode  *ui.Signal[bool]
	generateAuditCSV     *ui.Signal[bool]
	perRecipientPassword *ui.Signal[bool]

	colorChoice  *ui.Signal[string]
	customColor  *ui.Signal[s.Color]
	fontName     *ui.Signal[string]
	fontOptions  []string
	opacity      *ui.Signal[float64] // 0.04 .. 0.45
	fontSize     *ui.Signal[float64] // 14 .. 48
	angleDegrees *ui.Signal[float64] // -45 .. 45
	density      *ui.Signal[int]     // 0 稀疏, 1 适中, 2 密集

	flattenAntiRemoval *ui.Signal[bool]
	lockPermissions    *ui.Signal[bool]
	advancedOpen       *ui.Signal[bool]
	allowsPrinting     *ui.Signal[bool]
	quality            *ui.Signal[int] // 0 轻量, 1 超清, 2 极清
	openPassword       *ui.Signal[string]

	// 分发历史记录
	historyDialogOpen *ui.Signal[bool]
	history           *ui.Signal[[]pdfengine.HistoryEntry]
	historyQuery      *ui.Signal[string]

	// 批量分发工作台
	batchDialogOpen   *ui.Signal[bool]
	recipients        *ui.Signal[[]pdfengine.BatchRecipient]
	previewRecipIndex *ui.Signal[int]
	pasteInput        *ui.Signal[string]
	newGroupTitle     *ui.Signal[string]
	presetGroups      *ui.Signal[[]pdfengine.PresetGroup]
	batchNotice       *ui.Signal[string]

	// 导出进度与结果
	exporting      *ui.Signal[bool]
	exportFraction *ui.Signal[float64]
	exportStatus   *ui.Signal[string]
	exportSummary  *ui.Signal[string]
	exportReveal   *ui.Signal[string]
	exportErr      *ui.Signal[string]

	// 内部并发控制
	cacheMu     sync.Mutex
	cacheDoc    string
	baseCache   map[int]cachedPage
	renderSeq   atomic.Uint64
	debounceMu  sync.Mutex
	debounceTmr *time.Timer

	exportMu     sync.Mutex
	exportCancel context.CancelFunc
}

func NewState() *State {
	def := pdfengine.DefaultConfig()
	return &State{
		docPath:   ui.NewSignal(""),
		docName:   ui.NewSignal(""),
		docMeta:   ui.NewSignal(""),
		pageCount: ui.NewSignal(0),
		pageIndex: ui.NewSignal(0),
		pageW:     ui.NewSignal(595.0),
		pageH:     ui.NewSignal(842.0),
		zoom:      ui.NewSignal(1.0),
		dragOver:  ui.NewSignal(false),

		previewBmp: ui.NewSignal[*ui.Bitmap](nil),
		previewErr: ui.NewSignal(""),

		mode:                 ui.NewSignal(int(pdfengine.ModeSingle)),
		primaryText:          ui.NewSignal(def.PrimaryText),
		includeDate:          ui.NewSignal(def.IncludeDate),
		includeSecondary:     ui.NewSignal(def.IncludeSecondary),
		secondaryText:        ui.NewSignal(def.SecondaryText),
		includeTrackingCode:  ui.NewSignal(def.IncludeTrackingCode),
		generateAuditCSV:     ui.NewSignal(def.GenerateAuditCSV),
		perRecipientPassword: ui.NewSignal(def.PerRecipientPassword),

		colorChoice:  ui.NewSignal(string(def.ColorChoice)),
		customColor:  ui.NewSignal(s.RGB(def.CustomColor.R, def.CustomColor.G, def.CustomColor.B)),
		fontName:     ui.NewSignal(def.FontName),
		fontOptions:  pdfengine.AvailableFontLabels(),
		opacity:      ui.NewSignal(def.Opacity),
		fontSize:     ui.NewSignal(def.FontSize),
		angleDegrees: ui.NewSignal(def.AngleDegrees),
		density:      ui.NewSignal(int(def.Density)),

		flattenAntiRemoval: ui.NewSignal(def.FlattenAntiRemoval),
		lockPermissions:    ui.NewSignal(def.LockPermissions),
		advancedOpen:       ui.NewSignal(false),
		allowsPrinting:     ui.NewSignal(def.AllowsPrinting),
		quality:            ui.NewSignal(int(def.Quality)),
		openPassword:       ui.NewSignal(def.OpenPassword),

		historyDialogOpen: ui.NewSignal(false),
		history:           ui.NewSignalFunc(pdfengine.LoadHistory(), nil),
		historyQuery:      ui.NewSignal(""),

		batchDialogOpen:   ui.NewSignal(false),
		recipients:        ui.NewSignalFunc([]pdfengine.BatchRecipient{}, nil),
		previewRecipIndex: ui.NewSignal(0),
		pasteInput:        ui.NewSignal(""),
		newGroupTitle:     ui.NewSignal(""),
		presetGroups:      ui.NewSignalFunc(pdfengine.LoadPresetGroups(), nil),
		batchNotice:       ui.NewSignal(""),

		exporting:      ui.NewSignal(false),
		exportFraction: ui.NewSignal(0.0),
		exportStatus:   ui.NewSignal(""),
		exportSummary:  ui.NewSignal(""),
		exportReveal:   ui.NewSignal(""),
		exportErr:      ui.NewSignal(""),

		baseCache: make(map[int]cachedPage),
	}
}

func (a *State) AttachWindow(w *mygo.Window) {
	a.win = w
}

func (a *State) postUI(fn func()) {
	if a.uiCtx != nil {
		a.uiCtx.Post(fn)
		return
	}
	if a.win != nil {
		a.win.Update(fn)
		return
	}
	fn()
}

// ConfigSnapshot 从 Signal 读取当前完整水印与安全配置（必须在主线程或初始化期间调用）。
func (a *State) ConfigSnapshot() pdfengine.WatermarkConfig {
	cc := a.customColor.Peek()
	return pdfengine.WatermarkConfig{
		PrimaryText:          a.primaryText.Peek(),
		IncludeDate:          a.includeDate.Peek(),
		IncludeSecondary:     a.includeSecondary.Peek(),
		SecondaryText:        a.secondaryText.Peek(),
		IncludeTrackingCode:  a.includeTrackingCode.Peek(),
		GenerateAuditCSV:     a.generateAuditCSV.Peek(),
		PerRecipientPassword: a.perRecipientPassword.Peek(),
		ColorChoice:          pdfengine.ColorChoice(a.colorChoice.Peek()),
		CustomColor:          color.RGBA{R: cc.R, G: cc.G, B: cc.B, A: 255},
		FontName:             a.fontName.Peek(),
		Opacity:              a.opacity.Peek(),
		FontSize:             a.fontSize.Peek(),
		AngleDegrees:         a.angleDegrees.Peek(),
		Density:              pdfengine.DensityPreset(a.density.Peek()),
		FlattenAntiRemoval:   a.flattenAntiRemoval.Peek(),
		Quality:              pdfengine.QualityPreset(a.quality.Peek()),
		LockPermissions:      a.lockPermissions.Peek(),
		AllowsPrinting:       a.allowsPrinting.Peek(),
		OpenPassword:         a.openPassword.Peek(),
	}
}

func (a *State) EnabledRecipients() []string {
	list := a.recipients.Peek()
	out := make([]string, 0, len(list))
	for _, r := range list {
		if r.Enabled && strings.TrimSpace(r.Name) != "" {
			out = append(out, strings.TrimSpace(r.Name))
		}
	}
	return out
}

func (a *State) ActivePreviewRecipient() (name string, tracking string) {
	if a.mode.Peek() != int(pdfengine.ModeBatch) {
		return "", ""
	}
	enabled := a.EnabledRecipients()
	if len(enabled) == 0 {
		return "示例对象", "#001"
	}
	idx := a.previewRecipIndex.Peek()
	if idx < 0 {
		idx = 0
	}
	if idx >= len(enabled) {
		idx = len(enabled) - 1
	}
	code := ""
	if a.includeTrackingCode.Peek() {
		code = fmt.Sprintf("#%03d", idx+1)
	}
	return enabled[idx], code
}

// SwitchMode 切换单份/批量模式并自动切换默认文案模板。
func (a *State) SwitchMode(m int) {
	prev := a.mode.Peek()
	if prev == m {
		return
	}
	a.mode.Set(m)
	curText := strings.TrimSpace(a.primaryText.Peek())
	if m == int(pdfengine.ModeBatch) {
		if curText == "" || curText == "内部资料 严禁外传" {
			a.primaryText.Set("仅供 {对象} 内部专阅")
		}
	} else {
		if curText == "" || curText == "仅供 {对象} 内部专阅" {
			a.primaryText.Set("内部资料 严禁外传")
		}
	}
	a.SchedulePreview(false)
}

func (a *State) ResetStyle() {
	def := pdfengine.DefaultConfig()
	a.colorChoice.Set(string(def.ColorChoice))
	a.customColor.Set(s.RGB(def.CustomColor.R, def.CustomColor.G, def.CustomColor.B))
	a.fontName.Set(def.FontName)
	a.opacity.Set(def.Opacity)
	a.fontSize.Set(def.FontSize)
	a.angleDegrees.Set(def.AngleDegrees)
	a.density.Set(int(def.Density))
	a.SchedulePreview(false)
}

// OpenPDFDialog 打开原生文件选择框导入 PDF。
func (a *State) OpenPDFDialog() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:      a.win,
			Title:       "选择需要加水印加密的 PDF 文件",
			ButtonLabel: "打开 PDF",
			Filters: []mygo.FileFilter{
				{Name: "PDF 文档", Extensions: []string{"pdf"}},
			},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.LoadDocumentAsync(paths[0])
	}()
}

// LoadDocumentAsync 后台检查并加载 PDF，安全更新 UI 状态。
func (a *State) LoadDocumentAsync(path string) {
	path = strings.TrimSpace(path)
	if path == "" {
		return
	}
	if !strings.EqualFold(filepath.Ext(path), ".pdf") {
		a.postUI(func() {
			a.previewErr.Set("仅支持导入 .pdf 格式文件")
		})
		return
	}
	go func() {
		meta, err := pdfengine.SharedEngine().Inspect(path)
		if err != nil {
			a.postUI(func() {
				a.previewErr.Set(err.Error())
			})
			return
		}
		a.cacheMu.Lock()
		a.cacheDoc = path
		a.baseCache = make(map[int]cachedPage)
		a.cacheMu.Unlock()

		metaLine := fmt.Sprintf("%d 页 · %s · %d × %d pt",
			meta.PageCount,
			pdfengine.FormatBytes(meta.FileSize),
			int(meta.FirstW+0.5),
			int(meta.FirstH+0.5),
		)
		a.postUI(func() {
			a.docPath.Set(path)
			a.docName.Set(filepath.Base(path))
			a.docMeta.Set(metaLine)
			a.pageCount.Set(meta.PageCount)
			a.pageIndex.Set(0)
			a.pageW.Set(meta.FirstW)
			a.pageH.Set(meta.FirstH)
			a.zoom.Set(1.0)
			a.previewErr.Set("")
			a.exportSummary.Set("")
			a.exportReveal.Set("")
			a.exportErr.Set("")
			a.SchedulePreview(false)
		})
	}()
}

// LoadDocumentSync 同步加载文档并渲染首页（用于 --qa-ui 无头截图测试）。
func (a *State) LoadDocumentSync(path string) error {
	meta, err := pdfengine.SharedEngine().Inspect(path)
	if err != nil {
		return err
	}
	base, wPt, hPt, err := pdfengine.SharedEngine().RenderPage(path, 0, 1500)
	if err != nil {
		return err
	}
	a.cacheMu.Lock()
	a.cacheDoc = path
	a.baseCache = map[int]cachedPage{
		0: {img: base, wPt: wPt, hPt: hPt, loaded: time.Now().UnixNano()},
	}
	a.cacheMu.Unlock()

	a.docPath.Set(path)
	a.docName.Set(filepath.Base(path))
	a.docMeta.Set(fmt.Sprintf("%d 页 · %s · %d × %d pt",
		meta.PageCount,
		pdfengine.FormatBytes(meta.FileSize),
		int(meta.FirstW+0.5),
		int(meta.FirstH+0.5),
	))
	a.pageCount.Set(meta.PageCount)
	a.pageIndex.Set(0)
	a.pageW.Set(wPt)
	a.pageH.Set(hPt)

	cfg := a.ConfigSnapshot()
	recip, code := a.ActivePreviewRecipient()
	burned := pdfengine.ApplyWatermark(base, wPt, hPt, cfg, recip, code)
	a.previewBmp.Set(ui.NewBitmap(burned))
	return nil
}

// SchedulePreview 调度后台零闪烁预览合成（滑块拖动时防抖 35ms，翻页/切色立即执行）。
func (a *State) SchedulePreview(debounce bool) {
	path := a.docPath.Peek()
	if path == "" {
		return
	}
	pageIdx := a.pageIndex.Peek()
	cfg := a.ConfigSnapshot()
	recip, code := a.ActivePreviewRecipient()
	seq := a.renderSeq.Add(1)

	run := func() {
		if a.renderSeq.Load() != seq {
			return
		}
		base, wPt, hPt, err := a.getCachedBasePage(path, pageIdx)
		if err != nil {
			a.postUI(func() {
				if a.renderSeq.Load() == seq {
					a.previewErr.Set(err.Error())
				}
			})
			return
		}
		if a.renderSeq.Load() != seq {
			return
		}
		burned := pdfengine.ApplyWatermark(base, wPt, hPt, cfg, recip, code)
		if a.renderSeq.Load() != seq {
			return
		}
		bmp := ui.NewBitmap(burned)
		a.postUI(func() {
			if a.renderSeq.Load() == seq {
				a.pageW.Set(wPt)
				a.pageH.Set(hPt)
				a.previewErr.Set("")
				a.previewBmp.Set(bmp)
			}
		})
	}

	a.debounceMu.Lock()
	if a.debounceTmr != nil {
		a.debounceTmr.Stop()
		a.debounceTmr = nil
	}
	if debounce {
		a.debounceTmr = time.AfterFunc(35*time.Millisecond, func() { go run() })
		a.debounceMu.Unlock()
		return
	}
	a.debounceMu.Unlock()
	go run()
}

func (a *State) getCachedBasePage(path string, pageIdx int) (*image.RGBA, float64, float64, error) {
	a.cacheMu.Lock()
	if a.cacheDoc == path {
		if hit, ok := a.baseCache[pageIdx]; ok {
			hit.loaded = time.Now().UnixNano()
			a.baseCache[pageIdx] = hit
			a.cacheMu.Unlock()
			return hit.img, hit.wPt, hit.hPt, nil
		}
	}
	a.cacheMu.Unlock()

	img, wPt, hPt, err := pdfengine.SharedEngine().RenderPage(path, pageIdx, 1600)
	if err != nil {
		return nil, 0, 0, err
	}

	a.cacheMu.Lock()
	if a.cacheDoc == path {
		if len(a.baseCache) >= 8 {
			oldestK := -1
			var oldestT int64 = 1<<63 - 1
			for k, v := range a.baseCache {
				if v.loaded < oldestT {
					oldestT = v.loaded
					oldestK = k
				}
			}
			if oldestK >= 0 {
				delete(a.baseCache, oldestK)
			}
		}
		a.baseCache[pageIdx] = cachedPage{
			img:    img,
			wPt:    wPt,
			hPt:    hPt,
			loaded: time.Now().UnixNano(),
		}
	}
	a.cacheMu.Unlock()
	return img, wPt, hPt, nil
}

func (a *State) PrevPage() {
	cur := a.pageIndex.Peek()
	if cur > 0 {
		a.pageIndex.Set(cur - 1)
		a.SchedulePreview(false)
	}
}

func (a *State) NextPage() {
	cur := a.pageIndex.Peek()
	if cur+1 < a.pageCount.Peek() {
		a.pageIndex.Set(cur + 1)
		a.SchedulePreview(false)
	}
}

func (a *State) ZoomIn() {
	z := a.zoom.Peek() + 0.25
	if z > 2.5 {
		z = 2.5
	}
	a.zoom.Set(z)
}

func (a *State) ZoomOut() {
	z := a.zoom.Peek() - 0.25
	if z < 0.75 {
		z = 0.75
	}
	a.zoom.Set(z)
}

func (a *State) ResetZoom() {
	a.zoom.Set(1.0)
}

// --- 批量分发工作台操作 ---

func (a *State) AppendParsedRecipients(raw string) int {
	names := pdfengine.ParseRecipients(raw)
	if len(names) == 0 {
		a.batchNotice.Set("未解析到有效接收对象")
		return 0
	}
	existing := a.recipients.Peek()
	seen := make(map[string]struct{}, len(existing))
	for _, r := range existing {
		seen[r.Name] = struct{}{}
	}
	added := 0
	next := make([]pdfengine.BatchRecipient, len(existing))
	copy(next, existing)
	for _, n := range names {
		if _, dup := seen[n]; dup {
			continue
		}
		seen[n] = struct{}{}
		next = append(next, pdfengine.BatchRecipient{
			ID:      newID(),
			Name:    n,
			Enabled: true,
		})
		added++
	}
	a.recipients.Set(next)
	a.clampPreviewRecipient()
	if added == 0 {
		a.batchNotice.Set("名单中的对象均已存在（已自动去重）")
	} else {
		a.batchNotice.Set(fmt.Sprintf("已加入 %d 位接收对象", added))
	}
	a.SchedulePreview(false)
	return added
}

func (a *State) PasteRecipientsFromClipboard() {
	go func() {
		txt := mygo.Clipboard.ReadText()
		a.postUI(func() {
			if strings.TrimSpace(txt) == "" {
				a.batchNotice.Set("剪贴板中没有文本内容")
				return
			}
			a.AppendParsedRecipients(txt)
		})
	}()
}

func (a *State) ImportRecipientsFile() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:      a.win,
			Title:       "导入接收对象名单（TXT / CSV）",
			ButtonLabel: "导入名单",
			Filters: []mygo.FileFilter{
				{Name: "名单文件", Extensions: []string{"txt", "csv"}},
			},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		raw, err := os.ReadFile(paths[0])
		if err != nil {
			a.postUI(func() { a.batchNotice.Set("读取文件失败: " + err.Error()) })
			return
		}
		a.postUI(func() {
			a.AppendParsedRecipients(string(raw))
		})
	}()
}

func (a *State) ToggleRecipient(id string) {
	list := a.recipients.Peek()
	next := make([]pdfengine.BatchRecipient, len(list))
	for i, r := range list {
		if r.ID == id {
			r.Enabled = !r.Enabled
		}
		next[i] = r
	}
	a.recipients.Set(next)
	a.clampPreviewRecipient()
	a.SchedulePreview(false)
}

func (a *State) RemoveRecipient(id string) {
	list := a.recipients.Peek()
	next := make([]pdfengine.BatchRecipient, 0, len(list))
	for _, r := range list {
		if r.ID != id {
			next = append(next, r)
		}
	}
	a.recipients.Set(next)
	a.clampPreviewRecipient()
	a.SchedulePreview(false)
}

func (a *State) SetAllRecipientsEnabled(on bool) {
	list := a.recipients.Peek()
	next := make([]pdfengine.BatchRecipient, len(list))
	for i, r := range list {
		r.Enabled = on
		next[i] = r
	}
	a.recipients.Set(next)
	a.clampPreviewRecipient()
	a.SchedulePreview(false)
}

func (a *State) ClearRecipients() {
	a.recipients.Set([]pdfengine.BatchRecipient{})
	a.previewRecipIndex.Set(0)
	a.batchNotice.Set("已清空名单")
	a.SchedulePreview(false)
}

func (a *State) SaveCurrentAsPresetGroup() {
	title := strings.TrimSpace(a.newGroupTitle.Peek())
	names := a.EnabledRecipients()
	if len(names) == 0 {
		a.batchNotice.Set("请先添加并勾选至少一位接收对象")
		return
	}
	if title == "" {
		title = fmt.Sprintf("常用组 %s", time.Now().Format("0102-1504"))
	}
	groups := a.presetGroups.Peek()
	next := append([]pdfengine.PresetGroup{{
		ID:    newID(),
		Title: title,
		Names: names,
	}}, groups...)
	a.presetGroups.Set(next)
	a.newGroupTitle.Set("")
	pdfengine.SavePresetGroups(next)
	a.batchNotice.Set("已保存本地名单组「" + title + "」")
}

func (a *State) LoadPresetGroup(id string) {
	for _, g := range a.presetGroups.Peek() {
		if g.ID == id {
			a.AppendParsedRecipients(strings.Join(g.Names, "\n"))
			a.batchNotice.Set("已载入名单组「" + g.Title + "」")
			return
		}
	}
}

func (a *State) DeletePresetGroup(id string) {
	groups := a.presetGroups.Peek()
	next := make([]pdfengine.PresetGroup, 0, len(groups))
	for _, g := range groups {
		if g.ID != id {
			next = append(next, g)
		}
	}
	a.presetGroups.Set(next)
	pdfengine.SavePresetGroups(next)
}

func (a *State) StepPreviewRecipient(delta int) {
	enabled := a.EnabledRecipients()
	if len(enabled) == 0 {
		return
	}
	cur := a.previewRecipIndex.Peek()
	next := (cur + delta + len(enabled)) % len(enabled)
	a.previewRecipIndex.Set(next)
	a.SchedulePreview(false)
}

func (a *State) clampPreviewRecipient() {
	enabled := a.EnabledRecipients()
	if len(enabled) == 0 {
		a.previewRecipIndex.Set(0)
		return
	}
	cur := a.previewRecipIndex.Peek()
	if cur >= len(enabled) {
		a.previewRecipIndex.Set(len(enabled) - 1)
	}
}

// --- 导出执行 ---

func (a *State) TriggerExport() {
	if a.exporting.Peek() {
		return
	}
	src := a.docPath.Peek()
	if src == "" {
		a.OpenPDFDialog()
		return
	}
	cfg := a.ConfigSnapshot()
	mode := a.mode.Peek()
	baseName := pdfengine.SanitizeFilename(strings.TrimSuffix(filepath.Base(src), filepath.Ext(src)), "document")
	srcDir := filepath.Dir(src)

	if mode == int(pdfengine.ModeBatch) {
		enabled := a.EnabledRecipients()
		if len(enabled) == 0 {
			a.batchDialogOpen.Set(true)
			return
		}
		go func() {
			dirs, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
				Parent:            a.win,
				Title:             fmt.Sprintf("选择批量输出目录（共 %d 份）", len(enabled)),
				DefaultPath:       srcDir,
				ButtonLabel:       "导出到此目录",
				Directory:         true,
				CreateDirectories: true,
			})
			if err != nil || len(dirs) == 0 {
				return
			}
			a.runBatchExport(src, dirs[0], enabled, cfg)
		}()
		return
	}

	go func() {
		dest, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:            a.win,
			Title:             "导出防去除水印加密 PDF",
			DefaultPath:       filepath.Join(srcDir, baseName+"-水印版.pdf"),
			ButtonLabel:       "导出 PDF",
			CreateDirectories: true,
			Filters: []mygo.FileFilter{
				{Name: "PDF 文档", Extensions: []string{"pdf"}},
			},
		})
		if err != nil || strings.TrimSpace(dest) == "" {
			return
		}
		if !strings.EqualFold(filepath.Ext(dest), ".pdf") {
			dest += ".pdf"
		}
		a.runSingleExport(src, dest, cfg)
	}()
}

func (a *State) runSingleExport(src, dest string, cfg pdfengine.WatermarkConfig) {
	ctx, cancel := context.WithCancel(context.Background())
	a.exportMu.Lock()
	a.exportCancel = cancel
	a.exportMu.Unlock()

	a.postUI(func() {
		a.exporting.Set(true)
		a.exportFraction.Set(0)
		a.exportStatus.Set("正在准备页面…")
		a.exportSummary.Set("")
		a.exportReveal.Set("")
		a.exportErr.Set("")
	})

	res, err := pdfengine.ExportSingle(ctx, src, dest, cfg, func(p pdfengine.ExportProgress) {
		a.postUI(func() {
			a.exportFraction.Set(p.Fraction())
			a.exportStatus.Set(p.Message)
		})
	})

	a.exportMu.Lock()
	a.exportCancel = nil
	a.exportMu.Unlock()

	a.postUI(func() {
		a.exporting.Set(false)
		if err != nil {
			a.exportErr.Set(err.Error())
			return
		}
		a.exportFraction.Set(1)
		a.exportSummary.Set(fmt.Sprintf("已导出 · %s · %.1fs", pdfengine.FormatBytes(res.TotalBytes), res.Elapsed.Seconds()))
		if len(res.OutputPaths) > 0 {
			a.exportReveal.Set(res.OutputPaths[0])
		}
		a.recordHistory(src, pdfengine.ModeSingle, nil, cfg, res)
	})
}

func (a *State) runBatchExport(src, dir string, recipients []string, cfg pdfengine.WatermarkConfig) {
	ctx, cancel := context.WithCancel(context.Background())
	a.exportMu.Lock()
	a.exportCancel = cancel
	a.exportMu.Unlock()

	a.postUI(func() {
		a.exporting.Set(true)
		a.exportFraction.Set(0)
		a.exportStatus.Set("正在准备批量分发…")
		a.exportSummary.Set("")
		a.exportReveal.Set("")
		a.exportErr.Set("")
	})

	res, err := pdfengine.ExportBatch(ctx, src, dir, recipients, cfg, func(p pdfengine.ExportProgress) {
		a.postUI(func() {
			a.exportFraction.Set(p.Fraction())
			a.exportStatus.Set(p.Message)
		})
	})

	a.exportMu.Lock()
	a.exportCancel = nil
	a.exportMu.Unlock()

	a.postUI(func() {
		a.exporting.Set(false)
		if err != nil {
			a.exportErr.Set(err.Error())
			return
		}
		a.exportFraction.Set(1)
		extra := ""
		if res.AuditCSV != "" {
			extra = " + 分发台账"
		}
		a.exportSummary.Set(fmt.Sprintf("已导出 %d 份%s · %s · %.1fs",
			len(res.OutputPaths), extra, pdfengine.FormatBytes(res.TotalBytes), res.Elapsed.Seconds()))
		if res.AuditCSV != "" {
			a.exportReveal.Set(res.AuditCSV)
		} else if len(res.OutputPaths) > 0 {
			a.exportReveal.Set(res.OutputPaths[0])
		}
		a.recordHistory(src, pdfengine.ModeBatch, recipients, cfg, res)
	})
}

func (a *State) CancelExport() {
	a.exportMu.Lock()
	c := a.exportCancel
	a.exportMu.Unlock()
	if c != nil {
		c()
	}
}

func (a *State) RevealExported() {
	a.RevealPath(a.exportReveal.Peek())
}

func (a *State) RevealPath(p string) {
	if p != "" {
		mygo.Shell.ShowItemInFolder(p)
	}
}

func (a *State) recordHistory(src string, mode pdfengine.DistributionMode, recipients []string, cfg pdfengine.WatermarkConfig, res pdfengine.ExportResult) {
	// 出于隐私考虑，历史快照不保存明文打开密码
	safeCfg := cfg
	safeCfg.OpenPassword = ""

	sampleRecip := ""
	sampleCode := ""
	if mode == pdfengine.ModeBatch && len(recipients) > 0 {
		sampleRecip = recipients[0]
		if cfg.IncludeTrackingCode {
			sampleCode = "#001"
		}
	}
	preview := strings.Join(cfg.ResolvedLines(sampleRecip, sampleCode), " · ")

	entry := pdfengine.HistoryEntry{
		ID:                   newID(),
		Timestamp:            time.Now(),
		SourceName:           filepath.Base(src),
		SourcePath:           src,
		Mode:                 mode,
		Recipients:           recipients,
		WatermarkPreview:     preview,
		OutputPaths:          res.OutputPaths,
		AuditCSV:             res.AuditCSV,
		TotalBytes:           res.TotalBytes,
		ElapsedMs:            res.Elapsed.Milliseconds(),
		PerRecipientPassword: mode == pdfengine.ModeBatch && cfg.PerRecipientPassword,
		Config:               safeCfg,
	}
	cur := a.history.Peek()
	next := append([]pdfengine.HistoryEntry{entry}, cur...)
	a.history.Set(next)
	pdfengine.SaveHistory(next)
}

func (a *State) ApplyHistoryEntry(entry pdfengine.HistoryEntry) {
	cfg := entry.Config
	a.mode.Set(int(entry.Mode))
	a.primaryText.Set(cfg.PrimaryText)
	a.includeDate.Set(cfg.IncludeDate)
	a.includeSecondary.Set(cfg.IncludeSecondary)
	a.secondaryText.Set(cfg.SecondaryText)
	a.includeTrackingCode.Set(cfg.IncludeTrackingCode)
	a.generateAuditCSV.Set(cfg.GenerateAuditCSV)
	a.perRecipientPassword.Set(cfg.PerRecipientPassword)

	if cfg.ColorChoice != "" {
		a.colorChoice.Set(string(cfg.ColorChoice))
	}
	if cfg.CustomColor.A > 0 {
		a.customColor.Set(s.RGB(cfg.CustomColor.R, cfg.CustomColor.G, cfg.CustomColor.B))
	}
	if cfg.FontName != "" {
		a.fontName.Set(cfg.FontName)
	} else {
		a.fontName.Set(pdfengine.FontAutoLabel)
	}
	if cfg.Opacity >= 0.04 && cfg.Opacity <= 0.45 {
		a.opacity.Set(cfg.Opacity)
	}
	if cfg.FontSize >= 14 && cfg.FontSize <= 48 {
		a.fontSize.Set(cfg.FontSize)
	}
	if cfg.AngleDegrees >= -45 && cfg.AngleDegrees <= 45 {
		a.angleDegrees.Set(cfg.AngleDegrees)
	}
	a.density.Set(int(cfg.Density))
	a.flattenAntiRemoval.Set(cfg.FlattenAntiRemoval)
	a.quality.Set(int(cfg.Quality))
	a.lockPermissions.Set(cfg.LockPermissions)
	a.allowsPrinting.Set(cfg.AllowsPrinting)

	if entry.Mode == pdfengine.ModeBatch && len(entry.Recipients) > 0 {
		list := make([]pdfengine.BatchRecipient, 0, len(entry.Recipients))
		for _, n := range entry.Recipients {
			list = append(list, pdfengine.BatchRecipient{
				ID:      newID(),
				Name:    n,
				Enabled: true,
			})
		}
		a.recipients.Set(list)
		a.previewRecipIndex.Set(0)
	}
	a.historyDialogOpen.Set(false)
	a.SchedulePreview(false)
}

func (a *State) DeleteHistoryEntry(id string) {
	cur := a.history.Peek()
	next := make([]pdfengine.HistoryEntry, 0, len(cur))
	for _, h := range cur {
		if h.ID != id {
			next = append(next, h)
		}
	}
	a.history.Set(next)
	pdfengine.SaveHistory(next)
}

func (a *State) ClearHistory() {
	a.history.Set([]pdfengine.HistoryEntry{})
	pdfengine.SaveHistory(nil)
}

func (a *State) OpenBatchDialogForQA() {
	a.batchDialogOpen.Set(true)
}

func (a *State) OpenHistoryDialogForQA() {
	if len(a.history.Peek()) == 0 {
		a.history.Set([]pdfengine.HistoryEntry{
			{
				ID:                   "qa-1",
				Timestamp:            time.Now().Add(-15 * time.Minute),
				SourceName:           "2026年度技术白皮书.pdf",
				Mode:                 pdfengine.ModeBatch,
				Recipients:           []string{"研发部 张三", "产品部 李四", "市场部 王五"},
				WatermarkPreview:     "仅供 研发部 张三 内部专阅 · #001 · 2026.12.09",
				TotalBytes:           14_800_000,
				PerRecipientPassword: true,
				Config:               pdfengine.DefaultConfig(),
			},
			{
				ID:               "qa-2",
				Timestamp:        time.Now().Add(-3 * time.Hour),
				SourceName:       "季度架构评审报告.pdf",
				Mode:             pdfengine.ModeSingle,
				WatermarkPreview: "内部资料 严禁外传 · 2026.12.09",
				TotalBytes:       5_420_000,
				Config:           pdfengine.DefaultConfig(),
			},
		})
	}
	a.historyDialogOpen.Set(true)
}

func newID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
