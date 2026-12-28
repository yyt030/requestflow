package ui

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/egoist/mygo/ui"

	"requestflow/model"
)

// ── 统一侧栏树 ──
// 树里只有场景（文件夹节点）与它们的步骤——请求字段内联在步骤中，步骤即请求。
// 点步骤即在主区打开该步骤的完整编辑器（请求字段 + 提取/断言）。
// 步骤的拖拽排序与删除也在本树完成，主区不再单独显示步骤列表。

// stepDragRef 步骤拖拽载荷：带场景路径，避免把 A 场景的步骤拖进 B 场景时索引错位。
type stepDragRef struct {
	path string
	idx  int
}

// sceneStepOps 单个场景内步骤节点的交互意图。immediate-mode 下遍历时不能改切片，
// 先把拖拽/删除意图记录在这里，循环外统一执行。
// 复制/剪切/粘贴走 App 级 clipPending（ContextMenu 回调时机不同），不进本结构。
type sceneStepOps struct {
	dragFrom, dragTo int
	dropPending      bool
	deleteIdx        int
}

func newSceneStepOps() sceneStepOps {
	return sceneStepOps{dragFrom: -1, dragTo: -1, deleteIdx: -1}
}

// unifiedTree 从根开始渲染整棵侧栏树：场景 → 步骤，底部折叠 History。
func (a *App) unifiedTree(c *ui.Context, t *ui.Theme) {
	a.scenesTreeFolder(c, t)
	ui.Box(c).Height(8)
	a.historyTreeFolder(c, t)
}

// treeFlag 读取分组展开态；未记录时返回默认值（当前场景默认展开）。
func (a *App) treeFlag(m map[string]bool, key string, def bool) bool {
	if v, ok := m[key]; ok {
		return v
	}
	return def
}

// sceneSteps 返回某个场景的步骤摘要：当前场景直接用内存模型，其它场景按需读盘并缓存。
func (a *App) sceneSteps(path string) []model.Step {
	if path == a.filePath || (path == "" && a.filePath == "") {
		return a.scenario.Steps
	}
	if a.sceneStepCache == nil {
		a.sceneStepCache = map[string][]model.Step{}
	}
	if steps, ok := a.sceneStepCache[path]; ok {
		return steps
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var sc model.Scenario
	if json.Unmarshal(data, &sc) != nil {
		return nil
	}
	a.sceneStepCache[path] = sc.Steps
	return sc.Steps
}

// scenesTreeFolder 工作区每个场景直接作为顶层文件夹节点（不再套 Flows 分组），
// 展开后显示该场景的步骤。
func (a *App) scenesTreeFolder(c *ui.Context, t *ui.Theme) {
	paths := a.workspace.files
	if len(paths) == 0 {
		paths = []string{a.filePath} // 无工作区时显示当前（demo）场景
	}
	for _, path := range paths {
		a.sceneTreeFolder(c, t, path)
	}
	// 「新建场景」入口已移到「资源管理器」标题栏右侧，与折叠按钮并排，
	// 不再夹在场景列表中间，避免与步骤/场景节点混在一起。
}

// stepMatchesSearch 判断步骤是否命中侧栏搜索词（名称或类型，忽略大小写与前后空白）。
func stepMatchesSearch(step *model.Step, q string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return true
	}
	return strings.Contains(strings.ToLower(step.Name), q) ||
		strings.Contains(strings.ToLower(string(step.Type)), q)
}

// sceneTreeFolder 单个场景文件夹节点：点箭头展开步骤，点其中的步骤即切换场景并编辑。
// 场景行右侧不再放「打开」按钮——展开后点步骤更直接，避免冗余入口。
func (a *App) sceneTreeFolder(c *ui.Context, t *ui.Theme, path string) {
	if a.sceneExpanded == nil {
		a.sceneExpanded = map[string]bool{}
	}
	isCurrent := path == a.filePath || (path == "" && a.filePath == "")
	name := scenarioNameFromFile(path)
	if isCurrent {
		name = a.scenario.Name
	}
	key := path
	if key == "" {
		key = "current-demo"
	}
	open := a.treeFlag(a.sceneExpanded, key, isCurrent)
	steps := a.sceneSteps(path)
	// 所有交互意图先记录，循环外统一执行，避免 immediate-mode 遍历中改切片。
	ops := newSceneStepOps()
	sceneRow := a.treeFolderRow(c, t, "tree-scene-"+key, &open, iconFolder, brandOrange, func() {
		nb := ui.Text(c, name).FontSize(fs(11)).SingleLine()
		if isCurrent {
			nb.Bold().TextColor(t.Accent)
		}
		ui.Text(c, fmt.Sprintf("(%d)", len(steps))).FontSize(fs(10)).TextColor(t.TextMuted)
	}, nil)
	// 场景文件夹右键：把剪贴板步骤粘贴到本场景开头/末尾，支持跨场景移动。
	sceneRow.ContextMenu(func(m *ui.Menu) { a.sceneFolderContextMenu(m, path) })
	a.sceneExpanded[key] = open
	if !open {
		// 折叠时也要执行文件夹右键的粘贴意图（菜单在折叠行上也能触发）。
		a.applySceneOps(path, isCurrent, &ops)
		return
	}
	q := strings.ToLower(strings.TrimSpace(a.stepSearch))
	shown := 0
	for i := range steps {
		step := &steps[i]
		if !stepMatchesSearch(step, q) {
			continue
		}
		row := a.sceneStepRow(c, t, path, i, step, isCurrent, &ops)
		// 整行作为拖拽源（携带场景路径 + 索引）与放置目标。
		row.Drag(stepDragRef{path: path, idx: i})
		if src, ok := ui.Drop[stepDragRef](row); ok && src.path == path && src.idx != i {
			ops.dragFrom, ops.dragTo, ops.dropPending = src.idx, i, true
		}
		shown++
	}
	// 循环外统一执行所有意图（重排/删除/复制/剪切/粘贴）。
	// 这些操作读写内存模型 a.scenario，非当前场景在各自方法内会先切换过去再执行。
	a.applySceneOps(path, isCurrent, &ops)
	if shown == 0 {
		text := "  （空场景，点下方 ＋ 新建步骤）"
		if q != "" {
			text = "  没有匹配的步骤"
		}
		ui.Text(c, text).FontSize(fs(10)).TextColor(t.TextMuted).Padding(4)
	}
	// 新建步骤入口（统一）：弹出菜单列出全部 11 种类型，HTTP 请求置顶。
	// 全应用只此一处新建入口；流程视图里的「新建步骤」已移除，标签栏「＋」是新建标签页。
	treeLine(c, "tree-new-step-"+key, nil, nil, func() {
		add := ui.ButtonBase(c.Key("btn")).Grow(1).Padding(2, 0).Radius(4).
			Justify(ui.Start).AlignItems(ui.Center).Cursor(ui.CursorPointer)
		if add.Hovered() {
			add.Background(t.SurfaceHover)
		}
		add.Children(func() {
			label := "新建步骤"
			if !isCurrent {
				label = "新建步骤（先切换到此场景）"
			}
			ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, iconPlus).Size(12, 12).TextColor(t.TextMuted)
				ui.Text(c, label).FontSize(fs(11)).TextColor(t.TextMuted)
			})
		})
		add.PopoverMenuButton(func(m *ui.Menu) {
			buildNewStepMenu(m, func(typ model.StepType) {
				a.addStepToScene(path, typ)
			})
		})
	}, nil)
}

// applySceneOps 在遍历循环外统一执行一个场景内的拖拽/删除意图。
// 复制/剪切/粘贴由 App 级 clipPending 在帧首执行，不经过这里。
func (a *App) applySceneOps(path string, isCurrent bool, ops *sceneStepOps) {
	if ops.dropPending {
		if !isCurrent {
			a.switchWorkspaceScene(path)
		}
		a.reorderStep(ops.dragFrom, ops.dragTo)
	}
	if ops.deleteIdx >= 0 {
		if !isCurrent {
			a.switchWorkspaceScene(path)
		}
		a.deleteStep(ops.deleteIdx)
		if a.filePath != "" {
			a.saveTo(a.filePath)
		}
	}
}

// sceneStepRow 场景下的单个步骤节点：点击选中并打开配置，双击 HTTP 步骤进入调试，
// 行尾保留删除按钮，整行可拖拽排序（拖拽在外层 sceneTreeFolder 设置）。
// 非当前场景的步骤在被操作前会先切换到该场景，保证后续编辑落在正确场景上。
func (a *App) sceneStepRow(c *ui.Context, t *ui.Theme, path string, idx int, step *model.Step, isCurrent bool, ops *sceneStepOps) ui.Element {
	selected := isCurrent && idx == a.selectedStep
	sc := stepColors[step.Type]
	iconColor := sc
	enableTip := "点击禁用此步骤"
	if !step.Enabled {
		iconColor = t.TextMuted
		enableTip = "点击启用此步骤"
	}
	name := step.Name
	if name == "" {
		name = string(step.Type)
	}
	nameColor := t.Text
	if selected {
		nameColor = t.Accent
	} else if !step.Enabled {
		nameColor = t.TextMuted
	}
	line := treeLine(c, fmt.Sprintf("tree-step-%s-%d", path, idx), nil,
		func() {
			fileIconBtn := ui.ButtonBase(c.Key("en")).Size(16, 16).Radius(4).
				Tooltip(enableTip).Cursor(ui.CursorPointer)
			fileIconBtn.Children(func() {
				ui.Icon(c, iconFile).Size(13, 13).TextColor(iconColor)
			})
			if fileIconBtn.Hovered() {
				fileIconBtn.Background(t.SurfaceHover)
			}
			if fileIconBtn.Clicked() {
				if !isCurrent {
					a.switchWorkspaceScene(path)
				}
				a.scenario.Steps[idx].Enabled = !a.scenario.Steps[idx].Enabled
			}
		},
		func() {
			row := ui.ButtonBase(c.Key("name")).Grow(1).Padding(2, 0).Radius(4).
				Justify(ui.Start).AlignItems(ui.Center).Cursor(ui.CursorPointer).
				Tooltip("点击选中并配置；双击 HTTP 请求进入调试")
			if selected {
				row.Background(t.Accent.Mix(t.Surface, 0.86))
			} else if row.Hovered() {
				row.Background(t.SurfaceHover)
			}
			row.Children(func() {
				nb := ui.Text(c, name).FontSize(fs(11)).SingleLine()
				if selected {
					nb.Bold()
				}
				nb.TextColor(nameColor)
			})
			if row.Clicked() {
				if !isCurrent {
					a.switchWorkspaceScene(path)
				}
				// 方案 C：点步骤即在主区打开该步骤的完整编辑标签（请求 + 流程一屏）。
				a.selectStep(idx)
				a.openStepTab(idx)
			}
			if row.DoubleClicked() {
				if !isCurrent {
					a.switchWorkspaceScene(path)
				}
				a.selectStep(idx)
				a.openStepTab(idx)
				a.openStepDebug(idx)
			}
		},
		func() {
			// 行尾删除按钮：删除意图交给外层循环外统一执行（immediate-mode 下
			// 遍历时不改切片），非当前场景会先切换过去再删。
			if stepToolButton(c, t, "del", iconDelete, "删除步骤", false, true).Clicked() {
				ops.deleteIdx = idx
			}
		})
	// 步骤行右键：复制 / 剪切 / 粘贴到上下。
	// 意图写入 App 级 clipPending，帧首统一执行（ContextMenu 回调时机所致）。
	line.ContextMenu(func(m *ui.Menu) { a.stepContextMenu(m, path, idx) })
	return line
}
