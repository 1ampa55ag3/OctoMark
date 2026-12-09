package app

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/1ampa55ag3/OctoMark/internal/pdfengine"
)

func (a *State) buildBatchDialog() {
	ui.Dialog(a.batchDialogOpen, func(panel ui.Element) {
		panel.Style(
			s.Width(680),
			s.Height(550),
			s.Padding(0),
			s.Gap(0),
			s.Radius(14),
			s.Background(sidebarBG),
			s.BorderWidth(1),
			s.BorderColor(strongBorder),
			s.Overflow(s.Clip),
		)

		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			// 弹窗顶部栏
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(52),
				s.Padding(0, 20),
				s.Align(s.Center),
				s.Background(topBarBG),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(subtleBorder),
			).Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text("批量分发工作台").Style(s.FontSize(14.5), s.FontWeight(s.Semibold), s.TextColor(textPrimary))
					ui.Text("智能解析微信接龙、Excel 多列与逗号混排，支持追踪编号、一人一密与分发台账").Style(
						s.FontSize(11.5),
						s.TextColor(textSecondary),
					)
				})
				ui.Spacer()
				ui.ButtonBase().OnClick(func() { a.batchDialogOpen.Set(false) }).Style(
					s.Padding(5, 12),
					s.Radius(8),
					s.Background(goCyanDeep),
					s.Hover(s.Background(goCyan)),
					s.Cursor(s.CursorPointer),
				).Children(func() {
					ui.Text("完成").Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(s.RGB(255, 255, 255)))
				})
			})

			// 中部左右两栏
			ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
				a.buildBatchLeftColumn()
				a.buildBatchRightColumn()
			})

			// 底部策略勾选栏
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(12, 20),
				s.Align(s.Center),
				s.Gap(18),
				s.Background(topBarBG),
				s.BorderWidth(1, 0, 0, 0),
				s.BorderColor(subtleBorder),
			).Children(func() {
				ui.Checkbox(a.includeTrackingCode, "附带追踪编号 (#001…)").Style(s.FontSize(12), s.TextColor(textPrimary))
				ui.Checkbox(a.generateAuditCSV, "生成分发台账 (CSV)").Style(s.FontSize(12), s.TextColor(textPrimary))
				ui.Checkbox(a.perRecipientPassword, "一人一密 (独立密码)").Style(s.FontSize(12), s.TextColor(textPrimary))
			})
			ui.Watch(a.includeTrackingCode.Get, func(_, _ bool) { a.SchedulePreview(false) })
		})
	})
}

func (a *State) buildBatchLeftColumn() {
	ui.Column().Style(
		s.Width(316),
		s.Height(s.Fill),
		s.Padding(14, 16),
		s.Gap(10),
		s.BorderWidth(0, 1, 0, 0),
		s.BorderColor(subtleBorder),
	).Children(func() {
		ui.Text("智能导入名单").Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(textPrimary))

		ui.TextArea(a.pasteInput).
			Placeholder("每行一位，或直接粘贴：\n1. 张三\n2. 市场部\t李四\n王五、赵六，陈七").
			Style(
				s.Width(s.Fill),
				s.Height(150),
				s.FontSize(12),
			)

		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.ButtonBase().OnClick(func() {
				raw := a.pasteInput.Peek()
				if strings.TrimSpace(raw) != "" {
					a.AppendParsedRecipients(raw)
					a.pasteInput.Set("")
				}
			}).Style(
				s.Grow(1),
				s.Height(30),
				s.Radius(7),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Background(goCyanDeep),
				s.Hover(s.Background(goCyan)),
				s.Cursor(s.CursorPointer),
			).Children(func() {
				ui.Text("解析并加入").Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.RGB(255, 255, 255)))
			})

			a.subtleBtn("粘贴板", a.PasteRecipientsFromClipboard)
			a.subtleBtn("导入文件", a.ImportRecipientsFile)
		})

		ui.Show(func() bool { return a.batchNotice.Get() != "" }, func() {
			ui.Text(a.batchNotice.Get).Style(s.FontSize(11.5), s.TextColor(goCyanDeep))
		})

		a.sidebarDivider()

		// 本地常用名单组
		ui.Text("本地常用名单组").Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(textPrimary))
		ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.TextInput(a.newGroupTitle).
				Placeholder("输入新名单组名称").
				Style(s.Grow(1), s.FontSize(12))
			a.subtleBtn("存为常用", a.SaveCurrentAsPresetGroup)
		})

		ui.ScrollView().KeepScrollbars(false).Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				ui.Show(func() bool { return len(a.presetGroups.Get()) == 0 }, func() {
					ui.Text("暂无已保存名单组（纯离线保存于本机配置目录）").Style(
						s.FontSize(11.5),
						s.TextColor(textSecondary),
					)
				}, func() {
					ui.For(a.presetGroups.Get, func(g pdfengine.PresetGroup) string { return g.ID }, func(g pdfengine.PresetGroup) {
						ui.Row().Style(
							s.Width(s.Fill),
							s.Padding(6, 9),
							s.Radius(7),
							s.Align(s.Center),
							s.Gap(6),
							s.Background(cardBG),
							s.BorderWidth(1),
							s.BorderColor(subtleBorder),
						).Children(func() {
							ui.ButtonBase().OnClick(func() { a.LoadPresetGroup(g.ID) }).Style(
								s.Grow(1),
								s.Justify(s.Start),
								s.Cursor(s.CursorPointer),
							).Children(func() {
								ui.Text(fmt.Sprintf("%s (%d)", g.Title, len(g.Names))).Style(
									s.FontSize(12),
									s.TextColor(textPrimary),
									s.MaxLines(1),
								)
							})
							ui.ButtonBase().OnClick(func() { a.DeletePresetGroup(g.ID) }).Style(
								s.Padding(2, 5),
								s.Cursor(s.CursorPointer),
							).Children(func() {
								ui.Text("×").Style(s.FontSize(13), s.TextColor(textSecondary))
							})
						})
					})
				})
			})
		})
	})
}

func (a *State) buildBatchRightColumn() {
	ui.Column().Style(
		s.Grow(1),
		s.Height(s.Fill),
		s.Padding(14, 16),
		s.Gap(10),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(func() string {
				list := a.recipients.Get()
				en := 0
				for _, r := range list {
					if r.Enabled {
						en++
					}
				}
				return fmt.Sprintf("待分发名单（%d / %d）", en, len(list))
			}).Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(textPrimary), s.NoWrap(true))
			ui.Spacer()
			a.tinyLinkBtn("全选", func() { a.SetAllRecipientsEnabled(true) })
			a.tinyLinkBtn("清空", a.ClearRecipients)
		})

		ui.ScrollView().KeepScrollbars(false).Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				ui.Show(func() bool { return len(a.recipients.Get()) == 0 }, func() {
					ui.Box().Style(
						s.Width(s.Fill),
						s.Padding(40, 16),
						s.Align(s.Center),
						s.Justify(s.Center),
					).Children(func() {
						ui.Text("在左侧粘贴名单或导入 TXT/CSV 文件即可自动识别").Style(
							s.FontSize(12),
							s.TextColor(textSecondary),
						)
					})
				}, func() {
					ui.For(a.recipients.Get, func(r pdfengine.BatchRecipient) string { return r.ID }, func(r pdfengine.BatchRecipient) {
						rowSig := ui.NewSignal(r.Enabled)
						ui.Row().Style(
							s.Width(s.Fill),
							s.Padding(7, 10),
							s.Radius(8),
							s.Align(s.Center),
							s.Gap(8),
							s.Background(cardBG),
							s.BorderWidth(1),
							s.BorderColor(subtleBorder),
						).Children(func() {
							ui.Checkbox(rowSig, r.Name).Style(
								s.Grow(1),
								s.FontSize(12.5),
								s.TextColor(textPrimary),
							)
							ui.Watch(rowSig.Get, func(v, prev bool) {
								if v != r.Enabled {
									a.ToggleRecipient(r.ID)
								}
							})

							ui.ButtonBase().OnClick(func() { a.RemoveRecipient(r.ID) }).Style(
								s.Padding(2, 6),
								s.Radius(5),
								s.Hover(s.Background(s.RGBA(214, 54, 65, 0.12))),
								s.Cursor(s.CursorPointer),
							).Children(func() {
								ui.Text("删除").Style(s.FontSize(11.5), s.TextColor(textSecondary))
							})
						})
					})
				})
			})
		})
	})
}

func (a *State) subtleBtn(label string, fn func()) {
	ui.ButtonBase().OnClick(fn).Style(
		s.Height(30),
		s.Padding(0, 10),
		s.Radius(7),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(cardBG),
		s.BorderWidth(1),
		s.BorderColor(strongBorder),
		s.Hover(s.Background(goCyanSoft)),
		s.Cursor(s.CursorPointer),
	).Children(func() {
		ui.Text(label).Style(s.FontSize(12), s.TextColor(textPrimary))
	})
}

func (a *State) tinyLinkBtn(label string, fn func()) {
	ui.ButtonBase().OnClick(fn).Style(
		s.Padding(2, 4),
		s.Cursor(s.CursorPointer),
	).Children(func() {
		ui.Text(label).Style(s.FontSize(11.5), s.TextColor(goCyanDeep))
	})
}
