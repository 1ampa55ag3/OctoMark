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

// View 构建 OctoMarkGo 顶层双栏原生桌面界面（左控制栏 + 右沉浸预览舞台 + 独立批量弹窗）。
func (a *State) View() {
	if ctx := ui.Current(); ctx != nil {
		a.uiCtx = ctx
	}

	// 全局键盘快捷键：翻页与缩放（macOS 用 Cmd，Windows/Linux 用 Ctrl）
	mod := primaryMod()
	ui.Shortcut(0, ui.KeyLeft, a.PrevPage)
	ui.Shortcut(0, ui.KeyRight, a.NextPage)
	ui.Shortcut(mod, ui.KeyEqual, a.ZoomIn)
	ui.Shortcut(mod, ui.KeyMinus, a.ZoomOut)
	ui.Shortcut(mod, ui.Key0, a.ResetZoom)
	ui.Shortcut(mod, ui.KeyO, a.OpenPDFDialog)
	ui.Shortcut(mod, ui.KeyE, a.TriggerExport)

	theme := ui.LightTheme().WithAccent(goCyanDeep)
	if ctx := ui.Current(); ctx != nil && ctx.Theme().Dark {
		theme = ui.DarkTheme().WithAccent(goCyan)
	}

	ui.Themed(theme).Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(stageBG),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Background(stageBG),
		).Children(func() {
			a.buildSidebar()
			a.buildPreviewPane()
		})

		a.buildBatchDialog()
	})
}
