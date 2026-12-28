package ui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"requestflow/model"
)

// writeScene 把场景写入临时文件并返回路径。
func writeScene(t *testing.T, dir, name string, steps ...model.Step) string {
	t.Helper()
	path := filepath.Join(dir, name)
	sc := model.Scenario{Name: name, Steps: steps}
	data, err := json.Marshal(sc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

// namedStep 构造一个带唯一 ID 与嵌套子步骤的步骤，用于验证深拷贝。
func namedStep(id, name string, withChild bool) model.Step {
	s := model.Step{ID: id, Name: name, Type: model.StepRequest, Enabled: true,
		Headers: map[string]string{"X-ID": id}}
	if withChild {
		s.Type = model.StepLoop
		s.Children = []model.Step{{ID: id + "-child", Name: name + "-子", Type: model.StepRequest}}
	}
	return s
}

// 复制不应改动源场景，且剪贴板内容是深拷贝（改副本不影响源）。
func TestCopyStepsDeepClone(t *testing.T) {
	dir := t.TempDir()
	pa := writeScene(t, dir, "a.json", namedStep("id1", "步骤1", true))
	a := &App{scenario: &model.Scenario{Steps: []model.Step{namedStep("id1", "步骤1", true)}}}
	a.filePath = pa
	a.selectedStep = -1

	a.copySteps(pa, 0, false)
	if len(a.stepClip.steps) != 1 || a.stepClip.cut {
		t.Fatalf("复制态剪贴板异常: %+v", a.stepClip)
	}
	// 改剪贴板副本的 map 与子步骤，源场景不应变化。
	a.stepClip.steps[0].Headers["X-ID"] = "CHANGED"
	a.stepClip.steps[0].Children[0].Name = "CHANGED"
	if a.scenario.Steps[0].Headers["X-ID"] != "id1" || a.scenario.Steps[0].Children[0].Name != "步骤1-子" {
		t.Fatal("复制不是深拷贝：改动剪贴板影响了源场景")
	}
}

// 剪切：剪贴板记录 cut 态，源步骤从场景删除并落盘。
func TestCutStepsRemovesSource(t *testing.T) {
	dir := t.TempDir()
	pa := writeScene(t, dir, "a.json", namedStep("id1", "1", false), namedStep("id2", "2", false), namedStep("id3", "3", false))
	a := &App{scenario: &model.Scenario{Steps: []model.Step{namedStep("id1", "1", false), namedStep("id2", "2", false), namedStep("id3", "3", false)}}}
	a.filePath = pa
	a.selectedStep = -1

	a.copySteps(pa, 1, true)
	a.cutRemoveSource(pa, 1)
	if !a.stepClip.cut {
		t.Fatal("剪切后剪贴板应标记 cut")
	}
	if got := a.stepOrder(); got != "13" {
		t.Fatalf("剪切后源场景步骤=%s, 期望 13", got)
	}
	data, _ := os.ReadFile(pa)
	var saved model.Scenario
	json.Unmarshal(data, &saved)
	s := ""
	for _, st := range saved.Steps {
		s += st.Name
	}
	if s != "13" {
		t.Fatalf("剪切未落盘, 落盘=%s", s)
	}
}

// 跨场景粘贴：切到 B 场景后插入步骤，ID 重新生成，剪切态粘贴后清空。
func TestPasteStepsCrossScene(t *testing.T) {
	dir := t.TempDir()
	pa := writeScene(t, dir, "a.json", namedStep("src-id", "源", true))
	pb := writeScene(t, dir, "b.json", namedStep("b1", "甲", false), namedStep("b2", "乙", false))
	a := &App{scenario: &model.Scenario{Steps: []model.Step{namedStep("src-id", "源", true)}}}
	a.filePath = pa
	a.selectedStep = -1

	// 从 A 剪切唯一步骤。
	a.copySteps(pa, 0, true)
	a.cutRemoveSource(pa, 0) // A 场景变空
	// 切到 B 场景，粘贴到末尾。
	a.switchWorkspaceScene(pb)
	if a.filePath != pb {
		t.Fatalf("未切换到 B 场景, filePath=%s", a.filePath)
	}
	a.pasteSteps(pb, len(a.scenario.Steps))
	if got := a.stepOrder(); got != "甲乙源" {
		t.Fatalf("B 场景粘贴后=%s, 期望 甲乙源", got)
	}
	// 粘贴生成新 ID，且子步骤也跟随。
	pasted := a.scenario.Steps[2]
	if pasted.ID == "src-id" || pasted.ID == "" {
		t.Fatalf("粘贴步骤 ID 未重新生成: %q", pasted.ID)
	}
	if len(pasted.Children) != 1 || pasted.Children[0].ID == "src-id-child" {
		t.Fatalf("子步骤未一并深拷贝/重生 ID: %+v", pasted.Children)
	}
	// 剪切一次性：粘贴后剪贴板清空。
	if len(a.stepClip.steps) != 0 {
		t.Fatalf("剪切粘贴后剪贴板应清空: %+v", a.stepClip)
	}
	// 落盘验证。
	data, _ := os.ReadFile(pb)
	var saved model.Scenario
	json.Unmarshal(data, &saved)
	if len(saved.Steps) != 3 || saved.Steps[2].Name != "源" {
		t.Fatalf("跨场景粘贴未落盘: %+v", saved.Steps)
	}
}

// 复制可多次粘贴；粘贴到指定索引（非末尾）。
func TestCopyPasteMultipleTimes(t *testing.T) {
	dir := t.TempDir()
	pa := writeScene(t, dir, "a.json", namedStep("s", "源", false))
	a := &App{scenario: &model.Scenario{Steps: []model.Step{namedStep("s", "源", false)}}}
	a.filePath = pa
	a.selectedStep = -1

	a.copySteps(pa, 0, false)
	// 连续粘贴两次到末尾，源仍保留（复制不删源）。
	a.pasteSteps(pa, len(a.scenario.Steps))
	a.pasteSteps(pa, len(a.scenario.Steps))
	if got := a.stepOrder(); got != "源源源" {
		t.Fatalf("复制多次粘贴=%s, 期望 源源源", got)
	}
	// 剪贴板仍非空（复制可反复粘贴）。
	if len(a.stepClip.steps) == 0 {
		t.Fatal("复制态粘贴后剪贴板不应清空")
	}
	// 插到开头。
	a.pasteSteps(pa, 0)
	if got := a.stepOrder(); got != "源源源源" || a.scenario.Steps[0].ID == "s" {
		t.Fatalf("粘贴到开头异常: %s / 首ID=%s", got, a.scenario.Steps[0].ID)
	}
}

// 空剪贴板粘贴不应 panic，也不改变场景。
func TestPasteEmptyClipboard(t *testing.T) {
	a := &App{scenario: &model.Scenario{Steps: []model.Step{namedStep("x", "甲", false)}}}
	a.selectedStep = -1
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("空剪贴板粘贴 panic: %v", r)
			}
		}()
		a.pasteSteps("", 0)
	}()
	if got := a.stepOrder(); got != "甲" {
		t.Fatalf("空粘贴改变了场景: %s", got)
	}
}

// flushClipPending 按 op 分发到正确操作：cut 会删源、pasteEnd 追加到末尾。
func TestFlushClipPending(t *testing.T) {
	dir := t.TempDir()
	pa := writeScene(t, dir, "a.json", namedStep("a1", "甲", false), namedStep("a2", "乙", false))
	a := &App{scenario: &model.Scenario{Steps: []model.Step{namedStep("a1", "甲", false), namedStep("a2", "乙", false)}}}
	a.filePath = pa
	a.selectedStep = -1

	// 记录剪切意图，帧首执行。
	a.clipPending = &clipPendingOp{op: "cut", path: pa, idx: 0}
	a.flushClipPending()
	if a.clipPending != nil {
		t.Fatal("flush 后 pending 应清空")
	}
	if got := a.stepOrder(); got != "乙" {
		t.Fatalf("cut 后=%s, 期望 乙", got)
	}
	// 记录粘贴到末尾意图。
	a.clipPending = &clipPendingOp{op: "pasteEnd", path: pa}
	a.flushClipPending()
	if got := a.stepOrder(); got != "乙甲" {
		t.Fatalf("pasteEnd 后=%s, 期望 乙甲", got)
	}
}

// 回归案例 REG-UI-003（v1.43.0）：右键菜单全部粘贴意图分发。
// 步骤菜单产出 pasteBefore/pasteAfter，场景文件夹菜单产出 pasteStart/pasteEnd；
// 这些意图都经 App 级 clipPending 在帧首执行，覆盖全部四种落位。
func TestClipPendingAllMenuOps(t *testing.T) {
	dir := t.TempDir()
	pa := writeScene(t, dir, "a.json", namedStep("a1", "甲", false), namedStep("a2", "乙", false))
	a := &App{scenario: &model.Scenario{Steps: []model.Step{namedStep("a1", "甲", false), namedStep("a2", "乙", false)}}}
	a.filePath = pa
	a.selectedStep = -1

	// 复制「甲」，随后依次验证三种菜单落位。
	a.clipPending = &clipPendingOp{op: "copy", path: pa, idx: 0}
	a.flushClipPending()
	if len(a.stepClip.steps) == 0 || a.stepClip.cut {
		t.Fatal("复制后剪贴板应保留且非剪切态")
	}

	a.clipPending = &clipPendingOp{op: "pasteBefore", path: pa, idx: 1}
	a.flushClipPending()
	if got := a.stepOrder(); got != "甲甲乙" {
		t.Fatalf("pasteBefore 后=%s, 期望 甲甲乙", got)
	}

	a.clipPending = &clipPendingOp{op: "pasteAfter", path: pa, idx: 0}
	a.flushClipPending()
	if got := a.stepOrder(); got != "甲甲甲乙" {
		t.Fatalf("pasteAfter 后=%s, 期望 甲甲甲乙", got)
	}

	a.clipPending = &clipPendingOp{op: "pasteStart", path: pa}
	a.flushClipPending()
	if got := a.stepOrder(); got != "甲甲甲甲乙" {
		t.Fatalf("pasteStart 后=%s, 期望 甲甲甲甲乙", got)
	}
	if a.clipPending != nil {
		t.Fatal("所有 pending 执行后应清空")
	}
	// 粘贴再生的 ID 不应与原有 ID 冲突。
	seen := map[string]bool{}
	for _, s := range a.scenario.Steps {
		if s.ID == "" {
			t.Fatal("粘贴步骤 ID 不应为空")
		}
		if seen[s.ID] {
			t.Fatalf("粘贴步骤 ID 重复: %s", s.ID)
		}
		seen[s.ID] = true
	}
}

// newSceneStepOps 初始值应为「无操作」（拖拽/删除走局部 ops，剪贴板走 pending）。
func TestSceneStepOpsDefaults(t *testing.T) {
	ops := newSceneStepOps()
	if ops.dragFrom != -1 || ops.dragTo != -1 || ops.deleteIdx != -1 || ops.dropPending {
		t.Fatalf("newSceneStepOps 初始值异常: %+v", ops)
	}
}
