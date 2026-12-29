package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"requestflow/engine"
)

// 函数手册可按 Mock 关键字与业务造数词检索并查看用例。
func TestFuncManualMockDocs(t *testing.T) {
	all := filterFuncDocs("mock")
	if len(all) < 20 {
		t.Fatalf("搜索 mock 应命中全部 Mock 函数，got %d", len(all))
	}
	for _, name := range []string{"MockIDCard", "MockBankCard", "MockPassword", "MockOrderNo", "MockParagraph"} {
		if _, ok := engine.FuncDocByName(name); !ok {
			t.Errorf("缺少 Mock 函数文档 %s", name)
		}
	}
	a := &App{}
	a.funcManualQuery = "身份证"
	a.openFuncManual()
	tester := ui.NewTester(func(c *ui.Context) {
		a.funcManualModal(c, c.Theme())
	}, 1020, 760)
	tester.Frame()
	if a.funcManualFunc != "MockIDCard" {
		t.Errorf("搜索「身份证」应选中 MockIDCard，got %q", a.funcManualFunc)
	}
	if !tester.HasText("${__MockIDCard()}") {
		t.Error("手册详情应展示 MockIDCard 语法与用例")
	}
}
