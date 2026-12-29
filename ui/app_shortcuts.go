package ui

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// focusTarget 配合 FocusBind 实现「Ctrl+F 聚焦搜索」：值带递增序号，
// 保证重复按键或焦点移走后再次按键都能把焦点拉回搜索框。
type focusTarget string

// registerShortcuts 在窗口级注册高频快捷键（模态框打开时自动不注册，避免误触发）。
// Ctrl/Cmd 由 ui.Cmd 按平台自动选择：macOS 为 Command，其它平台为 Control。
func (a *App) registerShortcuts(c *ui.Context) {
	c.OnWindowShortcut(ui.Cmd, ui.KeyS, func() {
		a.saveScenario()
	})
	c.OnWindowShortcut(0, ui.KeyF5, func() {
		if !a.running {
			a.run()
		}
	})
	c.OnWindowShortcut(ui.Cmd, ui.KeyF, func() {
		a.focusSearch()
	})
	c.OnWindowShortcut(ui.Cmd, ui.KeyEnter, func() {
		if !a.debugSending {
			a.debugSendCurrent()
		}
	})
	c.OnWindowShortcut(ui.Cmd, ui.KeyE, func() {
		if a.lastResult != nil || len(a.dataResults) > 0 {
			a.exportReport()
		}
	})
	// F1：打开动态函数手册（与「更多 / 函数」菜单入口一致）。
	c.OnWindowShortcut(0, ui.KeyF1, func() {
		a.openFuncManual()
	})
}

// focusSearch 请求把键盘焦点移到侧栏搜索框。
func (a *App) focusSearch() {
	a.focusSearchSeq++
	a.focusTarget = focusTarget(fmt.Sprintf("search-%d", a.focusSearchSeq))
}

// focusSearchValue 返回当前帧应绑定到侧栏搜索框的 FocusBind 值。
func (a *App) focusSearchValue() focusTarget {
	return focusTarget(fmt.Sprintf("search-%d", a.focusSearchSeq))
}

// shortcutHints 返回用于 tooltip 的快捷键说明（按平台显示 Ctrl / ⌘）。
func shortcutHints() (save, run, search, send, report string) {
	mod := "Ctrl+"
	if ui.Cmd == ui.Super {
		mod = "⌘"
	}
	return mod + "S", "F5", mod + "F", mod + "Enter", mod + "E"
}
