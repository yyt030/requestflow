package ui

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"requestflow/logger"
	"requestflow/version"
)

// ---------- 顶部工具栏（Postman 风格：品牌 + 场景 + 文件/数据/运行分组 + 溢出菜单） ----------
// 布局约定：整条工具栏垂直居中（AlignItems Center），各功能组用等高的工具条容器包裹，
// 组内间距统一、组间用细分隔线，避免纯文字标签与按钮框混排造成的参差观感。
func (a *App) toolbar(c *ui.Context, t *ui.Theme) {
	m := toolbarModeFor(a.win)
	// Wrap 兜底：任何档位下若子元素仍超出容器，换行而非相互重叠/被裁剪。
	ui.Row(c).Gap(10).Padding(10, 14).AlignItems(ui.Center).Wrap().Children(func() {
		// 品牌标识：橙色圆角块 + 名称（窄窗口隐藏副标题）。
		ui.Box(c).Width(28).Height(28).Radius(7).Background(brandOrange).Center().Children(func() {
			ui.Text(c, "R").FontSize(fs(15)).Bold().TextColor(ui.RGB(255, 255, 255))
		})
		ui.Column(c).Gap(0).Children(func() {
			ui.Text(c, "RequestFlow").FontSize(fs(14)).Bold().SingleLine()
			if m >= tbMedium {
				ui.Text(c, "request流程自动化").FontSize(fs(9)).TextColor(t.TextMuted).SingleLine()
			}
		})
		toolbarDivider(c, t)
		a.workspaceEnvControls(c, t, m)
		toolbarDivider(c, t)
		// 当前场景名（窄窗口隐藏，避免挤占核心按钮）。
		if m >= tbMedium {
			ui.Text(c, a.scenario.Name).FontSize(fs(12)).Bold().SingleLine()
		}
		ui.Spacer(c)

		// ── 全局搜索：过滤左侧导航列表（窄窗口隐藏/缩窄）──
		if sw := toolbarSearchWidth(m); sw > 0 {
			_, _, searchKey, _, _ := shortcutHints()
			ui.SearchField(c, &a.globalSearch).Placeholder("搜索场景 / 步骤 / URL…").
				Tooltip("过滤场景名、步骤名、类型与 URL（"+searchKey+" 聚焦）").
				Width(sw).FocusBind(&a.focusTarget, focusTarget("global"))
		}

		// ── 文件组：新建 / 打开 / 保存（统一图标按钮，等高对齐） ──
		saveKey, runKey, _, _, reportKey := shortcutHints()
		toolbarGroup(c, t, func() {
			if toolbarIconButton(c, t, "new", iconNew, "新建场景", t.Text).Clicked() {
				a.newScenario()
			}
			if toolbarIconButton(c, t, "open", iconOpen, "打开场景", t.Text).Clicked() {
				a.openScenario()
			}
			if toolbarIconButton(c, t, "save", iconSave, "保存场景（"+saveKey+"）", t.Text).Clicked() {
				a.saveScenario()
			}
		})
		toolbarDivider(c, t)

		// ── 数据组：导入（统一入口）/ 数据驱动 ──
		toolbarGroup(c, t, func() {
			// 导入入口统一到一个菜单，避免 cURL 与 Postman/OpenAPI 分散两处让用户找错。
			importBtn := ui.ButtonBase(c.Key("import")).Height(30).Padding(0, 10).Radius(6).
				AlignItems(ui.Center).Cursor(ui.CursorPointer)
			if importBtn.Hovered() {
				importBtn.Background(t.SurfaceHover).Border(1, t.Border)
			} else {
				importBtn.Border(1, t.Border.Mix(t.Surface, 0.35))
			}
			importBtn.Children(func() {
				ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, iconImport).Size(15, 15).TextColor(t.Text)
					if m >= tbMedium {
						ui.Text(c, "导入").FontSize(fs(12)).SingleLine()
						ui.Icon(c, iconChevronDown).Size(11, 11).TextColor(t.TextMuted)
					}
				})
			})
			importBtn.PopoverMenuButton(func(m *ui.Menu) {
				if m.Item("从 cURL 粘贴").Chosen() {
					a.openImport("curl")
				}
				if m.Item("导入 Postman / OpenAPI 文件").Chosen() {
					a.openImport("file")
				}
			})
			dataBtn := ui.ButtonBase(c.Key("data")).Height(30).Padding(0, 10).Radius(6).
				Tooltip("用 CSV/JSON 数据逐行运行场景（先预览列名与前 5 行，确认后再运行）").
				AlignItems(ui.Center).Cursor(ui.CursorPointer)
			if dataBtn.Hovered() {
				dataBtn.Background(t.SurfaceHover).Border(1, t.Border)
			} else {
				dataBtn.Border(1, t.Border.Mix(t.Surface, 0.35))
			}
			dataBtn.Children(func() { toolbarLabel(c, t, m, iconData, "数据驱动", t.Text) })
			if dataBtn.Clicked() {
				a.pickDataFile()
			}
		})
		toolbarDivider(c, t)

		// ── 运行组：停止 / 运行 ──
		toolbarGroup(c, t, func() {
			stopBtn := ui.ButtonBase(c.Key("stop")).Size(30, 30).Radius(6).
				Tooltip("停止运行").AlignItems(ui.Center).Justify(ui.Center).
				Cursor(ui.CursorPointer).Disabled(!a.running)
			if stopBtn.Hovered() && a.running {
				stopBtn.Background(t.SurfaceHover)
			}
			if !a.running {
				stopBtn.Border(1, t.Border.Mix(t.Surface, 0.55))
			} else {
				stopBtn.Border(1, t.Border)
			}
			stopBtn.Children(func() {
				col := t.TextMuted
				if a.running {
					col = t.Danger
				}
				ui.Icon(c, iconStop).Size(15, 15).TextColor(col)
			})
			if stopBtn.Clicked() {
				a.stop()
			}
			runBtn := ui.ButtonBase(c.Key("run")).Height(30).Padding(0, 12).Radius(6).
				Tooltip("一键运行整个场景（" + runKey + "）").
				AlignItems(ui.Center).Cursor(ui.CursorPointer).Disabled(a.running)
			if a.running {
				runBtn.Background(t.Accent.Mix(t.Surface, 0.6))
			} else if runBtn.Hovered() {
				runBtn.Background(t.AccentHover)
			} else {
				runBtn.Background(t.Accent)
			}
			runBtn.Children(func() {
				ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, iconPlay).Size(15, 15).TextColor(t.AccentText)
					ui.Text(c, "运行").FontSize(fs(12)).Bold().TextColor(t.AccentText).SingleLine()
				})
			})
			if runBtn.Clicked() {
				a.run()
			}
		})
		toolbarDivider(c, t)

		// ── 溢出菜单：次要功能（历史 / 报告 / 导入 API / 关于） ──
		toolbarGroup(c, t, func() {
			moreBtn := ui.ButtonBase(c.Key("more")).Height(30).Padding(0, 10).Radius(6).
				AlignItems(ui.Center).Cursor(ui.CursorPointer)
			if moreBtn.Hovered() {
				moreBtn.Background(t.SurfaceHover).Border(1, t.Border)
			} else {
				moreBtn.Border(1, t.Border.Mix(t.Surface, 0.35))
			}
			moreBtn.Children(func() { toolbarLabel(c, t, m, iconMore, "更多", t.Text) })
			moreBtn.PopoverMenuButton(func(m *ui.Menu) {
				if m.Item("请求历史").Chosen() {
					a.openHistory()
				}
				reportLabel := "导出测试报告（" + reportKey + "）"
				if a.lastResult == nil && len(a.dataResults) == 0 {
					reportLabel = "导出测试报告（先运行场景后可用）"
				}
				if m.Item(reportLabel).Disabled(a.lastResult == nil && len(a.dataResults) == 0).Chosen() {
					a.exportReport()
				}
				m.Separator()
				if m.Item("动态函数手册").Shortcut(0, ui.KeyF1).Chosen() {
					a.openFuncManual()
				}
				if m.Item("关于 RequestFlow " + version.Short()).Chosen() {
					a.showAbout()
				}
			})
		})
		toolbarDivider(c, t)

		// ── 辅助面板：顶栏按钮下拉气泡，点外部 / Esc 自动收起 ──
		drawerLabel := "辅助面板"
		if a.drawerOpen {
			drawerLabel = "收起面板"
		}
		drawerIconCol := t.Text
		if a.drawerOpen {
			drawerIconCol = brandOrange
		}
		drawerBtn := ui.ButtonBase(c.Key("drawer")).Height(30).Padding(0, 10).Radius(6).
			Tooltip("变量 / 代码 / 历史 / 流程变量（点外部或 Esc 自动收起）").
			AlignItems(ui.Center).Cursor(ui.CursorPointer)
		if drawerBtn.Hovered() {
			drawerBtn.Background(t.SurfaceHover).Border(1, t.Border)
		} else {
			drawerBtn.Border(1, t.Border.Mix(t.Surface, 0.35))
		}
		drawerBtn.Children(func() { toolbarLabel(c, t, m, iconPanel, drawerLabel, drawerIconCol) })
		if drawerBtn.Clicked() {
			a.drawerOpen = !a.drawerOpen
		}
		// 气泡锚定在按钮下方右对齐，宽度 380、高度 560；点外部或 Esc 由 Popover 自动关闭。
		ui.Popover(c, drawerBtn, &a.drawerOpen, func() {
			ui.Column(c).Width(380).Height(560).Children(func() {
				a.rightDrawer(c, t)
			})
		})
	})
}

// toolbarDivider 工具栏分组之间的细竖线，高度与按钮对齐。
func toolbarDivider(c *ui.Context, t *ui.Theme) {
	ui.Box(c).Width(1).Height(26).Background(t.Border.Mix(t.Surface, 0.15))
}

// toolbarGroup 用等高、垂直居中的容器包裹一组工具按钮，组间由调用方插入分隔线。
func toolbarGroup(c *ui.Context, t *ui.Theme, fn func()) {
	ui.Row(c).Gap(4).AlignItems(ui.Center).Children(fn)
}

// confirmDeleteEnv 删除当前环境前二次确认，避免误删整组环境变量。

// confirmDeleteEnv 删除当前环境前二次确认，避免误删整组环境变量。
func (a *App) confirmDeleteEnv() {
	env := a.scenario.ActiveEnv
	if env == "" {
		return
	}
	go func() {
		res, _ := mygo.Dialog.Message(mygo.MessageOptions{
			Parent:  a.win,
			Type:    mygo.MessageWarning,
			Title:   "删除环境",
			Message: "确定删除环境「" + env + "」及其全部变量吗？此操作不可撤销。",
			Buttons: []string{"取消", "删除"},
		})
		if res.Button == 1 {
			delete(a.scenario.Environments, env)
			a.scenario.ActiveEnv = ""
			a.activeEnvBuf = ""
			a.log("已删除环境 " + env)
		}
	}()
}

// openImport 统一导入入口：curl=打开粘贴面板，file=选择 Postman/OpenAPI 文件。

// openImport 统一导入入口：curl=打开粘贴面板，file=选择 Postman/OpenAPI 文件。
func (a *App) openImport(mode string) {
	a.showImport = true
	a.showHistory = false
	a.importMsg = ""
	a.mainTab = 0
	if mode == "file" {
		a.importAPIFile()
	}
}

// showAbout 弹出"关于"对话框展示完整版本信息。
// Dialog.Message 会阻塞，因此放到独立 goroutine 中调用。
func (a *App) showAbout() {
	go func() {
		detail := version.Detail()
		switch {
		case logger.Enabled():
			if p := logger.Path(); p != "" {
				detail += "\n\n日志文件:\n" + p
			}
		case logger.Err() != nil:
			detail += "\n\n⚠ 日志未启用:\n" + logger.Err().Error()
		default:
			detail += "\n\n文件日志：未开启（默认不生成日志文件；加 -log 或 -logdir 开启）"
		}
		_, _ = mygo.Dialog.Message(mygo.MessageOptions{
			Parent:  a.win,
			Type:    mygo.MessageInfo,
			Title:   "关于 RequestFlow",
			Message: version.String(),
			Detail:  detail,
			Buttons: []string{"确定"},
		})
	}()
}

// ---------- 左侧：文件树风格场景导航 ----------
