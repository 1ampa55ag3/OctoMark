package app

import (
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func primaryMod() ui.Modifiers {
	if runtime.GOOS == "darwin" {
		return ui.Super
	}
	return ui.Ctrl
}

// View 构建 OctoMarkGo 顶层 Liquid Glass 原生界面（柔和冷灰底景 + 悬浮玻璃侧栏 + 悬浮玻璃顶栏 + 悬浮控制岛）。
func (a *State) View() {
	if ctx := ui.Current(); ctx != nil {
		a.uiCtx = ctx
	}

	mod := primaryMod()
	ui.Shortcut(0, ui.KeyLeft, a.PrevPage)
	ui.Shortcut(0, ui.KeyRight, a.NextPage)
	ui.Shortcut(mod, ui.KeyEqual, a.ZoomIn)
	ui.Shortcut(mod, ui.KeyMinus, a.ZoomOut)
	ui.Shortcut(mod, ui.Key0, a.ResetZoom)
	ui.Shortcut(mod, ui.KeyO, a.OpenPDFDialog)
	ui.Shortcut(mod, ui.KeyE, a.TriggerExport)

	theme := ui.LightTheme().WithAccent(s.RGB(44, 49, 58))
	if ctx := ui.Current(); ctx != nil && ctx.Theme().Dark {
		theme = ui.DarkTheme().WithAccent(s.RGB(218, 224, 234))
	}

	ui.Themed(theme).Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
	).Children(func() {
		ui.ZStack().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Overflow(s.Clip),
		).Children(func() {
			// Layer 0: 低饱和银灰冷光层次底景（为上方所有 Liquid Glass 提供真实折射景深）
			a.buildStageBackdrop()

			// 顶部边缘隐形拖动条（方便隐藏系统标题栏后在最顶部任意空白处拖动窗口）
			ui.Box().DragWindow().Style(
				s.Position(s.Absolute),
				s.Top(0),
				s.Left(0),
				s.Right(0),
				s.Height(14),
			)

			// Layer 1: 右侧沉浸预览舞台 + 悬浮玻璃顶栏 + 悬浮玻璃底岛
			a.buildPreviewStage()

			// Layer 2: 左侧悬浮 Liquid Glass 控制面板
			a.buildFloatingGlassSidebar()
		})

		a.buildBatchDialog()
		a.buildHistoryDialog()
	})
}
