package app

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *State) buildPreviewPane() {
	ui.Column().
		OnFileDragOver(func(over bool) { a.dragOver.Set(over) }).
		OnFileDrop(func(files []string) {
			a.dragOver.Set(false)
			if len(files) > 0 {
				a.LoadDocumentAsync(files[0])
			}
		}).
		Style(
			s.Grow(1),
			s.Height(s.Fill),
			s.Background(stageBG),
		).Children(func() {
		// 1. 顶部文档信息栏（专注展示当前文档名与规格，绝不放软件名或重复导出按钮）
		a.buildPreviewTopBar()

		// 2. 主预览画布 + 底部悬浮 Liquid Glass 控制岛
		ui.ZStack().Style(
			s.Grow(1),
			s.Width(s.Fill),
			s.Overflow(s.Clip),
		).Children(func() {
			// 底层：空状态欢迎页 OR 实时文档画布
			ui.Show(func() bool { return a.docPath.Get() == "" }, func() {
				a.buildEmptyWelcomeStage()
			}, func() {
				a.buildDocumentCanvas()
			})

			// 拖入 PDF 高亮反馈层
			ui.Show(a.dragOver.Get, func() {
				ui.Box().Style(
					s.Position(s.Absolute),
					s.Insets(16),
					s.Radius(16),
					s.Background(s.RGBA(0, 173, 216, 0.08)),
					s.BorderWidth(2),
					s.BorderColor(goCyan),
					s.Align(s.Center),
					s.Justify(s.Center),
				).Children(func() {
					ui.Box().Style(
						s.Padding(12, 22),
						s.Radius(12),
					).Material(glass.Glass{
						Style:   glass.Regular,
						Clarity: 0.25,
					}).Children(func() {
						ui.Text("松开以导入 PDF 文档").Style(
							s.FontSize(14),
							s.FontWeight(s.Semibold),
							s.TextColor(goCyanDeep),
						)
					})
				})
			})

			// 顶层：底部悬浮 Liquid Glass 控制岛（仅限翻页与缩放）
			ui.Show(func() bool { return a.docPath.Get() != "" }, func() {
				a.buildFloatingGlassDock()
			})
		})
	})
}

func (a *State) buildPreviewTopBar() {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(52),
		s.Padding(0, 20),
		s.Align(s.Center),
		s.Gap(12),
		s.Background(topBarBG),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(subtleBorder),
	).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
			ui.Text(func() string {
				name := a.docName.Get()
				if name == "" {
					return "未打开文档"
				}
				return name
			}).Style(
				s.FontSize(13.5),
				s.FontWeight(s.Semibold),
				s.TextColor(textPrimary),
				s.MaxLines(1),
			)
			ui.Text(func() string {
				if errMsg := a.previewErr.Get(); errMsg != "" {
					return errMsg
				}
				meta := a.docMeta.Get()
				if meta == "" {
					return "拖入 PDF 或点击右侧按钮导入 · 本地离线处理"
				}
				return meta
			}).Style(
				s.FontSize(11.5),
				s.FontFeatures("tnum"),
				s.TextColor(func() s.Color {
					if a.previewErr.Get() != "" {
						return dangerRed
					}
					return textSecondary
				}),
				s.MaxLines(1),
			)
		})

		ui.ButtonBase().OnClick(a.OpenPDFDialog).Style(
			s.Padding(6, 13),
			s.Radius(8),
			s.Background(cardBG),
			s.BorderWidth(1),
			s.BorderColor(strongBorder),
			s.Hover(s.Background(goCyanSoft)),
			s.Cursor(s.CursorPointer),
		).Children(func() {
			ui.Text(func() string {
				if a.docPath.Get() == "" {
					return "打开 PDF"
				}
				return "更换 PDF"
			}).Style(
				s.FontSize(12.5),
				s.FontWeight(s.Medium),
				s.TextColor(textPrimary),
			)
		})
	})
}

func (a *State) buildEmptyWelcomeStage() {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(14),
		s.Padding(32),
	).Children(func() {
		if bmp := AppIconBitmap(); bmp != nil {
			ui.Box().Style(
				s.Width(96),
				s.Height(96),
				s.Radius(22),
				s.Overflow(s.Clip),
				s.Shadow(paperShadow),
			).Children(func() {
				ui.Image(bmp).Fit(ui.Cover).Style(s.Width(96), s.Height(96))
			})
		}

		ui.Text("拖入 PDF 文档开始分发加密").Style(
			s.FontSize(17),
			s.FontWeight(s.Semibold),
			s.TextColor(textPrimary),
		)

		ui.Text("纯本地离线渲染 · 像素级防去除水印烧录 · AES-256 权限锁与一键批量台账").Style(
			s.FontSize(12.5),
			s.TextColor(textSecondary),
		)

		ui.ButtonBase().OnClick(a.OpenPDFDialog).Style(
			s.MarginTop(6),
			s.Padding(9, 22),
			s.Radius(10),
			s.Background(goCyanDeep),
			s.Hover(s.Background(goCyan)),
			s.Cursor(s.CursorPointer),
		).Children(func() {
			ui.Text("选择 PDF 文件").Style(
				s.FontSize(13.5),
				s.FontWeight(s.Semibold),
				s.TextColor(s.RGB(255, 255, 255)),
			)
		})

		ui.Row().Style(s.MarginTop(14), s.Gap(10)).Children(func() {
			a.featurePill("跨平台 Liquid Glass")
			a.featurePill("零 cgo 内置 PDFium")
			a.featurePill("AES-256 一人一密")
		})
	})
}

func (a *State) featurePill(label string) {
	ui.Box().Style(
		s.Padding(5, 11),
		s.Radius(999),
		s.Background(s.LightDark(s.RGBA(255, 255, 255, 0.72), s.RGBA(255, 255, 255, 0.06))),
		s.BorderWidth(1),
		s.BorderColor(subtleBorder),
	).Children(func() {
		ui.Text(label).Style(s.FontSize(11.5), s.TextColor(textSecondary))
	})
}

func (a *State) buildDocumentCanvas() {
	paperW := func() s.Length {
		wPt := a.pageW.Get()
		hPt := a.pageH.Get()
		z := a.zoom.Get()
		if wPt <= 0 || hPt <= 0 {
			return s.Length(560 * z)
		}
		const maxW, maxH = 780.0, 540.0
		scale := math.Min(maxW/wPt, maxH/hPt)
		return s.Length(math.Round(wPt * scale * z))
	}
	paperH := func() s.Length {
		wPt := a.pageW.Get()
		hPt := a.pageH.Get()
		z := a.zoom.Get()
		if wPt <= 0 || hPt <= 0 {
			return s.Length(420 * z)
		}
		const maxW, maxH = 780.0, 540.0
		scale := math.Min(maxW/wPt, maxH/hPt)
		return s.Length(math.Round(hPt * scale * z))
	}

	renderPaper := func() {
		ui.Box().Style(
			s.Width(paperW),
			s.Height(paperH),
			s.Radius(6),
			s.Background(s.RGB(255, 255, 255)),
			s.Overflow(s.Clip),
			s.Shadow(paperShadow),
			s.Align(s.Center),
			s.Justify(s.Center),
		).Children(func() {
			ui.Show(func() bool { return a.previewBmp.Get() != nil }, func() {
				ui.Image(func() ui.ImageSource {
					return a.previewBmp.Get()
				}).Fit(ui.Contain).Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
				)
			}, func() {
				ui.Text("正在渲染页面预览…").Style(s.FontSize(12.5), s.TextColor(textSecondary))
			})
		})
	}

	// 常规倍率（<=100%）绝对水平+垂直居中于舞台；放大倍率支持平滑双向滚动检视水印细节
	ui.Show(func() bool { return a.zoom.Get() <= 1.01 }, func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Padding(24, 36, 82, 36),
			s.Align(s.Center),
			s.Justify(s.Center),
		).Children(renderPaper)
	}, func() {
		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Overflow(s.ScrollBoth),
		).Children(func() {
			ui.Column().Style(
				s.MinWidth(s.Fill),
				s.MinHeight(s.Fill),
				s.Padding(28, 36, 92, 36),
				s.Align(s.Center),
				s.Justify(s.Center),
			).Children(renderPaper)
		})
	})
}

// buildFloatingGlassDock 底部悬浮跨平台 GPU Liquid Glass 控制岛（仅翻页与缩放）
func (a *State) buildFloatingGlassDock() {
	ui.Row().Style(
		s.Position(s.Absolute),
		s.Bottom(18),
		s.Left(0),
		s.Right(0),
		s.Justify(s.Center),
	).IgnoreInput(false).Children(func() {
		ui.Row().Style(
			s.Padding(6, 12),
			s.Radius(22),
			s.Align(s.Center),
			s.Gap(6),
			s.Shadow(s.BoxShadow{Y: 6, Blur: 22, Color: s.RGBA(15, 23, 42, 0.14)}),
		).Material(glass.Glass{
			Style:       glass.Regular,
			Interactive: true,
			Clarity:     0.22,
		}).Children(func() {
			// 上一页
			a.dockIconBtn("‹", func() bool { return a.pageIndex.Get() <= 0 }, a.PrevPage)

			// 页码显示
			ui.Text(func() string {
				return fmt.Sprintf("%d / %d", a.pageIndex.Get()+1, a.pageCount.Get())
			}).Style(
				s.MinWidth(54),
				s.TextAlign(s.Center),
				s.FontSize(12.5),
				s.FontWeight(s.Medium),
				s.FontFeatures("tnum"),
				s.TextColor(textPrimary),
			)

			// 下一页
			a.dockIconBtn("›", func() bool { return a.pageIndex.Get()+1 >= a.pageCount.Get() }, a.NextPage)

			// 垂直分割细线
			ui.Box().Style(
				s.Width(1),
				s.Height(16),
				s.MarginX(4),
				s.Background(strongBorder),
			)

			// 缩小
			a.dockIconBtn("−", func() bool { return a.zoom.Get() <= 0.76 }, a.ZoomOut)

			// 缩放倍率（点击一键复位 100%）
			ui.ButtonBase().Tooltip("重置为 100%").OnClick(a.ResetZoom).Style(
				s.Padding(3, 6),
				s.Radius(8),
				s.Hover(s.Background(s.LightDark(s.RGBA(15, 23, 42, 0.06), s.RGBA(255, 255, 255, 0.10)))),
				s.Cursor(s.CursorPointer),
			).Children(func() {
				ui.Text(func() string {
					return fmt.Sprintf("%d%%", int(math.Round(a.zoom.Get()*100)))
				}).Style(
					s.MinWidth(42),
					s.TextAlign(s.Center),
					s.FontSize(12.5),
					s.FontWeight(s.Medium),
					s.FontFeatures("tnum"),
					s.TextColor(textPrimary),
				)
			})

			// 放大
			a.dockIconBtn("+", func() bool { return a.zoom.Get() >= 2.49 }, a.ZoomIn)
		})
	})
}

func (a *State) dockIconBtn(sym string, disabled func() bool, onClick func()) {
	ui.ButtonBase().Disabled(disabled).OnClick(onClick).Style(
		s.Width(28),
		s.Height(28),
		s.Radius(14),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Hover(s.Background(s.LightDark(s.RGBA(15, 23, 42, 0.08), s.RGBA(255, 255, 255, 0.12)))),
		s.Cursor(s.CursorPointer),
	).Children(func() {
		ui.Text(sym).Style(
			s.FontSize(15),
			s.FontWeight(s.Medium),
			s.TextColor(func() s.Color {
				if disabled() {
					return s.LightDark(s.RGBA(100, 112, 128, 0.42), s.RGBA(154, 165, 180, 0.35))
				}
				return textPrimary
			}),
		)
	})
}
