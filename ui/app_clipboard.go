package ui

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"requestflow/model"
)

// stepClipboard 步骤剪贴板，跨场景生效：右键复制/剪切的步骤存这里，
// 鼠标切换到其它场景文件夹后即可粘贴过去。
// cut=true 表示剪切（粘贴一次后清空），false 表示复制（可多次粘贴）。
type stepClipboard struct {
	steps   []model.Step // 深拷贝的步骤，含 Children/Loop 等整棵子树
	cut     bool
	srcPath string // 来源场景路径，仅用于日志
}

// stepName 返回步骤的展示名，空名回退到类型。
func stepName(s model.Step) string {
	if s.Name != "" {
		return s.Name
	}
	return string(s.Type)
}

// copySteps 把 path 场景 idx 处的步骤深拷贝进剪贴板，不改任何模型。
// cut=true 仅标记剪贴板为剪切态；源步骤的删除由 cutRemoveSource 在循环外执行。
func (a *App) copySteps(path string, idx int, cut bool) {
	steps := a.sceneSteps(path)
	if idx < 0 || idx >= len(steps) {
		return
	}
	a.stepClip = stepClipboard{
		steps:   []model.Step{cloneStep(steps[idx])},
		cut:     cut,
		srcPath: path,
	}
	verb := "已复制步骤"
	if cut {
		verb = "已剪切步骤"
	}
	a.log(verb + "：" + stepName(steps[idx]) + "（可切到其它场景粘贴）")
}

// cutRemoveSource 剪切后从源场景删除该步骤并保存。
// 非当前场景先切换过去，保证删除落在正确文件上。
func (a *App) cutRemoveSource(path string, idx int) {
	if path != "" && path != a.filePath {
		a.switchWorkspaceScene(path)
	}
	a.deleteStep(idx)
	if a.filePath != "" {
		a.saveTo(a.filePath)
	}
}

// pasteSteps 把剪贴板步骤插入 path 场景的 at 位置（0..len，越界自动夹取）。
// 粘贴时重新生成 ID 避免与源步骤冲突；剪切粘贴后清空剪贴板，复制则可反复粘贴。
// 非当前场景先切换过去，保证插入与落盘落在正确文件上。
func (a *App) pasteSteps(path string, at int) {
	if len(a.stepClip.steps) == 0 {
		return
	}
	if path != "" && path != a.filePath {
		a.switchWorkspaceScene(path)
	}
	steps := a.scenario.Steps
	if at < 0 {
		at = 0
	}
	if at > len(steps) {
		at = len(steps)
	}
	adding := make([]model.Step, 0, len(a.stepClip.steps))
	for _, s := range a.stepClip.steps {
		cp := cloneStep(s)
		regenerateStepIDs(&cp) // 整棵子树都重生 ID，避免与源（尤其复制场景）冲突
		adding = append(adding, cp)
	}
	final := make([]model.Step, 0, len(steps)+len(adding))
	final = append(final, steps[:at]...)
	final = append(final, adding...)
	final = append(final, steps[at:]...)
	a.scenario.Steps = final
	a.selectedStep = at
	if a.filePath != "" {
		a.saveTo(a.filePath)
	}
	verb := "已复制粘贴"
	if a.stepClip.cut {
		verb = "已移动粘贴"
		a.stepClip = stepClipboard{} // 剪切是一次性的
	}
	a.log(verb + " " + strconv.Itoa(len(adding)) + " 个步骤到 " + scenarioNameFromFile(path))
	a.openStepTab(a.selectedStep)
}

// regenerateStepIDs 递归为步骤及其所有子步骤重新生成 ID。
// 复制粘贴时若不重生，副本与原步骤 ID 相同会破坏按 ID 定位的逻辑。
func regenerateStepIDs(s *model.Step) {
	s.ID = newID()
	for i := range s.Children {
		regenerateStepIDs(&s.Children[i])
	}
}

// clipPendingOp 菜单回调记录的待执行剪贴板操作。
// ContextMenu 的 Chosen() 在菜单关闭后的帧才报告，若此时直接改模型会与遍历冲突，
// 且局部 ops 已过期。故统一记录到 App 级字段，在 view() 帧首执行。
type clipPendingOp struct {
	op   string // copy | cut | pasteBefore | pasteAfter | pasteStart | pasteEnd | rename
	path string
	idx  int
}

// flushClipPending 在每帧渲染前执行上一帧菜单记录的操作。
func (a *App) flushClipPending() {
	p := a.clipPending
	if p == nil {
		return
	}
	a.clipPending = nil
	switch p.op {
	case "copy":
		a.copySteps(p.path, p.idx, false)
	case "cut":
		a.copySteps(p.path, p.idx, true)
		a.cutRemoveSource(p.path, p.idx)
	case "pasteBefore":
		a.pasteSteps(p.path, p.idx)
	case "pasteAfter":
		a.pasteSteps(p.path, p.idx+1)
	case "pasteStart":
		a.pasteSteps(p.path, 0)
	case "pasteEnd":
		a.pasteSteps(p.path, len(a.sceneSteps(p.path)))
	case "rename":
		a.renameStepFromMenu(p.path, p.idx)
	}
}

// renameStepFromMenu 从右键菜单进入步骤名内联编辑（无需双击），
// 非当前场景先切换过去，避免出现编辑态串到别的步骤。
func (a *App) renameStepFromMenu(path string, idx int) {
	if path != a.filePath && !(path == "" && a.filePath == "") {
		a.switchWorkspaceScene(path)
	}
	steps := a.sceneSteps(path)
	if idx < 0 || idx >= len(steps) {
		return
	}
	a.selectStep(idx)
	a.beginStepNameEdit(&steps[idx])
}

// stepContextMenu 步骤行的右键菜单：复制/剪切/粘贴到上下方。
// 只记录意图到 App 级 pending，帧首统一执行（immediate-mode 约束）。
func (a *App) stepContextMenu(m *ui.Menu, path string, idx int) {
	if m.Item("重命名步骤").Chosen() {
		a.clipPending = &clipPendingOp{op: "rename", path: path, idx: idx}
	}
	m.Separator()
	if m.Item("复制步骤").Chosen() {
		a.clipPending = &clipPendingOp{op: "copy", path: path, idx: idx}
	}
	if m.Item("剪切步骤").Chosen() {
		a.clipPending = &clipPendingOp{op: "cut", path: path, idx: idx}
	}
	if m.Item("粘贴到上方").Chosen() {
		a.clipPending = &clipPendingOp{op: "pasteBefore", path: path, idx: idx}
	}
	if m.Item("粘贴到下方").Chosen() {
		a.clipPending = &clipPendingOp{op: "pasteAfter", path: path, idx: idx}
	}
}

// sceneFolderContextMenu 场景文件夹行的右键菜单：把剪贴板粘贴到本场景开头/末尾。
// 这样鼠标切到任意场景文件夹都能粘贴，实现跨场景移动/复制。
func (a *App) sceneFolderContextMenu(m *ui.Menu, path string) {
	if m.Item("粘贴到本场景开头").Chosen() {
		a.clipPending = &clipPendingOp{op: "pasteStart", path: path}
	}
	if m.Item("粘贴到本场景末尾").Chosen() {
		a.clipPending = &clipPendingOp{op: "pasteEnd", path: path}
	}
}
