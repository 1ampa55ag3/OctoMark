package app

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/1ampa55ag3/OctoMark/internal/pdfengine"
)

// 极简石墨灰黑（#2C313A）无彩色高级工业工具色板 + Liquid Glass 折射边界 Token
var (
	accentPrimary = s.LightDark(s.RGB(44, 49, 58), s.RGB(230, 234, 240))   // #2C313A 石墨灰黑
	accentHover   = s.LightDark(s.RGB(63, 70, 82), s.RGB(246, 248, 252))   // #3F4652
	accentText    = s.LightDark(s.RGB(255, 255, 255), s.RGB(22, 25, 30))   // 按钮反白字
	accentSoft    = s.LightDark(s.RGBA(44, 49, 58, 0.08), s.RGBA(255, 255, 255, 0.12))
	accentSoftHov = s.LightDark(s.RGBA(44, 49, 58, 0.14), s.RGBA(255, 255, 255, 0.18))

	stageBG       = s.LightDark(s.RGB(226, 232, 240), s.RGB(18, 20, 25))
	glassRim      = s.LightDark(s.RGBA(255, 255, 255, 0.72), s.RGBA(255, 255, 255, 0.16))
	cardBG        = s.LightDark(s.RGBA(255, 255, 255, 0.62), s.RGBA(255, 255, 255, 0.07))
	solidCardBG   = s.LightDark(s.RGB(255, 255, 255), s.RGB(34, 38, 45))
	dialogBG      = s.LightDark(s.RGB(247, 249, 252), s.RGB(26, 29, 35))
	topBarBG      = s.LightDark(s.RGBA(255, 255, 255, 0.60), s.RGBA(32, 36, 44, 0.65))
	subtleBorder  = s.LightDark(s.RGBA(15, 23, 42, 0.08), s.RGBA(255, 255, 255, 0.10))
	strongBorder  = s.LightDark(s.RGBA(15, 23, 42, 0.16), s.RGBA(255, 255, 255, 0.18))
	textPrimary   = s.LightDark(s.RGB(24, 28, 36), s.RGB(238, 242, 248))
	textSecondary = s.LightDark(s.RGB(98, 108, 122), s.RGB(154, 165, 180))
	successGreen  = s.LightDark(s.RGB(18, 138, 86), s.RGB(52, 211, 153))
	dangerRed     = s.LightDark(s.RGB(206, 52, 62), s.RGB(248, 113, 113))
)

var (
	paperShadow = []s.BoxShadow{
		{Y: 2, Blur: 6, Color: s.RGBA(15, 23, 42, 0.07)},
		{Y: 16, Blur: 36, Color: s.RGBA(15, 23, 42, 0.14)},
	}
	glassPanelShadow = []s.BoxShadow{
		{Y: 2, Blur: 8, Color: s.RGBA(15, 23, 42, 0.06)},
		{Y: 14, Blur: 32, Color: s.RGBA(15, 23, 42, 0.12)},
	}
	glassBarShadow = []s.BoxShadow{
		{Y: 1, Blur: 4, Color: s.RGBA(15, 23, 42, 0.05)},
		{Y: 8, Blur: 24, Color: s.RGBA(15, 23, 42, 0.11)},
	}
	iconShadow = []s.BoxShadow{
		{Y: 2, Blur: 8, Color: s.RGBA(15, 23, 42, 0.22)},
	}
)

const (
	sidebarWidth  = 312
	sidebarInset  = 12
	stageLeftPad  = sidebarWidth + sidebarInset*2 // 336px
)

// buildFloatingGlassSidebar 左侧悬浮 Liquid Glass 玻璃侧栏（全平台 GPU 折射毛玻璃）
func (a *State) buildFloatingGlassSidebar() {
	ui.Column().Style(
		s.Position(s.Absolute),
		s.Top(sidebarInset),
		s.Bottom(sidebarInset),
		s.Left(sidebarInset),
		s.Width(sidebarWidth),
		s.Radius(16),
		s.BorderWidth(1),
		s.BorderColor(glassRim),
		s.Shadow(glassPanelShadow),
		s.Overflow(s.Clip),
	).Material(glass.Glass{
		Style:   glass.Regular,
		Clarity: 0.28,
	}).Children(func() {
		// 1. 顶部品牌头（极简图标 + 软件名）
		a.buildBrandHeader()

		// 2. 中部滚动作业区（彻底隐藏滚动条，切单份/批量 0px 水平跳动）
		ui.ScrollView().KeepScrollbars(false).Style(
			s.Grow(1),
			s.Width(s.Fill),
		).Children(func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.Padding(10, 16, 12, 16),
				s.Gap(11),
			).Children(func() {
				a.buildSectionContent()
				a.sidebarDivider()
				a.buildSectionAppearance()
				a.sidebarDivider()
				a.buildSectionSecurity()
			})
		})

		// 3. 底部吸底主导出区（全窗口唯一导出入口）
		a.buildExportFooter()
	})
}

func (a *State) buildBrandHeader() {
	var tb ui.Reader[ui.TitleBar]
	if a.uiCtx != nil {
		tb = a.uiCtx.TitleBar()
	}

	ui.Column().DragWindow().Style(
		s.Width(s.Fill),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(subtleBorder),
	).Children(func() {
		// macOS：窗口红黄绿三键位于左上角，独立保留清爽呼吸区（与 Swift 原生 NavigationSplitView 一致，绝不与图标挤同一行）
		// Windows / Linux：三键位于右上角，此处自动收起为 0，侧栏顶部不留多余空白
		ui.Show(func() bool {
			return tb != nil && tb.Get().Left > 0
		}, func() {
			ui.Box().DragWindow().Style(
				s.Width(s.Fill),
				s.Height(32),
			)
		})

		ui.Row().DragWindow().Style(
			s.Width(s.Fill),
			s.Dynamic(func() s.Attr {
				if tb != nil && tb.Get().Left > 0 {
					return s.Padding(2, 16, 12, 16)
				}
				return s.Padding(11, 16, 11, 16)
			}),
			s.Align(s.Center),
			s.Gap(10),
		).Children(func() {
			if bmp := AppIconBitmap(); bmp != nil {
				ui.Box().Style(
					s.Width(28),
					s.Height(28),
					s.Radius(7),
					s.Overflow(s.Clip),
					s.Shadow(iconShadow),
				).Children(func() {
					ui.Image(bmp).Fit(ui.Cover).Style(s.Width(28), s.Height(28))
				})
			}
			ui.Text("OctoMarkGo").Style(
				s.FontSize(15),
				s.FontWeight(s.Semibold),
				s.TextColor(textPrimary),
			)
		})
	})
}

func (a *State) sidebarDivider() {
	ui.Box().Style(
		s.Width(s.Fill),
		s.Height(1),
		s.Background(subtleBorder),
	)
}

func (a *State) sectionHeading(title string, trailing func()) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Align(s.Center),
	).Children(func() {
		ui.Text(title).Style(
			s.FontSize(13),
			s.FontWeight(s.Semibold),
			s.TextColor(textPrimary),
		)
		ui.Spacer()
		if trailing != nil {
			trailing()
		}
	})
}

// --- 区块 1：水印内容 ---

func (a *State) buildSectionContent() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(9)).Children(func() {
		a.sectionHeading("水印内容", nil)

		modeSig := ui.NewSignal(a.mode.Peek())
		ui.Watch(a.mode.Get, func(v, _ int) { modeSig.Set(v) })
		ui.Watch(modeSig.Get, func(v, _ int) {
			if v != a.mode.Peek() {
				a.SwitchMode(v)
			}
		})
		ui.Segmented(modeSig, "单份", "批量分发").FillEqually().Style(s.Width(s.Fill))

		ui.TextInput(a.primaryText).
			Placeholder(func() string {
				if a.mode.Get() == int(pdfengine.ModeBatch) {
					return "模板支持 {对象}，如：仅供 {对象} 内部专阅"
				}
				return "输入水印主文案"
			}).
			OnChange(func() { a.SchedulePreview(true) }).
			Style(s.Width(s.Fill), s.FontSize(12.5))

		ui.Show(func() bool { return a.mode.Get() == int(pdfengine.ModeBatch) }, func() {
			a.buildBatchSummaryCard()
		})

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(18)).Children(func() {
			ui.Checkbox(a.includeDate, "附带日期").Style(s.FontSize(12.5), s.TextColor(textPrimary))
			ui.Checkbox(a.includeSecondary, "副行备注").Style(s.FontSize(12.5), s.TextColor(textPrimary))
		})
		ui.Watch(a.includeDate.Get, func(_, _ bool) { a.SchedulePreview(false) })
		ui.Watch(a.includeSecondary.Get, func(_, _ bool) { a.SchedulePreview(false) })

		ui.Show(a.includeSecondary.Get, func() {
			ui.TextInput(a.secondaryText).
				Placeholder("副行备注").
				OnChange(func() { a.SchedulePreview(true) }).
				Style(s.Width(s.Fill), s.FontSize(12.5))
		})
	})
}

func (a *State) buildBatchSummaryCard() {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(9, 11),
		s.Gap(7),
		s.Radius(10),
		s.Background(cardBG),
		s.BorderWidth(1),
		s.BorderColor(subtleBorder),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text(func() string {
					all := a.recipients.Get()
					en := 0
					for _, r := range all {
						if r.Enabled {
							en++
						}
					}
					if len(all) == 0 {
						return "未添加接收对象"
					}
					return fmt.Sprintf("已启用 %d / %d 位", en, len(all))
				}).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(textPrimary))

				ui.Show(func() bool {
					return a.includeTrackingCode.Get() || a.perRecipientPassword.Get() || a.generateAuditCSV.Get()
				}, func() {
					ui.Text(func() string {
						tags := ""
						if a.includeTrackingCode.Get() {
							tags += "追踪编号"
						}
						if a.perRecipientPassword.Get() {
							if tags != "" {
								tags += " · "
							}
							tags += "一人一密"
						}
						if a.generateAuditCSV.Get() {
							if tags != "" {
								tags += " · "
							}
							tags += "台账"
						}
						return tags
					}).Style(s.FontSize(11), s.TextColor(textSecondary))
				})
			})
			ui.Spacer()
			ui.ButtonBase().OnClick(func() {
				a.batchNotice.Set("")
				a.batchDialogOpen.Set(true)
			}).Style(
				s.Padding(5, 10),
				s.Radius(7),
				s.Background(accentSoft),
				s.Hover(s.Background(accentSoftHov)),
				s.Cursor(s.CursorPointer),
			).Children(func() {
				ui.Text("管理名单").Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(textPrimary))
			})
		})

		ui.Show(func() bool {
			for _, r := range a.recipients.Get() {
				if r.Enabled {
					return true
				}
			}
			return false
		}, func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(6, 0, 0, 0),
				s.BorderWidth(1, 0, 0, 0),
				s.BorderColor(subtleBorder),
				s.Align(s.Center),
				s.Gap(6),
			).Children(func() {
				ui.Text("预览").Style(s.FontSize(11.5), s.TextColor(textSecondary))
				ui.Text(func() string {
					_ = a.recipients.Get()
					_ = a.previewRecipIndex.Get()
					_ = a.includeTrackingCode.Get()
					name, code := a.ActivePreviewRecipient()
					if code != "" {
						return fmt.Sprintf("%s (%s)", name, code)
					}
					return name
				}).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(textPrimary), s.Grow(1), s.MaxLines(1))

				a.miniStepBtn("‹", func() { a.StepPreviewRecipient(-1) })
				a.miniStepBtn("›", func() { a.StepPreviewRecipient(1) })
			})
		})
	})
}

func (a *State) miniStepBtn(sym string, fn func()) {
	ui.ButtonBase().OnClick(fn).Style(
		s.Width(22),
		s.Height(22),
		s.Radius(6),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(accentSoft),
		s.Hover(s.Background(accentSoftHov)),
		s.Cursor(s.CursorPointer),
	).Children(func() {
		ui.Text(sym).Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(textPrimary))
	})
}

// --- 区块 2：样式与排版 ---

func (a *State) buildSectionAppearance() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		a.sectionHeading("样式与排版", func() {
			ui.ButtonBase().OnClick(a.ResetStyle).Style(
				s.Padding(2, 0),
				s.Cursor(s.CursorPointer),
			).Children(func() {
				ui.Text("重置").Style(
					s.FontSize(12),
					s.TextColor(textSecondary),
					s.Hover(s.TextColor(textPrimary)),
				)
			})
		})

		// 颜色行：6 颗完全等大（22×22）圆形色点严丝合缝对齐右缘
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text("颜色").Style(s.FontSize(12.5), s.TextColor(textPrimary))
			ui.Spacer()
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				a.adaptiveColorDot()
				a.solidColorDot(string(pdfengine.ColorGray), "石墨灰", s.RGB(56, 66, 82))
				a.solidColorDot(string(pdfengine.ColorWhite), "纯白", s.RGB(252, 253, 255))
				a.solidColorDot(string(pdfengine.ColorBlue), "商务蓝", s.RGB(28, 79, 163))
				a.solidColorDot(string(pdfengine.ColorRed), "警示红", s.RGB(194, 46, 56))
				a.customColorDot()
			})
		})

		// 字体选择行：动态识别本机已安装中文字体，右缘严格共线
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text("字体").Style(s.FontSize(12.5), s.TextColor(textPrimary))
			ui.Spacer()
			ui.Select(a.fontName, a.fontOptions).Label("水印字体").Style(
				s.Width(168),
				s.FontSize(12),
			)
		})
		ui.Watch(a.fontName.Get, func(_, _ string) { a.SchedulePreview(false) })

		// 无刻度顺滑滑块
		a.sliderRow("透明度", a.opacity, 0.04, 0.45, func(v float64) string {
			return fmt.Sprintf("%d%%", int(math.Round(v*100)))
		})
		a.sliderRow("字号", a.fontSize, 14, 48, func(v float64) string {
			return fmt.Sprintf("%d pt", int(math.Round(v)))
		})
		a.sliderRow("角度", a.angleDegrees, -45, 45, func(v float64) string {
			return fmt.Sprintf("%d°", int(math.Round(v)))
		})

		// 疏密：左标签 + 右贴齐紧凑分段器
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text("疏密").Style(s.FontSize(12.5), s.TextColor(textPrimary))
			ui.Spacer()
			ui.Segmented(a.density, "稀疏", "适中", "密集")
		})
		ui.Watch(a.density.Get, func(_, _ int) { a.SchedulePreview(false) })
	})
}

func (a *State) adaptiveColorDot() {
	choice := string(pdfengine.ColorAdaptive)
	ui.ButtonBase().Label("深浅自适应").Tooltip("深浅自适应").OnClick(func() {
		a.colorChoice.Set(choice)
		a.SchedulePreview(false)
	}).Style(
		s.Width(22),
		s.Height(22),
		s.Radius(11),
		s.Padding(2),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.BorderWidth(func() float32 {
			if a.colorChoice.Get() == choice {
				return 2
			}
			return 1
		}),
		s.BorderColor(func() s.Color {
			if a.colorChoice.Get() == choice {
				return accentPrimary
			}
			return strongBorder
		}),
		s.Cursor(s.CursorPointer),
	).Children(func() {
		ui.Row().Style(
			s.Width(16),
			s.Height(16),
			s.Radius(8),
			s.Overflow(s.Clip),
		).Children(func() {
			ui.Box().Style(s.Width(8), s.Height(16), s.Background(s.RGB(250, 251, 253)))
			ui.Box().Style(s.Width(8), s.Height(16), s.Background(s.RGB(44, 49, 58)))
		})
	})
}

func (a *State) solidColorDot(choice, tip string, c s.Color) {
	ui.ButtonBase().Label(tip).Tooltip(tip).OnClick(func() {
		a.colorChoice.Set(choice)
		a.SchedulePreview(false)
	}).Style(
		s.Width(22),
		s.Height(22),
		s.Radius(11),
		s.Padding(2),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.BorderWidth(func() float32 {
			if a.colorChoice.Get() == choice {
				return 2
			}
			return 1
		}),
		s.BorderColor(func() s.Color {
			if a.colorChoice.Get() == choice {
				return accentPrimary
			}
			return strongBorder
		}),
		s.Cursor(s.CursorPointer),
	).Children(func() {
		ui.Box().Style(
			s.Width(16),
			s.Height(16),
			s.Radius(8),
			s.Background(c),
		)
	})
}

func (a *State) customColorDot() {
	choice := string(pdfengine.ColorCustom)
	pickerOpen := ui.NewSignal(false)
	ui.Watch(a.customColor.Get, func(cur, prev s.Color) {
		if prev.IsSet() && cur != prev {
			a.colorChoice.Set(choice)
			a.SchedulePreview(true)
		}
	})
	anchor := ui.ButtonBase().Label("自定义颜色").Tooltip("自定义颜色").OnClick(func() {
		a.colorChoice.Set(choice)
		pickerOpen.Set(!pickerOpen.Peek())
		a.SchedulePreview(false)
	}).Style(
		s.Width(22),
		s.Height(22),
		s.Radius(11),
		s.Padding(2),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.BorderWidth(func() float32 {
			if a.colorChoice.Get() == choice {
				return 2
			}
			return 1
		}),
		s.BorderColor(func() s.Color {
			if a.colorChoice.Get() == choice {
				return accentPrimary
			}
			return strongBorder
		}),
		s.Cursor(s.CursorPointer),
	).Children(func() {
		ui.Box().Style(
			s.Width(16),
			s.Height(16),
			s.Radius(8),
			s.Overflow(s.Clip),
			s.Background(func() s.Color {
				if a.colorChoice.Get() == choice {
					return a.customColor.Get()
				}
				return s.RGB(255, 255, 255)
			}),
		).Children(func() {
			ui.Show(func() bool { return a.colorChoice.Get() != choice }, func() {
				ui.Column().Style(s.Width(16), s.Height(16)).Children(func() {
					ui.Row().Style(s.Width(16), s.Height(8)).Children(func() {
						ui.Box().Style(s.Width(8), s.Height(8), s.Background(s.RGB(244, 114, 182)))
						ui.Box().Style(s.Width(8), s.Height(8), s.Background(s.RGB(250, 204, 21)))
					})
					ui.Row().Style(s.Width(16), s.Height(8)).Children(func() {
						ui.Box().Style(s.Width(8), s.Height(8), s.Background(s.RGB(56, 189, 248)))
						ui.Box().Style(s.Width(8), s.Height(8), s.Background(s.RGB(129, 140, 248)))
					})
				})
			})
		})
	})

	ui.Popover(anchor, pickerOpen, func(panel ui.Element) {
		panel.Style(s.Padding(12), s.Radius(12))
		ui.ColorPicker(a.customColor)
	})
}

func (a *State) sliderRow(label string, sig *ui.Signal[float64], lo, hi float64, formatVal func(float64) string) {
	ui.Watch(sig.Get, func(_, _ float64) { a.SchedulePreview(true) })
	ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text(label).Style(s.FontSize(12.5), s.TextColor(textPrimary))
			ui.Spacer()
			ui.Text(func() string { return formatVal(sig.Get()) }).Style(
				s.FontSize(12),
				s.FontWeight(s.Medium),
				s.FontFeatures("tnum"),
				s.TextColor(textSecondary),
			)
		})
		ui.Slider(sig, lo, hi).Label(label).Style(s.Width(s.Fill))
	})
}

// --- 区块 3：安全与输出 ---

func (a *State) buildSectionSecurity() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(9)).Children(func() {
		a.sectionHeading("安全与输出", nil)

		a.switchRow("防去除烧录", a.flattenAntiRemoval)
		a.switchRow("权限加密锁", a.lockPermissions)

		ui.Collapsible("高级选项", a.advancedOpen, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(6, 0, 2, 0), s.Gap(10)).Children(func() {
				ui.Show(a.lockPermissions.Get, func() {
					ui.Checkbox(a.allowsPrinting, "允许打印").Style(s.FontSize(12.5), s.TextColor(textPrimary))
				})

				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					ui.Text("画质").Style(s.FontSize(12.5), s.TextColor(textPrimary))
					ui.Spacer()
					ui.Segmented(a.quality, "轻量", "超清", "极清")
				})

				ui.Show(func() bool {
					return a.mode.Get() == int(pdfengine.ModeBatch) && a.perRecipientPassword.Get()
				}, func() {
					ui.Text("已开启一人一密，打开密码写入台账").Style(
						s.FontSize(11.5),
						s.TextColor(textSecondary),
					)
				}, func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
						ui.Text("打开密码").Style(s.FontSize(12), s.TextColor(textSecondary))
						ui.TextInput(a.openPassword).
							Password(true).
							Placeholder("留空免密打开").
							Style(s.Width(s.Fill), s.FontSize(12.5))
					})
				})
			})
		}).Style(s.Width(s.Fill))
	})
}

func (a *State) switchRow(label string, sig *ui.Signal[bool]) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		ui.Text(label).Style(s.FontSize(12.5), s.TextColor(textPrimary))
		ui.Spacer()
		ui.SwitchBase(sig).Label(label).Style(
			s.Width(36),
			s.Height(20),
			s.Radius(10),
			s.Padding(2),
			s.Align(s.Center),
			s.Justify(func() s.Alignment {
				if sig.Get() {
					return s.End
				}
				return s.Start
			}),
			s.Background(func() s.Color {
				if sig.Get() {
					return accentPrimary
				}
				return s.LightDark(s.RGB(198, 205, 216), s.RGB(66, 73, 86))
			}),
			s.Cursor(s.CursorPointer),
		).Children(func() {
			ui.Box().Style(
				s.Width(16),
				s.Height(16),
				s.Radius(8),
				s.Background(s.LightDark(s.RGB(255, 255, 255), s.RGB(26, 30, 38))),
			)
		})
	})
}

// --- 侧栏底部吸底导出区 ---

func (a *State) buildExportFooter() {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(12, 16, 14, 16),
		s.Gap(8),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(subtleBorder),
	).Children(func() {
		ui.Show(func() bool { return a.exportErr.Get() != "" }, func() {
			ui.Text(a.exportErr.Get).Style(
				s.FontSize(11.5),
				s.TextColor(dangerRed),
			)
		})

		ui.Show(func() bool { return !a.exporting.Get() && a.exportSummary.Get() != "" }, func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(7, 10),
				s.Radius(9),
				s.Align(s.Center),
				s.Background(s.LightDark(s.RGBA(18, 138, 86, 0.10), s.RGBA(52, 211, 153, 0.14))),
			).Children(func() {
				ui.Text(a.exportSummary.Get).Style(
					s.FontSize(11.5),
					s.FontWeight(s.Medium),
					s.FontFeatures("tnum"),
					s.TextColor(successGreen),
					s.Grow(1),
				)
				ui.Show(func() bool { return a.exportReveal.Get() != "" }, func() {
					ui.ButtonBase().OnClick(a.RevealExported).Style(
						s.Padding(2, 6),
						s.Radius(5),
						s.Cursor(s.CursorPointer),
					).Children(func() {
						ui.Text("显示文件").Style(
							s.FontSize(11.5),
							s.FontWeight(s.Semibold),
							s.TextColor(successGreen),
						)
					})
				})
			})
		})

		ui.Show(a.exporting.Get, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					ui.Text(a.exportStatus.Get).Style(
						s.FontSize(12),
						s.TextColor(textPrimary),
						s.Grow(1),
						s.MaxLines(1),
					)
					ui.ButtonBase().OnClick(a.CancelExport).Style(
						s.Padding(2, 6),
						s.Cursor(s.CursorPointer),
					).Children(func() {
						ui.Text("取消").Style(s.FontSize(12), s.TextColor(dangerRed))
					})
				})
				ui.ProgressBar(a.exportFraction.Get).Style(
					s.Width(s.Fill),
					s.Height(6),
					s.Radius(3),
					s.TextColor(accentPrimary),
				)
			})
		}, func() {
			ui.ButtonBase().
				Disabled(func() bool { return a.docPath.Get() == "" }).
				OnClick(a.TriggerExport).
				Style(
					s.Width(s.Fill),
					s.Height(38),
					s.Radius(10),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Background(func() s.Color {
						if a.docPath.Get() == "" {
							return s.LightDark(s.RGBA(44, 49, 58, 0.12), s.RGBA(255, 255, 255, 0.10))
						}
						return accentPrimary
					}),
					s.Hover(s.Background(accentHover)),
					s.Cursor(s.CursorPointer),
				).Children(func() {
				ui.Text(func() string {
					if a.mode.Get() == int(pdfengine.ModeBatch) {
						en := 0
						for _, r := range a.recipients.Get() {
							if r.Enabled {
								en++
							}
						}
						if en == 0 {
							return "配置批量名单"
						}
						return fmt.Sprintf("批量导出 (%d)", en)
					}
					return "导出 PDF"
				}).Style(
					s.FontSize(13.5),
					s.FontWeight(s.Semibold),
					s.TextColor(func() s.Color {
						if a.docPath.Get() == "" {
							return textSecondary
						}
						return accentText
					}),
				)
			})
		})
	})
}
