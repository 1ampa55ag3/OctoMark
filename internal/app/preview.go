package app

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// buildStageBackdrop 绘制极克制的银灰雾光背景层次，让悬浮 Liquid Glass 呈现真实的景深折射与边沿高光。
func (a *State) buildStageBackdrop() {
	ui.Box().Style(
		s.Position(s.Absolute),
		s.Insets(0),
		s.Background(stageBG),
		s.Overflow(s.Clip),
	).IgnoreInput(true).Children(func() {
		// 左上柔和冷白氛围光斑（穿过悬浮玻璃侧栏时产生细腻层次）
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Top(-120),
			s.Left(-80),
			s.Width(520),
			s.Height(520),
			s.Radius(260),
			s.Background(s.LightDark(s.RGBA(255, 255, 255, 0.65), s.RGBA(148, 163, 184, 0.08))),
			s.Blur(70),
		)
		// 中右极淡钢蓝雾面光斑（提升玻璃顶栏与底部浮岛通透感）
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Top(80),
			s.Right(-100),
			s.Width(560),
			s.Height(560),
			s.Radius(280),
			s.Background(s.LightDark(s.RGBA(186, 200, 222, 0.42), s.RGBA(71, 85, 105, 0.14))),
			s.Blur(80),
		)
		// 左下柔和石墨雾影
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Bottom(-140),
			s.Left(120),
			s.Width(460),
			s.Height(460),
			s.Radius(230),
			s.Background(s.LightDark(s.RGBA(175, 188, 208, 0.36), s.RGBA(51, 65, 85, 0.14))),
			s.Blur(75),
		)
	})
}

// buildPreviewStage 沉浸式预览舞台（铺满右侧区域，文档与玻璃顶栏/底岛叠层呈现真实折射）
func (a *State) buildPreviewStage() {
	ui.ZStack().
		OnFileDragOver(func(over bool) { a.dragOver.Set(over) }).
		OnFileDrop(func(files []string) {
			a.dragOver.Set(false)
			if len(files) > 0 {
				a.LoadDocumentAsync(files[0])
			}
		}).
		Style(
			s.Position(s.Absolute),
			s.Top(0),
			s.Bottom(0),
			s.Left(stageLeftPad),
			s.Right(0),
			s.Overflow(s.Clip),
		).Children(func() {
		// 底层：空状态欢迎页 OR 实时文档画布
		ui.Show(func() bool { return a.docPath.Get() == "" }, func() {
			a.buildEmptyWelcomeStage()
		}, func() {
			a.buildDocumentCanvas()
		})

		// 悬浮顶栏：Liquid Glass 玻璃文档栏（滚动缩放时文档在其下实时折射）
		a.buildFloatingTopBar()

		// 拖入 PDF 高亮反馈层
		ui.Show(a.dragOver.Get, func() {
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Insets(16),
				s.Radius(16),
				s.Background(s.RGBA(44, 49, 58, 0.08)),
				s.BorderWidth(2),
				s.BorderColor(accentPrimary),
				s.Align(s.Center),
				s.Justify(s.Center),
			).Children(func() {
				ui.Box().Style(
					s.Padding(12, 24),
					s.Radius(14),
					s.BorderWidth(1),
					s.BorderColor(glassRim),
				).Material(glass.Glass{
					Style:   glass.Regular,
					Clarity: 0.18,
				}).Children(func() {
					ui.Text("松开导入 PDF").Style(
						s.FontSize(14),
						s.FontWeight(s.Semibold),
						s.TextColor(textPrimary),
					)
				})
			})
		})

		// 底部悬浮 Liquid Glass 控制岛（仅限翻页与缩放）
		ui.Show(func() bool { return a.docPath.Get() != "" }, func() {
			a.buildFloatingGlassDock()
		})
	})
}

func (a *State) buildFloatingTopBar() {
	var tb ui.Reader[ui.TitleBar]
	if a.uiCtx != nil {
		tb = a.uiCtx.TitleBar()
	}
	ui.Row().DragWindow().Style(
		s.Position(s.Absolute),
		s.Left(0),
		s.Dynamic(func() s.Attr {
			topInset := float32(12)
			rightInset := float32(14)
			barH := float32(50)
			if tb != nil {
				b := tb.Get()
				if b.Right > 0 {
					// Windows / Linux：三键在右上角（高度 TitleBarHeight=46），顶栏与三键水平齐平并留足右距
					topInset = 8
					barH = 46
					rightInset = b.Right + 10
				}
			}
			return s.Of(s.Top(topInset), s.Right(rightInset), s.Height(barH))
		}),
		s.Padding(0, 14, 0, 18),
		s.Radius(14),
		s.Align(s.Center),
		s.Gap(10),
		s.BorderWidth(1),
		s.BorderColor(glassRim),
		s.Shadow(glassBarShadow),
	).Material(glass.Glass{
		Style:   glass.Regular,
		Clarity: 0.22,
	}).Children(func() {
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
			ui.Show(func() bool { return a.previewErr.Get() != "" || a.docMeta.Get() != "" }, func() {
				ui.Text(func() string {
					if errMsg := a.previewErr.Get(); errMsg != "" {
						return errMsg
					}
					return a.docMeta.Get()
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
		})

		// 历史记录按钮
		ui.ButtonBase().OnClick(func() {
			a.historyQuery.Set("")
			a.historyDialogOpen.Set(true)
		}).Style(
			s.Padding(6, 11),
			s.Radius(9),
			s.Background(cardBG),
			s.BorderWidth(1),
			s.BorderColor(subtleBorder),
			s.Hover(s.Background(accentSoftHov)),
			s.Cursor(s.CursorPointer),
		).Children(func() {
			ui.Text(func() string {
				n := len(a.history.Get())
				if n == 0 {
					return "历史"
				}
				return fmt.Sprintf("历史 (%d)", n)
			}).Style(
				s.FontSize(12.5),
				s.FontWeight(s.Medium),
				s.FontFeatures("tnum"),
				s.TextColor(textPrimary),
			)
		})

		// 打开 / 更换 PDF 按钮
		ui.ButtonBase().OnClick(a.OpenPDFDialog).Style(
			s.Padding(6, 13),
			s.Radius(9),
			s.Background(cardBG),
			s.BorderWidth(1),
			s.BorderColor(subtleBorder),
			s.Hover(s.Background(accentSoftHov)),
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
		s.Padding(64, 32, 32, 32),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(14),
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

		ui.Text("拖入 PDF 文件").Style(
			s.FontSize(16),
			s.FontWeight(s.Semibold),
			s.TextColor(textPrimary),
		)

		ui.ButtonBase().OnClick(a.OpenPDFDialog).Style(
			s.MarginTop(4),
			s.Padding(9, 24),
			s.Radius(10),
			s.Background(accentPrimary),
			s.Hover(s.Background(accentHover)),
			s.Cursor(s.CursorPointer),
		).Children(func() {
			ui.Text("选择文件").Style(
				s.FontSize(13.5),
				s.FontWeight(s.Semibold),
				s.TextColor(accentText),
			)
		})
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
		const maxW, maxH = 770.0, 520.0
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
		const maxW, maxH = 770.0, 520.0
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
				ui.Text("正在渲染…").Style(s.FontSize(12.5), s.TextColor(textSecondary))
			})
		})
	}

	ui.Show(func() bool { return a.zoom.Get() <= 1.01 }, func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Padding(78, 32, 82, 18),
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
				s.Padding(82, 32, 92, 18),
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
		s.Right(14),
		s.Justify(s.Center),
	).IgnoreInput(false).Children(func() {
		ui.Row().Style(
			s.Padding(6, 12),
			s.Radius(22),
			s.Align(s.Center),
			s.Gap(6),
			s.BorderWidth(1),
			s.BorderColor(glassRim),
			s.Shadow(glassBarShadow),
		).Material(glass.Glass{
			Style:       glass.Regular,
			Interactive: true,
			Clarity:     0.12,
		}).Children(func() {
			a.dockIconBtn("‹", func() bool { return a.pageIndex.Get() <= 0 }, a.PrevPage)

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

			a.dockIconBtn("›", func() bool { return a.pageIndex.Get()+1 >= a.pageCount.Get() }, a.NextPage)

			ui.Box().Style(
				s.Width(1),
				s.Height(16),
				s.MarginX(4),
				s.Background(strongBorder),
			)

			a.dockIconBtn("−", func() bool { return a.zoom.Get() <= 0.76 }, a.ZoomOut)

			ui.ButtonBase().Tooltip("重置为 100%").OnClick(a.ResetZoom).Style(
				s.Padding(3, 6),
				s.Radius(8),
				s.Hover(s.Background(accentSoft)),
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
		s.Hover(s.Background(accentSoft)),
		s.Cursor(s.CursorPointer),
	).Children(func() {
		ui.Text(sym).Style(
			s.FontSize(15),
			s.FontWeight(s.Medium),
			s.TextColor(func() s.Color {
				if disabled() {
					return s.LightDark(s.RGBA(100, 112, 128, 0.40), s.RGBA(154, 165, 180, 0.35))
				}
				return textPrimary
			}),
		)
	})
}
