package ui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"requestflow/engine"
)

// 搜索能按函数名、分组、说明与用例命中；空关键字返回全部且保持分组顺序。
func TestFilterFuncDocs(t *testing.T) {
	all := filterFuncDocs("")
	if len(all) != len(engine.FuncDocs()) {
		t.Fatalf("空关键字应返回全部 %d 个函数，got %d", len(engine.FuncDocs()), len(all))
	}
	if got := all[0].Name; got != "time" {
		t.Errorf("默认顺序应保持第一个为 time，got %q", got)
	}
	for _, tc := range []struct{ query, want string }{
		{"签名", "HmacSHA256"},
		{"手机号", "RandomPhone"},
		{"csv", "CSVRead"},
		{"自增", "Counter"},
		{"jwt", "JWT"},
		{"日期", "TimeAdd"},
		{"mock", "MockIDCard"},
		{"身份证", "MockIDCard"},
		{"银行卡", "MockBankCard"},
		{"订单号", "MockOrderNo"},
		{"强密码", "MockPassword"},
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
	if hits := filterFuncDocs("手机号"); len(hits) == 0 || hits[0].Name != "RandomPhone" {
		t.Errorf("搜索「手机号」应命中 RandomPhone: %v", funcNames(hits))
	}
	if got := filterFuncDocs("不存在的函数名xyz"); len(got) != 0 {
		t.Errorf("无关关键字应无匹配: %v", funcNames(got))
	}
}

func funcNames(docs []engine.FuncDoc) []string {
	out := make([]string, 0, len(docs))
	for _, d := range docs {
		out = append(out, d.Name)
	}
	return out
}

// 手册默认可从停止项打开；选中项无效时回退第一条，有效时保留上次选择。
func TestOpenFuncManualSelection(t *testing.T) {
	a := &App{}
	a.openFuncManual()
	if !a.showFuncManual {
		t.Fatal("openFuncManual 应打开手册")
	}
	if a.funcManualFunc != "time" {
		t.Errorf("首次打开应选中第一个函数，got %q", a.funcManualFunc)
	}
	a.funcManualFunc = "RandomPhone"
	a.openFuncManual()
	if a.funcManualFunc != "RandomPhone" {
		t.Errorf("再次打开应保留上次选择，got %q", a.funcManualFunc)
	}
	a.funcManualFunc = "no-such-func"
	a.openFuncManual()
	if a.funcManualFunc != "time" {
		t.Errorf("无效选择应回退到第一个函数，got %q", a.funcManualFunc)
	}
}

// 手册渲染：左侧点击切换函数，右侧展示语法、参数、用例与说明。
func TestFuncManualModalRendersAndSwitches(t *testing.T) {
	a := &App{}
	a.openFuncManual()
	tester := ui.NewTester(func(c *ui.Context) {
		a.funcManualModal(c, c.Theme())
	}, 1020, 760)
	tester.Frame()
	if !tester.HasText("${__time}") {
		t.Errorf("默认详情应展示 __time 标题")
	}
	if !tester.HasText("用例") || !tester.HasText("参数") {
		t.Errorf("详情应展示参数与用例区")
	}
	if err := tester.Click("__RandomDate"); err != nil {
		t.Fatalf("点击函数列表项失败: %v", err)
	}
	tester.Frame()
	if a.funcManualFunc != "RandomDate" {
		t.Errorf("点击后选中应为 RandomDate，got %q", a.funcManualFunc)
	}
	if !tester.HasText("from>to 自动交换") {
		t.Errorf("切换后应展示 RandomDate 的说明")
	}
	if !tester.HasText("${__RandomDate(pattern, from, to)}") {
		t.Errorf("切换后应展示 RandomDate 的语法")
	}
}

// 修改搜索词后结果收窄；选中项不在结果中时自动回退到第一条匹配。
func TestFuncManualSearchNarrowsSelection(t *testing.T) {
	a := &App{}
	a.openFuncManual()
	tester := ui.NewTester(func(c *ui.Context) {
		a.funcManualModal(c, c.Theme())
	}, 1020, 760)
	a.funcManualQuery = "手机号"
	tester.Frame()
	if tester.HasText("__UUID") {
		t.Error("搜索「手机号」后列表应收窄（不应出现 UUID）")
	}
	if a.funcManualFunc != "RandomPhone" {
		t.Errorf("搜索后选中项应回退到 RandomPhone，got %q", a.funcManualFunc)
	}
	if err := tester.Click("__RandomPhone"); err != nil {
		t.Fatalf("点击 RandomPhone 失败: %v", err)
	}
	tester.Frame()
	if !tester.HasText("仅格式合法，不保证号段真实占用") {
		t.Errorf("应展示 RandomPhone 的说明")
	}
	// 换关键词后原选中项不在结果中 → 自动切到第一条匹配
	a.funcManualQuery = "CSV"
	tester.Frame()
	if a.funcManualFunc != "CSVRead" {
		t.Errorf("换关键词后应切到 CSVRead，got %q", a.funcManualFunc)
	}
	if !tester.HasText("${__CSVRead(file, col, noHeader)}") {
		t.Errorf("应展示 CSVRead 的语法")
	}
	// 无匹配时给出提示
	a.funcManualQuery = "绝对不存在的关键字"
	tester.Frame()
	if !tester.HasText("没有匹配的函数") {
		t.Errorf("无匹配时应展示空态提示")
	}
}

// 「函数」插入菜单底部提供「函数手册…」入口，选择后打开手册。
func TestFuncMenuOpensManual(t *testing.T) {
	a := &App{}
	target := ""
	tester := ui.NewTester(func(c *ui.Context) {
		a.funcInsertButton(c, c.Theme(), "test", &target, false, nil)
	}, 720, 400)
	tester.Frame()
	if err := tester.Click("函数"); err != nil {
		t.Fatalf("点击函数按钮失败: %v", err)
	}
	menu := tester.Menu()
	found := false
	for _, it := range menu {
		if strings.Contains(it, "函数手册") {
			found = true
		}
	}
	if !found {
		t.Errorf("函数菜单应包含函数手册入口: %v", menu)
	}
	if err := tester.ChooseMenuItem("函数手册…"); err != nil {
		t.Fatalf("选择函数手册入口失败: %v", err)
	}
	if !a.showFuncManual {
		t.Error("选择「函数手册…」后应打开手册")
	}
}

// 默认窗口尺寸下的手册布局：总宽 900、左栏 250、右栏占据剩余宽度。
func TestFuncManualLayoutDefault(t *testing.T) {
	w, listW, detailW, h := funcManualLayout(nil)
	if w != 900 || listW != 250 || h != 430 || detailW != 589 {
		t.Errorf("默认布局 = (%.0f, %.0f, %.0f, %.0f), want (900, 250, 589, 430)", w, listW, detailW, h)
	}
}
