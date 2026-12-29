package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"requestflow/engine"
	"requestflow/model"
)

// 回归案例 REG-UI-007（v1.43.5 修复）：步骤名编辑态 Escape 取消 + 右键重命名入口（D4）。
// 现象：编辑态按 Escape 无反应，必须点 ✕；右键菜单没有重命名入口，只能双击。
func TestStepNameEscapeCancelAndRenameMenu(t *testing.T) {
	a := &App{
		scenario: &model.Scenario{Name: "测试", Steps: []model.Step{
			{ID: "s1", Name: "原始名称", Type: model.StepRequest, Method: "GET", URL: "/get"},
		}},
		selectedStep: 0,
		tabDirty:     map[string]string{},
		workTabs:     []workTab{{kind: "step", step: 0}},
		activeWork:   0,
	}
	a.beginStepNameEdit(&a.scenario.Steps[0])
	if !a.stepNameEditing || a.stepNameBuf != "原始名称" {
		t.Fatalf("进入编辑态失败: editing=%v buf=%q", a.stepNameEditing, a.stepNameBuf)
	}
	a.stepNameBuf = "未提交的改动"
	tester := ui.NewTester(func(c *ui.Context) { a.editor(c, c.Theme()) }, 1440, 720)
	tester.Frame()
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if a.stepNameEditing {
		t.Error("Escape 应退出步骤名编辑态")
	}
	if a.stepNameBuf != "" {
		t.Errorf("取消编辑应清空缓冲，得到 %q", a.stepNameBuf)
	}
	if a.scenario.Steps[0].Name != "原始名称" {
		t.Errorf("Escape 不应改动步骤名，得到 %q", a.scenario.Steps[0].Name)
	}

	// 右键「重命名步骤」记录 pending，帧首统一执行后进入编辑态。
	a.clipPending = &clipPendingOp{op: "rename", path: "", idx: 0}
	a.flushClipPending()
	if !a.stepNameEditing || a.selectedStep != 0 || a.stepNameBuf != "原始名称" {
		t.Errorf("右键重命名后应进入选中步骤的编辑态: editing=%v sel=%d buf=%q",
			a.stepNameEditing, a.selectedStep, a.stepNameBuf)
	}
	a.cancelStepNameEdit()
	if a.stepNameEditing || a.stepNameBuf != "" {
		t.Error("cancelStepNameEdit 应清空编辑状态")
	}
}

// 回归案例 REG-UI-008（v1.43.5 修复）：保存状态语义与真实内容一致（D6）。
// 现象：未关联文件显示「○ 未保存」，有路径恒显示「● 已保存」，即使内容已改未落盘。
func TestSaveStatusSemantics(t *testing.T) {
	a := &App{
		scenario: &model.Scenario{Name: "状态", Steps: []model.Step{{ID: "s1", Name: "A"}}},
	}
	tester := ui.NewTester(func(c *ui.Context) { a.statusBar(c, c.Theme()) }, 1440, 60)
	tester.Frame()
	if !tester.HasText("○ 未关联文件") {
		t.Error("未关联文件应显示「○ 未关联文件」")
	}
	if a.hasUnsavedChanges() {
		t.Error("未关联文件时不应误报「未保存修改」")
	}

	a.filePath = "/tmp/demo.json"
	a.markScenarioSaved()
	tester.Frame()
	if !tester.HasText("● 已保存") {
		t.Error("载入/保存后应显示「● 已保存」")
	}
	if a.hasUnsavedChanges() {
		t.Error("刚保存时不应有未保存改动")
	}

	a.scenario.Steps[0].Name = "改过"
	tester.Frame()
	if !tester.HasText("● 未保存修改") {
		t.Error("内容改动后应显示「● 未保存修改」")
	}
	if !a.hasUnsavedChanges() {
		t.Error("内容变化应被指纹检出")
	}
	a.markScenarioSaved()
	tester.Frame()
	if !tester.HasText("● 已保存") {
		t.Error("再次保存后应恢复「● 已保存」")
	}
}

// 回归案例 REG-UI-009（v1.43.5 修复）：JSONPath 占位截断（D5）与搜索覆盖场景/URL。
func TestJSONPathPlaceholderAndSearchScope(t *testing.T) {
	if !strings.Contains(jsonPathPlaceholder, "原文本不变") {
		t.Errorf("占位应保留「原文本不变」说明，得到 %q", jsonPathPlaceholder)
	}
	if n := len([]rune(jsonPathPlaceholder)); n > 18 {
		t.Errorf("占位(%d 字)过长，240px 输入框可能截断: %q", n, jsonPathPlaceholder)
	}

	step := &model.Step{Name: "登录", Type: model.StepRequest, URL: "https://api.example.com/login"}
	cases := []struct {
		q    string
		want bool
	}{
		{"", true}, {"登录", true}, {"request", true}, {"API.EXAMPLE", true}, {"不存在", false},
	}
	for _, tc := range cases {
		if got := stepMatchesSearch(step, tc.q); got != tc.want {
			t.Errorf("stepMatchesSearch(%q)=%v, 期望 %v", tc.q, got, tc.want)
		}
	}
	if !sceneMatchesSearch("订单流程", "订单") || sceneMatchesSearch("订单流程", "无关") {
		t.Error("场景名搜索判定错误")
	}
	a := &App{
		filePath: "",
		scenario: &model.Scenario{Name: "默认场景", Steps: []model.Step{*step}},
	}
	if !a.sceneHasMatchingStep("", "api.example.com") {
		t.Error("场景应按步骤 URL 命中搜索")
	}
	if a.sceneHasMatchingStep("", "no-match-url") {
		t.Error("不应命中不存在的 URL")
	}
}

// 回归案例 REG-UI-010（v1.43.5 修复）：数据驱动先预览列名与前 5 行，确认后再运行。
func TestDataPreviewBeforeRun(t *testing.T) {
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "rows.csv")
	content := "name,age\nalice,18\nbob,20\ncarol,22\ndave,24\neve,26\nfrank,28\n"
	if err := os.WriteFile(csvPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	p := prepareDataPreview(csvPath)
	if p.err != "" || !p.open {
		t.Fatalf("预览应成功打开: err=%q open=%v", p.err, p.open)
	}
	if len(p.rows) != 6 || len(p.cols) != 2 || p.cols[0] != "age" || p.cols[1] != "name" {
		t.Errorf("预览列/行数不符: rows=%d cols=%v", len(p.rows), p.cols)
	}
	// 预览阶段不自动设置 dataFile，避免误选即运行。
	if p.path != csvPath {
		t.Errorf("预览路径={%q}, 期望 %q", p.path, csvPath)
	}

	jsonPath := filepath.Join(dir, "rows.json")
	if err := os.WriteFile(jsonPath, []byte(`[{"k":"v"},{"k":"w"}]`), 0644); err != nil {
		t.Fatal(err)
	}
	pj := prepareDataPreview(jsonPath)
	if pj.err != "" || len(pj.rows) != 2 || pj.cols[0] != "k" {
		t.Errorf("JSON 数据集预览失败: err=%q rows=%d cols=%v", pj.err, len(pj.rows), pj.cols)
	}

	bad := prepareDataPreview(filepath.Join(dir, "bad.json"))
	if bad.err == "" || len(bad.rows) != 0 {
		t.Errorf("损坏文件应返回错误而非启动运行: err=%q rows=%d", bad.err, len(bad.rows))
	}
}

// 回归案例 REG-UI-012（v1.43.5 修复）：右键菜单与环境下拉的入口可发现性。
func TestMenuEntriesDiscoverable(t *testing.T) {
	a := &App{scenario: &model.Scenario{Name: "菜单", Steps: []model.Step{
		{ID: "s1", Name: "登录", Type: model.StepRequest},
	}}}
	// 步骤右键菜单应提供「重命名步骤」，不必依赖用户发现双击。
	stepTester := ui.NewTester(func(c *ui.Context) {
		ui.Text(c, "登录").ContextMenu(func(m *ui.Menu) { a.stepContextMenu(m, "", 0) })
	}, 400, 300)
	stepTester.Frame()
	if err := stepTester.RightClick("登录"); err != nil {
		t.Fatalf("右键步骤行失败: %v", err)
	}
	menu := stepTester.Menu()
	found := false
	for _, item := range menu {
		if item == "重命名步骤" {
			found = true
		}
	}
	if !found {
		t.Errorf("步骤右键菜单缺少「重命名步骤」: %v", menu)
	}
	if err := stepTester.ChooseMenuItem("重命名步骤"); err != nil {
		t.Fatalf("选择重命名失败: %v", err)
	}
	stepTester.Frame()
	if a.clipPending == nil || a.clipPending.op != "rename" {
		t.Errorf("选择重命名应记录 rename 意图，得到 %+v", a.clipPending)
	}

	// 顶栏环境下拉应提供「新建环境…」与「管理环境变量…」。
	envTester := ui.NewTester(func(c *ui.Context) {
		a.workspaceEnvControls(c, c.Theme(), tbWide)
	}, 800, 120)
	envTester.Frame()
	if err := envTester.Click("无环境"); err != nil {
		t.Fatalf("点击环境按钮失败: %v", err)
	}
	envMenu := envTester.Menu()
	want := map[string]bool{"新建环境…": false, "管理环境变量…": false}
	for _, item := range envMenu {
		if _, ok := want[item]; ok {
			want[item] = true
		}
	}
	for label, ok := range want {
		if !ok {
			t.Errorf("环境下拉缺少 %q: %v", label, envMenu)
		}
	}
}

// 回归案例 REG-UI-011（v1.43.5 修复）：快捷键提示、变量来源优先级、确认修改清除脏标记。
func TestShortcutHintsVariableSourceAndConfirmDirty(t *testing.T) {
	save, run, search, send, report := shortcutHints()
	for _, hint := range []string{save, run, search, send, report} {
		if hint == "" {
			t.Fatal("快捷键提示不应为空")
		}
	}
	if !strings.Contains(save, "S") || run != "F5" || !strings.Contains(search, "F") ||
		!strings.Contains(send, "Enter") || !strings.Contains(report, "E") {
		t.Errorf("快捷键提示不符: %s %s %s %s %s", save, run, search, send, report)
	}

	a := &App{
		scenario: &model.Scenario{
			Variables:    map[string]string{"g": "1"},
			Environments: map[string]map[string]string{"dev": {"e": "2"}},
			ActiveEnv:    "dev",
		},
		dataResults: []engine.DatasetResult{{Vars: map[string]interface{}{"row": "3"}}},
	}
	cases := []struct{ key, want string }{
		{"row", "行数据"}, {"e", "环境变量"}, {"g", "全局变量"}, {"token", "流程变量"},
	}
	for _, tc := range cases {
		if got := a.variableSource(tc.key); got != tc.want {
			t.Errorf("variableSource(%q)=%q, 期望 %q", tc.key, got, tc.want)
		}
	}
	v1 := a.focusSearchValue()
	a.focusSearch()
	v2 := a.focusSearchValue()
	if v1 == v2 {
		t.Error("重复按 Ctrl+F 应产生不同的 FocusBind 值以重新聚焦")
	}

	step := &model.Step{ID: "s1", Name: "X", Type: model.StepRequest}
	a.tabDirty = map[string]string{}
	_ = a.tabIsDirty(step, "Headers") // 写入基线
	step.Headers = map[string]string{"A": "1"}
	if !a.tabIsDirty(step, "Headers") {
		t.Error("改动后应标记脏标签")
	}
	a.confirmStepDirty(step)
	if a.tabIsDirty(step, "Headers") {
		t.Error("确认修改后应清除当前步骤的脏标记")
	}
}
