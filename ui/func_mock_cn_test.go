package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"requestflow/engine"
)

// 函数手册可按中文习惯关键词检索并展示用例。
func TestFuncManualCNMockDocs(t *testing.T) {
	all := filterFuncDocs("Mock中文")
	if len(all) != 20 {
		t.Fatalf("搜索 Mock中文 应命中 20 个函数，got %d", len(all))
	}
	for _, tc := range []struct{ query, want string }{
		{"生肖", "MockZodiac"},
		{"星座", "MockConstellation"},
		{"号段", "MockPhone"},
		{"金额大写", "MockChineseAmount"},
		{"拼音", "MockPinyinName"},
		{"固话", "MockLandline"},
	} {
		found := false
		for _, d := range filterFuncDocs(tc.query) {
			if d.Name == tc.want {
				found = true
			}
		}
		if !found {
			t.Errorf("搜索 %q 应包含 %s", tc.query, tc.want)
		}
	}
	if _, ok := engine.FuncDocByName("MockPhone"); !ok {
		t.Error("缺少 MockPhone 文档")
	}
	a := &App{}
	a.funcManualQuery = "MockPhone"
	a.openFuncManual()
	tester := ui.NewTester(func(c *ui.Context) {
		a.funcManualModal(c, c.Theme())
	}, 1020, 760)
	tester.Frame()
	if a.funcManualFunc != "MockPhone" {
		t.Errorf("搜索「号段」应选中 MockPhone，got %q", a.funcManualFunc)
	}
	if !tester.HasText("${__MockPhone(prefix)}") {
		t.Error("手册详情应展示 MockPhone 语法")
	}
}

// 中文习惯分组在「函数」插入菜单可选中并插入。
func TestMockCNFuncMenuInsert(t *testing.T) {
	a := &App{}
	target := ""
	tester := ui.NewTester(func(c *ui.Context) {
		a.funcInsertButton(c, c.Theme(), "mockcn", &target, false, nil)
	}, 720, 400)
	tester.Frame()
	if err := tester.Click("函数"); err != nil {
		t.Fatalf("点击函数按钮失败: %v", err)
	}
	var snip funcSnippet
	for _, s := range funcSnippets {
		if s.snippet == "${__MockPhone()}" {
			snip = s
			break
		}
	}
	if snip.snippet == "" {
		t.Fatal("函数菜单缺少 MockPhone")
	}
	if err := tester.ChooseMenuItem(snip.group, snip.label); err != nil {
		t.Fatalf("选择 MockPhone 失败: %v", err)
	}
	tester.Frame()
	if target != snip.snippet {
		t.Errorf("MockPhone 插入 = %q, want %q", target, snip.snippet)
	}
}
