package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"requestflow/model"
)

// TestRequestHeadersTextInputPersists 回归：Headers/Params 文本框曾每帧从
// step.Headers map 重建字符串，未含冒号的半成品行被 stringToMap 丢弃，
// 导致用户无法逐字输入新请求头。缓冲改为 App 级持久后应可连续输入。
func TestRequestHeadersTextInputPersists(t *testing.T) {
	step := &model.Step{Type: model.StepRequest}
	a := &App{}
	tester := ui.NewTester(func(c *ui.Context) {
		a.requestTabView(c, c.Theme(), step, "Headers")
	}, 800, 400)
	tester.Frame()

	title, ok := tester.Find("请求头 Headers")
	if !ok {
		t.Fatal("未找到请求头标题")
	}
	// 标题下方依次是提示行与多行文本框，点在文本框内容区。
	tester.ClickAt(title.X+30, title.Y+80)
	tester.Type("ab")
	tester.Frame()
	tester.Type("c")
	tester.Frame()
	if got := *a.reqTextBuf(step, "Headers", ""); got != "abc" {
		t.Fatalf("逐字输入应保留在持久缓冲中，得到 %q", got)
	}
	if len(step.Headers) != 0 {
		t.Fatalf("未含分隔符的草稿不应写入 Headers，得到 %v", step.Headers)
	}

	tester.Type("\nX-Test: 1")
	tester.Frame()
	want := "abc\nX-Test: 1"
	if got := *a.reqTextBuf(step, "Headers", ""); got != want {
		t.Fatalf("换行后草稿应完整保留，want %q got %q", want, got)
	}
	if step.Headers["X-Test"] != "1" {
		t.Fatalf("合法行应写回 step.Headers，得到 %v", step.Headers)
	}
}

// TestReqTextBufIsolatedByStepAndTab 不同步骤与标签的草稿互不串扰。
func TestReqTextBufIsolatedByStepAndTab(t *testing.T) {
	a := &App{}
	s1 := &model.Step{ID: "s1", Type: model.StepRequest, Headers: map[string]string{"A": "1"}}
	s2 := &model.Step{ID: "s2", Type: model.StepRequest, Headers: map[string]string{"B": "2"}}

	h1 := a.reqTextBuf(s1, "Headers", mapToColonString(s1.Headers))
	*h1 = "草稿1"
	q1 := a.reqTextBuf(s1, "Params", "page: 1")
	*q1 = "草稿2"
	h2 := a.reqTextBuf(s2, "Headers", mapToColonString(s2.Headers))

	if *h1 != "草稿1" || *q1 != "草稿2" || *h2 != "B: 2" {
		t.Fatalf("草稿隔离失败: h1=%q q1=%q h2=%q", *h1, *q1, *h2)
	}
}
