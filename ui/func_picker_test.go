package ui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"requestflow/model"
)

func TestInsertSnippetAtCaretAndAppend(t *testing.T) {
	// 光标处插入（保留两侧内容）
	v := "abcd"
	insertSnippetAt(&v, "${__time()}", false, 2, 2)
	if v != "ab${__time()}cd" {
		t.Errorf("光标插入 = %q", v)
	}
	// 选中一段时替换选区；anchor>caret 自动交换
	v = "abcdef"
	insertSnippetAt(&v, "X", false, 4, 1)
	if v != "aXef" {
		t.Errorf("替换选区 = %q", v)
	}
	// 无光标：空串直接写入
	v = ""
	insertSnippetAt(&v, "S", false, 0, 0)
	if v != "S" {
		t.Errorf("空目标插入 = %q", v)
	}
	// 无光标：多行字段另起一行，行内字段直接拼接
	v = "X-A: 1"
	insertSnippetAt(&v, "S", true, 0, 0)
	if v != "X-A: 1\nS" {
		t.Errorf("多行追加 = %q", v)
	}
	v = "http://x/"
	insertSnippetAt(&v, "S", false, 0, 0)
	if v != "http://x/S" {
		t.Errorf("行内追加 = %q", v)
	}
	// 已有换行结尾时不重复补换行
	v = "a\n"
	insertSnippetAt(&v, "S", true, 0, 0)
	if v != "a\nS" {
		t.Errorf("已换行追加 = %q", v)
	}
}

// 函数菜单包含所有预置函数，点击即插入；插入位置遵循光标记录。
func TestFuncInsertMenuInsertsSnippet(t *testing.T) {
	a := &App{}
	target := "http://x/"
	tester := ui.NewTester(func(c *ui.Context) {
		tt := c.Theme()
		ui.TextInput(c, &target)
		a.funcInsertButton(c, tt, "test", &target, false, nil)
	}, 720, 300)
	tester.Frame()
	if err := tester.Click("函数"); err != nil {
		t.Fatalf("点击函数按钮失败: %v", err)
	}
	menu := tester.Menu()
	for _, g := range []string{"时间", "随机", "数据", "转换", "Mock身份", "Mock网络", "Mock业务", "Mock中文身份", "Mock中文业务"} {
		found := false
		for _, it := range menu {
			if it == g {
				found = true
			}
		}
		if !found {
			t.Errorf("函数菜单缺少分组 %q: %v", g, menu)
		}
	}
	if err := tester.ChooseMenuItem(funcSnippets[0].group, funcSnippets[0].label); err != nil {
		t.Fatalf("选择菜单项失败: %v", err)
	}
	tester.Frame()
	if target != "http://x/"+funcSnippets[0].snippet {
		t.Errorf("插入结果 = %q, want 追加 %q", target, funcSnippets[0].snippet)
	}

	// 有光标记录时插入到光标处
	target = "abc"
	a.captureCaret("test2", 1, 1)
	tester2 := ui.NewTester(func(c *ui.Context) {
		tt := c.Theme()
		ui.TextInput(c, &target)
		a.funcInsertButton(c, tt, "test2", &target, false, nil)
	}, 720, 300)
	tester2.Frame()
	if err := tester2.Click("函数"); err != nil {
		t.Fatalf("点击函数按钮失败: %v", err)
	}
	if err := tester2.ChooseMenuItem(funcSnippets[0].group, funcSnippets[0].label); err != nil {
		t.Fatalf("选择菜单项失败: %v", err)
	}
	tester2.Frame()
	if target != "a"+funcSnippets[0].snippet+"bc" {
		t.Errorf("光标处插入结果 = %q", target)
	}
}

// Mock 造数分组在「函数」菜单可选中并插入。
func TestMockFuncMenuInsert(t *testing.T) {
	a := &App{}
	target := ""
	tester := ui.NewTester(func(c *ui.Context) {
		a.funcInsertButton(c, c.Theme(), "mock", &target, false, nil)
	}, 720, 400)
	tester.Frame()
	if err := tester.Click("函数"); err != nil {
		t.Fatalf("点击函数按钮失败: %v", err)
	}
	var snip funcSnippet
	for _, s := range funcSnippets {
		if s.snippet == "${__MockIDCard()}" {
			snip = s
			break
		}
	}
	if snip.snippet == "" {
		t.Fatal("函数菜单缺少 MockIDCard")
	}
	if err := tester.ChooseMenuItem(snip.group, snip.label); err != nil {
		t.Fatalf("选择 MockIDCard 失败: %v", err)
	}
	tester.Frame()
	if target != snip.snippet {
		t.Errorf("Mock 函数插入 = %q, want %q", target, snip.snippet)
	}
}

// 请求体旁同样提供变量/函数按钮；函数直接写入步骤 Body 模型。
func TestBodyFuncInsertWritesModel(t *testing.T) {
	step := &model.Step{Type: model.StepRequest, BodyType: "raw", Body: `{"a":""}`}
	a := &App{scenario: &model.Scenario{Name: "s", Steps: []model.Step{*step}}}
	tester := ui.NewTester(func(c *ui.Context) {
		a.requestTabView(c, c.Theme(), step, "Body")
	}, 800, 500)
	tester.Frame()
	if err := tester.Click("函数"); err != nil {
		t.Fatalf("点击函数按钮失败: %v", err)
	}
	if err := tester.ChooseMenuItem(funcSnippets[0].group, funcSnippets[0].label); err != nil {
		t.Fatalf("选择函数失败: %v", err)
	}
	tester.Frame()
	if !strings.Contains(step.Body, funcSnippets[0].snippet) {
		t.Errorf("Body 未写入函数: %q", step.Body)
	}
}

// 在 Headers 标签通过「函数」菜单插入：文本缓冲追加新行并同步回 step.Headers 模型。
func TestHeaderFuncInsertSyncsModel(t *testing.T) {
	step := &model.Step{Type: model.StepRequest}
	a := &App{scenario: &model.Scenario{Name: "s"}}
	*a.reqTextBuf(step, "Headers", "") = "X-A: "
	tester := ui.NewTester(func(c *ui.Context) {
		a.requestTabView(c, c.Theme(), step, "Headers")
	}, 800, 420)
	tester.Frame()
	if err := tester.Click("函数"); err != nil {
		t.Fatalf("点击函数按钮失败: %v", err)
	}
	if err := tester.ChooseMenuItem(funcSnippets[0].group, funcSnippets[0].label); err != nil {
		t.Fatalf("选择函数失败: %v", err)
	}
	tester.Frame()
	want := funcSnippets[0].snippet
	if got := step.Headers["X-A"]; got != want {
		t.Errorf("Headers 模型未同步: X-A=%q, want %q (buffer=%q)", got, want, *a.reqTextBuf(step, "Headers", ""))
	}
	if got := *a.reqTextBuf(step, "Headers", ""); !strings.HasSuffix(got, want) {
		t.Errorf("Headers 缓冲未包含函数: %q", got)
	}
}
