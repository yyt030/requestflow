package ui

import (
	"path/filepath"

	"github.com/egoist/mygo/ui"
)

// workspaceEnvControls 顶栏的「工作区切换 + 环境选择」两个控件。
// 从 toolbar 拆出，保持单文件行数在约束内；两者都是「SVG 图标 + 文字」的
// 等高按钮（高 30，与工具栏其它控件一致），图标与文字基线严格对齐。
func (a *App) workspaceEnvControls(c *ui.Context, t *ui.Theme, m toolbarMode) {
	// ── 工作区切换：点击选择场景工作区目录 ──
	wsName := "工作区"
	if a.workspace.dir != "" {
		wsName = filepath.Base(a.workspace.dir)
	}
	wsTip := "切换场景工作区目录：" + wsName
	wsBtn := ui.ButtonBase(c.Key("ws")).Height(30).Padding(0, 10).Radius(6).
		Tooltip(wsTip).AlignItems(ui.Center).Cursor(ui.CursorPointer)
	if wsBtn.Hovered() {
		wsBtn.Background(t.SurfaceHover).Border(1, t.Border)
	} else {
		wsBtn.Border(1, t.Border.Mix(t.Surface, 0.35))
	}
	wsBtn.Children(func() {
		if m >= tbNarrow {
			toolbarIconLabel(c, t, iconWorkspace, truncateRunes(wsName, 12), t.Text)
		} else {
			ui.Icon(c, iconWorkspace).Size(15, 15).TextColor(t.Text)
		}
	})
	if wsBtn.Clicked() {
		a.openWorkspace()
	}

	// ── 环境选择：弹出菜单列出所有环境 + 无环境 ──
	envName := a.scenario.ActiveEnv
	if envName == "" {
		envName = "无环境"
	}
	envBtn := ui.ButtonBase(c.Key("env")).Height(30).Padding(0, 10).Radius(6).
		Tooltip("环境：" + envName + "（可切换 / 新建 / 管理环境变量）").AlignItems(ui.Center).Cursor(ui.CursorPointer)
	if envBtn.Hovered() {
		envBtn.Background(t.SurfaceHover).Border(1, t.Border)
	} else {
		envBtn.Border(1, t.Border.Mix(t.Surface, 0.35))
	}
	envBtn.Children(func() {
		ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, iconEnv).Size(15, 15).TextColor(t.Text)
			if m >= tbNarrow {
				ui.Text(c, truncateRunes(envName, 12)).FontSize(fs(12)).SingleLine()
				ui.Icon(c, iconChevronDown).Size(11, 11).TextColor(t.TextMuted)
			}
		})
	})
	envBtn.PopoverMenuButton(func(m *ui.Menu) {
		if m.Item("无环境").Chosen() {
			a.scenario.ActiveEnv = ""
			a.log("已切换到环境：无环境")
		}
		for _, name := range a.scenario.EnvNames() {
			env := name
			if m.Item(env).Chosen() {
				a.scenario.ActiveEnv = env
				a.log("已切换到环境：" + env)
			}
		}
		m.Separator()
		if m.Item("新建环境…").Chosen() {
			a.openEnvCreate()
		}
		if m.Item("管理环境变量…").Chosen() {
			a.drawerOpen = true
			a.drawerSection = 0
			a.log("已打开辅助面板 → 环境变量")
		}
	})
}
