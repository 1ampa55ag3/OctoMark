package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/1ampa55ag3/OctoMark/internal/pdfengine"
)

func (a *State) buildHistoryDialog() {
	ui.Dialog(a.historyDialogOpen, func(panel ui.Element) {
		panel.Style(
			s.Width(640),
			s.Height(520),
			s.Padding(0),
			s.Gap(0),
			s.Radius(16),
			s.BorderWidth(1),
			s.BorderColor(glassRim),
			s.Shadow(glassPanelShadow),
			s.Overflow(s.Clip),
		).Material(glass.Glass{
			Style:   glass.Regular,
			Clarity: 0.14,
		})

		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			// 顶栏
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(50),
				s.Padding(0, 18),
				s.Align(s.Center),
				s.Gap(10),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(subtleBorder),
			).Children(func() {
				ui.Text("分发历史").Style(s.FontSize(14.5), s.FontWeight(s.Semibold), s.TextColor(textPrimary))
				ui.Spacer()
				ui.Show(func() bool { return len(a.history.Get()) > 0 }, func() {
					ui.ButtonBase().OnClick(a.ClearHistory).Style(
						s.Padding(4, 8),
						s.Radius(7),
						s.Hover(s.Background(s.RGBA(206, 52, 62, 0.10))),
						s.Cursor(s.CursorPointer),
					).Children(func() {
						ui.Text("清空").Style(s.FontSize(12), s.TextColor(dangerRed))
					})
				})
				ui.ButtonBase().OnClick(func() { a.historyDialogOpen.Set(false) }).Style(
					s.Padding(5, 14),
					s.Radius(8),
					s.Background(accentPrimary),
					s.Hover(s.Background(accentHover)),
					s.Cursor(s.CursorPointer),
				).Children(func() {
					ui.Text("完成").Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(accentText))
				})
			})

			// 搜索过滤栏
			ui.Box().Style(
				s.Width(s.Fill),
				s.Padding(12, 18, 6, 18),
			).Children(func() {
				ui.TextInput(a.historyQuery).
					Placeholder("搜索文件名、水印文案或接收对象").
					Style(s.Width(s.Fill), s.FontSize(12.5))
			})

			// 列表区
			filtered := func() []pdfengine.HistoryEntry {
				all := a.history.Get()
				q := strings.ToLower(strings.TrimSpace(a.historyQuery.Get()))
				if q == "" {
					return all
				}
				out := make([]pdfengine.HistoryEntry, 0, len(all))
				for _, h := range all {
					hay := strings.ToLower(h.SourceName + " " + h.WatermarkPreview + " " + strings.Join(h.Recipients, " "))
					if strings.Contains(hay, q) {
						out = append(out, h)
					}
				}
				return out
			}

			ui.ScrollView().KeepScrollbars(false).Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(8, 18, 16, 18), s.Gap(8)).Children(func() {
					ui.Show(func() bool { return len(filtered()) == 0 }, func() {
						ui.Box().Style(
							s.Width(s.Fill),
							s.Padding(72, 16),
							s.Align(s.Center),
							s.Justify(s.Center),
						).Children(func() {
							ui.Text("暂无分发记录").Style(s.FontSize(13), s.TextColor(textSecondary))
						})
					}, func() {
						ui.For(filtered, func(h pdfengine.HistoryEntry) string { return h.ID }, func(h pdfengine.HistoryEntry) {
							a.buildHistoryRow(h)
						})
					})
				})
			})
		})
	})
}

func (a *State) buildHistoryRow(h pdfengine.HistoryEntry) {
	modeBadge := "单份"
	if h.Mode == pdfengine.ModeBatch {
		modeBadge = fmt.Sprintf("批量 %d 份", len(h.Recipients))
	}
	metaParts := []string{
		h.Timestamp.Format("2006.01.02 15:04"),
		modeBadge,
		pdfengine.FormatBytes(h.TotalBytes),
	}
	if h.PerRecipientPassword {
		metaParts = append(metaParts, "一人一密")
	}

	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(11, 13),
		s.Gap(6),
		s.Radius(11),
		s.Background(cardBG),
		s.BorderWidth(1),
		s.BorderColor(subtleBorder),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(h.SourceName).Style(
				s.FontSize(13),
				s.FontWeight(s.Semibold),
				s.TextColor(textPrimary),
				s.Grow(1),
				s.MaxLines(1),
			)
			ui.Text(strings.Join(metaParts, " · ")).Style(
				s.FontSize(11),
				s.FontFeatures("tnum"),
				s.TextColor(textSecondary),
				s.NoWrap(true),
			)
		})

		ui.Text(h.WatermarkPreview).Style(
			s.FontSize(12),
			s.TextColor(textSecondary),
			s.MaxLines(1),
		)

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			if len(h.Recipients) > 0 {
				previewNames := strings.Join(h.Recipients, "、")
				ui.Text(previewNames).Style(
					s.FontSize(11.5),
					s.TextColor(textSecondary),
					s.Grow(1),
					s.MaxLines(1),
				)
			} else {
				ui.Spacer()
			}

			a.historyActionBtn("复用配置", func() { a.ApplyHistoryEntry(h) })
			if reveal := h.PrimaryRevealPath(); reveal != "" {
				a.historyActionBtn("显示文件", func() { a.RevealPath(reveal) })
			}
			ui.ButtonBase().OnClick(func() { a.DeleteHistoryEntry(h.ID) }).Style(
				s.Padding(4, 7),
				s.Radius(6),
				s.Hover(s.Background(s.RGBA(206, 52, 62, 0.10))),
				s.Cursor(s.CursorPointer),
			).Children(func() {
				ui.Text("删除").Style(s.FontSize(11.5), s.TextColor(textSecondary))
			})
		})
	})
}

func (a *State) historyActionBtn(label string, fn func()) {
	ui.ButtonBase().OnClick(fn).Style(
		s.Padding(4, 9),
		s.Radius(6),
		s.Background(accentSoft),
		s.Hover(s.Background(accentSoftHov)),
		s.Cursor(s.CursorPointer),
	).Children(func() {
		ui.Text(label).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(textPrimary))
	})
}
