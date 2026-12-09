package app

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/1ampa55ag3/OctoMark/internal/pdfengine"
)

// Go 品牌青 + 克制的桌面浅色/深色设计 Token（杜绝 AI 暗黑霓虹套路）
var (
	goCyan        = s.RGB(0, 173, 216)   // Go Gopher Cyan #00ADD8
	goCyanDeep    = s.RGB(0, 132, 176)   // Go Deep Cyan
	goCyanSoft    = s.LightDark(s.RGBA(0, 173, 216, 0.12), s.RGBA(0, 173, 216, 0.22))
	sidebarBG     = s.LightDark(s.RGB(246, 248, 251), s.RGB(24, 27, 32))
	stageBG       = s.LightDark(s.RGB(235, 239, 245), s.RGB(18, 20, 25))
	topBarBG      = s.LightDark(s.RGB(251, 252, 254), s.RGB(28, 31, 37))
	cardBG        = s.LightDark(s.RGB(255, 255, 255), s.RGB(34, 38, 46))
	subtleBorder  = s.LightDark(s.RGBA(15, 23, 42, 0.09), s.RGBA(255, 255, 255, 0.10))
	strongBorder  = s.LightDark(s.RGBA(15, 23, 42, 0.16), s.RGBA(255, 255, 255, 0.18))
	textPrimary   = s.LightDark(s.RGB(22, 27, 36), s.RGB(238, 242, 248))
	textSecondary = s.LightDark(s.RGB(100, 112, 128), s.RGB(154, 165, 180))
	successGreen  = s.LightDark(s.RGB(16, 148, 92), s.RGB(52, 211, 153))
	dangerRed     = s.LightDark(s.RGB(214, 54, 65), s.RGB(248, 113, 113))
)

var (
	paperShadow = []s.BoxShadow{
		{Y: 2, Blur: 6, Color: s.RGBA(15, 23, 42, 0.08)},
		{Y: 14, Blur: 32, Color: s.RGBA(15, 23, 42, 0.14)},
	}
	iconShadow = []s.BoxShadow{
		{Y: 2, Blur: 8, Color: s.RGBA(0, 132, 176, 0.24)},
	}
)

func (a *State) buildSidebar() {
	ui.Column().Style(
		s.Width(316),
		s.Height(s.Fill),
		s.NoShrink(true),
		s.Background(sidebarBG),
		s.BorderWidth(0, 1, 0, 0),
		s.BorderColor(subtleBorder),
	).Children(func() {
		// 1. 顶部品牌头（软件名置顶左侧栏）
		a.buildBrandHeader()

		// 2. 中部滚动作业区（彻底隐藏滚动条，切单份/批量 0px 水平跳动）
		ui.ScrollView().KeepScrollbars(false).Style(
			s.Grow(1),
			s.Width(s.Fill),
		).Children(func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.Padding(14, 16, 18, 16),
				s.Gap(16),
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
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(52),
		s.Padding(0, 16),
		s.Align(s.Center),
		s.Gap(10),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(subtleBorder),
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
		ui.Spacer()
		ui.Box().Style(
			s.Padding(2, 7),
			s.Radius(10),
			s.Background(goCyanSoft),
		).Children(func() {
			ui.Text("Go · 跨平台").Style(
				s.FontSize(10.5),
				s.FontWeight(s.Medium),
				s.TextColor(goCyanDeep),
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
	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		a.sectionHeading("水印内容", nil)

		// 通栏等宽模式切换
		modeSig := ui.NewSignal(a.mode.Peek())
		ui.Watch(a.mode.Get, func(v, _ int) { modeSig.Set(v) })
		ui.Watch(modeSig.Get, func(v, prev int) {
			if v != a.mode.Peek() {
				a.SwitchMode(v)
			}
		})
		ui.Segmented(modeSig, "单份", "批量分发").FillEqually().Style(s.Width(s.Fill))

		// 主文案输入框（单份/批量模板共用）
		ui.TextInput(a.primaryText).
			Placeholder(func() string {
				if a.mode.Get() == int(pdfengine.ModeBatch) {
					return "模板支持 {对象}，如：仅供 {对象} 内部专阅"
				}
				return "输入水印主文案"
			}).
			OnChange(func() { a.SchedulePreview(true) }).
			Style(s.Width(s.Fill), s.FontSize(12.5))

		// 批量模式：紧凑名单摘要卡（绝不把多行框塞进侧栏，防止滚动条跳动）
		ui.Show(func() bool { return a.mode.Get() == int(pdfengine.ModeBatch) }, func() {
			a.buildBatchSummaryCard()
		})

		// 水印附加字段：统一原生 Checkbox 勾选形式
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(18)).Children(func() {
			ui.Checkbox(a.includeDate, "附带日期").Style(s.FontSize(12.5), s.TextColor(textPrimary))
			ui.Checkbox(a.includeSecondary, "副行备注").Style(s.FontSize(12.5), s.TextColor(textPrimary))
		})
		ui.Watch(a.includeDate.Get, func(_, _ bool) { a.SchedulePreview(false) })
		ui.Watch(a.includeSecondary.Get, func(_, _ bool) { a.SchedulePreview(false) })

		ui.Show(a.includeSecondary.Get, func() {
			ui.TextInput(a.secondaryText).
				Placeholder("副行备注（如：严禁二次转发）").
				OnChange(func() { a.SchedulePreview(true) }).
				Style(s.Width(s.Fill), s.FontSize(12.5))
		})
	})
}

func (a *State) buildBatchSummaryCard() {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(10, 12),
		s.Gap(8),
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
						return "尚未导入接收名单"
					}
					return fmt.Sprintf("已启用 %d / %d 位接收对象", en, len(all))
				}).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(textPrimary))

				ui.Text(func() string {
					tags := ""
					if a.includeTrackingCode.Get() {
						tags += "#编号"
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
						tags += "Excel台账"
					}
					if tags == "" {
						return "支持 Excel / 微信接龙智能导入"
					}
					return tags
				}).Style(s.FontSize(11), s.TextColor(textSecondary))
			})
			ui.Spacer()
			ui.ButtonBase().OnClick(func() {
				a.batchNotice.Set("")
				a.batchDialogOpen.Set(true)
			}).Style(
				s.Padding(5, 10),
				s.Radius(7),
				s.Background(goCyanSoft),
				s.Hover(s.Background(s.RGBA(0, 173, 216, 0.20))),
				s.Cursor(s.CursorPointer),
			).Children(func() {
				ui.Text("管理名单").Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(goCyanDeep))
			})
		})

		// 有名单时提供单行紧凑「预览对象」切换，方便逐个检查水印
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
		s.Background(s.LightDark(s.RGBA(15, 23, 42, 0.05), s.RGBA(255, 255, 255, 0.08))),
		s.Hover(s.Background(s.LightDark(s.RGBA(15, 23, 42, 0.10), s.RGBA(255, 255, 255, 0.15)))),
		s.Cursor(s.CursorPointer),
	).Children(func() {
		ui.Text(sym).Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(textPrimary))
	})
}

// --- 区块 2：样式与排版 ---

func (a *State) buildSectionAppearance() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(11)).Children(func() {
		a.sectionHeading("样式与排版", func() {
			ui.ButtonBase().OnClick(a.ResetStyle).Style(
				s.Padding(2, 0),
				s.Cursor(s.CursorPointer),
			).Children(func() {
				ui.Text("重置").Style(
					s.FontSize(12),
					s.TextColor(textSecondary),
					s.Hover(s.TextColor(goCyanDeep)),
				)
			})
		})

		// 颜色行：左标签 + 右贴齐 6 颗完全等大（22×22）圆形色点
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text("颜色").Style(s.FontSize(12.5), s.TextColor(textPrimary))
			ui.Spacer()
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				a.adaptiveColorDot()
				a.solidColorDot(string(pdfengine.ColorGray), "石墨灰（白底推荐）", s.RGB(56, 66, 82))
				a.solidColorDot(string(pdfengine.ColorWhite), "纯白（深底推荐）", s.RGB(252, 253, 255))
				a.solidColorDot(string(pdfengine.ColorBlue), "商务蓝", s.RGB(28, 79, 163))
				a.solidColorDot(string(pdfengine.ColorRed), "警示红", s.RGB(194, 46, 56))
				a.customColorDot()
			})
		})

		// 无刻度顺滑滑块（右端数值严格 tnum 等宽共线）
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
	ui.ButtonBase().Label("深浅自适应").Tooltip("深浅自适应（白底深字 + 深底浅字）").OnClick(func() {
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
				return goCyan
			}
			return strongBorder
		}),
		s.Cursor(s.CursorPointer),
	).Children(func() {
		// 左白右深蓝双半圆，直观表达深浅自适应
		ui.Row().Style(
			s.Width(16),
			s.Height(16),
			s.Radius(8),
			s.Overflow(s.Clip),
		).Children(func() {
			ui.Box().Style(s.Width(8), s.Height(16), s.Background(s.RGB(250, 251, 253)))
			ui.Box().Style(s.Width(8), s.Height(16), s.Background(s.RGB(38, 56, 92)))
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
				return goCyan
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
	anchor := ui.ButtonBase().Label("自定义水印颜色").Tooltip("自定义颜色（点击打开取色板）").OnClick(func() {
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
				return goCyan
			}
			return strongBorder
		}),
		s.Cursor(s.CursorPointer),
	).Children(func() {
		// 四象限彩色小圆芯（未选时传达"调色盘"含义；选中自定义时展示当前自定义实色）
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
	ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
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
	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		a.sectionHeading("安全与输出", nil)

		a.switchRow("防去除像素烧录", a.flattenAntiRemoval)
		a.switchRow("AES-256 权限锁", a.lockPermissions)

		ui.Collapsible("高级选项", a.advancedOpen, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(6, 0, 2, 0), s.Gap(10)).Children(func() {
				ui.Show(a.lockPermissions.Get, func() {
					ui.Checkbox(a.allowsPrinting, "允许打印文档").Style(s.FontSize(12.5), s.TextColor(textPrimary))
				})

				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					ui.Text("画质").Style(s.FontSize(12.5), s.TextColor(textPrimary))
					ui.Spacer()
					ui.Segmented(a.quality, "轻量", "超清", "极清")
				})

				ui.Show(func() bool {
					return a.mode.Get() == int(pdfengine.ModeBatch) && a.perRecipientPassword.Get()
				}, func() {
					ui.Text("已开启「一人一密」，系统将为每位对象自动生成独立 6 位打开密码并写入分发台账。").Style(
						s.FontSize(11.5),
						s.TextColor(textSecondary),
					)
				}, func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
						ui.Text("阅读打开密码（可选）").Style(s.FontSize(12), s.TextColor(textSecondary))
						ui.TextInput(a.openPassword).
							Password(true).
							Placeholder("留空则双击免密直看").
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
					return goCyan
				}
				return s.LightDark(s.RGB(203, 211, 222), s.RGB(66, 73, 86))
			}),
			s.Cursor(s.CursorPointer),
		).Children(func() {
			ui.Box().Style(
				s.Width(16),
				s.Height(16),
				s.Radius(8),
				s.Background(s.RGB(255, 255, 255)),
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
		s.Background(sidebarBG),
	).Children(func() {
		// 错误反馈条
		ui.Show(func() bool { return a.exportErr.Get() != "" }, func() {
			ui.Text(a.exportErr.Get).Style(
				s.FontSize(11.5),
				s.TextColor(dangerRed),
			)
		})

		// 完成反馈条
		ui.Show(func() bool { return !a.exporting.Get() && a.exportSummary.Get() != "" }, func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(7, 10),
				s.Radius(8),
				s.Align(s.Center),
				s.Background(s.LightDark(s.RGBA(16, 148, 92, 0.10), s.RGBA(52, 211, 153, 0.14))),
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

		// 导出中进度条 OR 主导出按钮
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
					s.TextColor(goCyan),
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
							return s.LightDark(s.RGB(205, 214, 224), s.RGB(52, 58, 68))
						}
						return goCyanDeep
					}),
					s.Hover(s.Background(goCyan)),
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
						return s.RGB(255, 255, 255)
					}),
				)
			})
		})
	})
}
