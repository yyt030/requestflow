package ui

import (
	"github.com/egoist/mygo/ui"

	"requestflow/model"
)

// ---------- 左侧：Postman 风格的统一集合树 ----------
// 各场景（展开为步骤）、History 合并成一棵可展开的树，
// 不再用 Segmented 分块切换——所有内容在同一棵树里一眼可见。
func (a *App) sidebar(c *ui.Context, t *ui.Theme) {
	// 折叠态：只留一条窄栏与展开按钮。
	if a.sidebarCollapsed {
		ui.Column(c).Fill().AlignItems(ui.Center).Padding(6, 4).Gap(10).Background(t.Surface).Children(func() {
			collapseBtn := ui.ButtonBase(c.Key("expand")).Size(26, 26).Radius(5).
				Tooltip("展开左侧栏").AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
			if collapseBtn.Hovered() {
				collapseBtn.Background(t.SurfaceHover)
			}
			collapseBtn.Children(func() {
				ui.Icon(c, iconChevronRight).Size(15, 15).TextColor(t.TextMuted)
			})
			if collapseBtn.Clicked() {
				a.sidebarCollapsed = false
			}
			ui.Text(c, "树").FontSize(10).TextColor(t.TextMuted)
		})
		return
	}
	ui.Column(c).Fill().Children(func() {
		// 面板标题栏：命名空间 + 折叠按钮。
		ui.Row(c).Padding(12, 12, 8, 12).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, iconFolder).Size(16, 16).TextColor(brandOrange)
			ui.Text(c, "资源管理器").FontSize(13).Bold()
			ui.Spacer(c)
			// 新建场景：放在标题栏右侧，与折叠按钮并排（标准 IDE 习惯）。
			newSceneBtn := ui.ButtonBase(c.Key("new-scene")).Size(26, 26).Radius(5).
				Tooltip("新建场景").AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
			if newSceneBtn.Hovered() {
				newSceneBtn.Background(t.SurfaceHover)
			}
			newSceneBtn.Children(func() {
				ui.Icon(c, iconPlus).Size(15, 15).TextColor(t.TextMuted)
			})
			if newSceneBtn.Clicked() {
				a.openWorkspaceNew()
			}
			foldBtn := ui.ButtonBase(c.Key("collapse")).Size(26, 26).Radius(5).
				Tooltip("折叠左侧栏").AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
			if foldBtn.Hovered() {
				foldBtn.Background(t.SurfaceHover)
			}
			foldBtn.Children(func() {
				ui.Icon(c, iconChevronLeft).Size(15, 15).TextColor(t.TextMuted)
			})
			if foldBtn.Clicked() {
				a.sidebarCollapsed = true
			}
		})
		// 全局搜索：与顶栏输入联动，一处过滤整棵树的请求 / 步骤 / 场景。
		search := a.globalSearch
		ui.Row(c).Padding(0, 12, 8, 12).Children(func() {
			if ui.SearchField(c, &search).Placeholder("搜索请求 / 步骤 / 场景…").Changed() {
				a.globalSearch = search
				a.stepSearch = search
			}
		})
		ui.Scroll(c).Grow(1).Padding(2, 8, 10, 8).Children(func() {
			a.unifiedTree(c, t)
		})
	})
}

// fileTree 当前场景的步骤树：可折叠根节点（场景名 + 重命名入口）+ 步骤列表。
// 变量区已迁到左侧「变量」标签，工作区标签只保留场景与步骤。
func (a *App) fileTree(c *ui.Context, t *ui.Theme) {
	a.treeFolderRow(c, t, "folder-scene", &a.showSteps, iconFolder, brandOrange, func() {
		a.sceneNameNode(c, t)
	}, func() {
		if treeIconButton(c, t, "rename", iconEdit, "重命名场景", t.TextMuted, 22).Clicked() {
			a.openNameEdit()
		}
	})
	if a.showSteps {
		a.stepList(c, t)
	}
}

// treeLine 统一的树行布局：固定「箭头槽16 + 图标槽16 + 文字区(Grow)」+ 可选尾部。
// 所有层级（根节点/步骤/变量）都用它，文字起点恒为 4+16+4+16+4=44px，严格左对齐。
// 子节点没有折叠箭头时传 nil，箭头槽留空但占位，保证文字不错位。
func treeLine(c *ui.Context, key string, arrow, icon, body, tail func()) ui.Element {
	row := ui.Row(c.Key(key)).Gap(4).Padding(3, 4).AlignItems(ui.Center)
	row.Children(func() {
		ui.Box(c).Width(16).Height(18).Center().Children(func() {
			if arrow != nil {
				arrow()
			}
		})
		ui.Box(c).Width(16).Height(18).Center().Children(func() {
			if icon != nil {
				icon()
			}
		})
		ui.Row(c).Grow(1).AlignItems(ui.Center).Children(func() {
			if body != nil {
				body()
			}
		})
		if tail != nil {
			tail()
		}
	})
	return row
}

// treeFolderRow 文件夹根节点行：折叠箭头 + 文件夹图标 + 标题 + 尾部操作。
func (a *App) treeFolderRow(c *ui.Context, t *ui.Theme, key string, open *bool, icon *ui.SVG, iconColor ui.Color, label func(), tail func()) {
	treeLine(c, key,
		func() {
			arrow := iconChevronRight
			if *open {
				arrow = iconChevronDown
			}
			tog := ui.ButtonBase(c.Key("tog")).Width(16).Height(18).Radius(4).
				Justify(ui.Center).AlignItems(ui.Center).Cursor(ui.CursorPointer).Tooltip("展开/折叠")
			if tog.Hovered() {
				tog.Background(t.SurfaceHover)
			}
			tog.Children(func() {
				ui.Icon(c, arrow).Size(11, 11).TextColor(t.TextMuted)
			})
			if tog.Clicked() {
				*open = !*open
			}
		},
		func() { ui.Icon(c, icon).Size(14, 14).TextColor(iconColor) },
		label, tail)
}

// treeTextButton 树节点内的轻量文字按钮：默认透明无边框，仅 hover 时浅色高亮。
// 用于侧栏的重命名/删除/新建等操作，避免标准 Button 的灰底方块破坏树的纯文本观感。
func treeTextButton(c *ui.Context, t *ui.Theme, key, label, tip string, col ui.Color, width float32) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Radius(4).Padding(2, 4).
		Label(tip).Tooltip(tip).Cursor(ui.CursorPointer).Justify(ui.Center).AlignItems(ui.Center)
	if width > 0 {
		b.Width(width)
	}
	if b.Hovered() {
		b.Background(t.SurfaceHover)
	}
	b.Children(func() {
		ui.Text(c, label).FontSize(11).TextColor(col)
	})
	return b
}

// treeIconButton 树节点内的轻量图标按钮：与 treeTextButton 同尺寸、同 hover 反馈，
// 但用 SVG 图标替代 Unicode 符号，保证与树中其它图标基线一致。
func treeIconButton(c *ui.Context, t *ui.Theme, key string, icon *ui.SVG, tip string, col ui.Color, width float32) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Radius(4).
		Label(tip).Tooltip(tip).Cursor(ui.CursorPointer).Justify(ui.Center).AlignItems(ui.Center)
	if width > 0 {
		b.Width(width)
	}
	if b.Hovered() {
		b.Background(t.SurfaceHover)
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(13, 13).TextColor(col)
	})
	return b
}

// newStepMenuTypes 是「新建步骤」菜单的唯一类型定义：HTTP 请求置顶（最常用），其余按类别排列。
// 左侧统一场景树是新建步骤的唯一入口，所有类型都从这里选，避免多处菜单漂移。
var newStepMenuTypes = []struct {
	label string
	typ   model.StepType
}{
	{"HTTP 请求", model.StepRequest},
	{"TCP Socket", model.StepTCP},
	{"循环 / 翻页", model.StepLoop},
	{"条件分支", model.StepBranch},
	{"多分支 switch", model.StepSwitch},
	{"并行扇出", model.StepParallel},
	{"扇入合并(门控)", model.StepMerge},
	{"内置处理", model.StepProcess},
	{"自定义脚本", model.StepScript},
	{"独立断言", model.StepAssert},
	{"导出结果", model.StepExport},
}

// buildNewStepMenu 构建统一的新建步骤菜单，onPick 在选中某类型时回调。
func buildNewStepMenu(m *ui.Menu, onPick func(model.StepType)) {
	for _, item := range newStepMenuTypes {
		it := item
		if m.Item("+ " + it.label).Chosen() {
			onPick(it.typ)
		}
	}
}

// addStepToScene 在指定场景末尾新建一个步骤：非当前场景先切过去，再追加、保存、打开编辑。
// path 为空表示当前场景。供左侧统一树的「＋ 新建步骤」菜单调用。
func (a *App) addStepToScene(path string, typ model.StepType) {
	if path != "" && path != a.filePath {
		a.switchWorkspaceScene(path)
	}
	a.appendStep(typ)
	if a.filePath != "" {
		a.saveTo(a.filePath)
	}
	a.openStepTab(a.selectedStep)
}
