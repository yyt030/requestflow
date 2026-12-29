package ui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"requestflow/model"
)

// 回归案例 REG-UI-005（v1.43.4 修复）：主区窄窗口布局错位与提示贴连（D1/D2）。
//
// 现象：窗口 680px 时主区仅约 400px 宽，步骤标签行右侧「已修改 + 支持 {{变量}}…」
// 两段提示没有间距，被压成竖排（高约 198px），把标签行整体下推约 90px 并裁掉
// 右侧「断言/脚本」；宽屏下两段提示连成「已修改支持 {{变量}}」病句。
// 修复：按主区宽度分档（<620 隐藏提示、<480 收紧标签内边距），宽屏下用间距
// 隔开两段提示并把「已修改」改名为语义明确的「调试区已修改」。
func TestEditorMainWidthAndCompact(t *testing.T) {
	if got := editorMainWidth(1440, 280); got != 1160 {
		t.Errorf("editorMainWidth(1440,280)=%d, 期望 1160", got)
	}
	if got := editorMainWidth(1440, 44); got != 1396 {
		t.Errorf("折叠侧栏 editorMainWidth(1440,44)=%d, 期望 1396", got)
	}
	if got := editorMainWidth(680, 280); got != 400 {
		t.Errorf("680px 窗口 editorMainWidth=%d, 期望 400", got)
	}
	cases := []struct {
		mainW       int
		hide, tight bool
	}{
		{1160, false, false},
		{620, false, false},
		{619, true, false},
		{480, true, false},
		{479, true, true},
		{400, true, true},
	}
	for _, tc := range cases {
		hide, tight := editorCompact(tc.mainW)
		if hide != tc.hide || tight != tc.tight {
			t.Errorf("editorCompact(%d)=(%v,%v), 期望 (%v,%v)", tc.mainW, hide, tight, tc.hide, tc.tight)
		}
	}
}

// TestEditorNarrowHidesHintsAndKeepsTabsAligned 窄主区渲染回归：
// 提示不渲染、7 个标签都在同一行且 y 坐标不被撑高。
func TestEditorNarrowHidesHintsAndKeepsTabsAligned(t *testing.T) {
	render := func(splitSide float32) *ui.Tester {
		a := &App{
			splitSide: splitSide,
			tabDirty:  map[string]string{},
			scenario: &model.Scenario{Name: "窄区", Steps: []model.Step{
				{ID: "s1", Name: "登录", Type: model.StepRequest, URL: "/post", Method: "POST"},
			}},
			selectedStep: 0,
			stepTab:      0,
			workTabs:     []workTab{{kind: "step", step: 0}},
			activeWork:   0,
		}
		tester := ui.NewTester(func(c *ui.Context) { a.editor(c, c.Theme()) }, 1440, 720)
		tester.Frame()
		return tester
	}

	// 窄主区：splitSide=1040 → 主区约 400px（对应窗口 680px）。
	narrow := render(1040)
	var firstY float32
	for _, name := range []string{"Params", "Headers", "Body", "Auth", "提取", "断言", "脚本"} {
		e, ok := narrow.Find(name)
		if !ok {
			t.Fatalf("窄主区应完整显示标签 %q", name)
		}
		if firstY == 0 {
			firstY = e.Y
		}
		if d := e.Y - firstY; d > 4 || d < -4 {
			t.Errorf("窄主区标签 %q 的 y=%.0f 与首标签 y=%.0f 不一致（整行被撑高）", name, e.Y, firstY)
		}
	}
	if _, ok := narrow.Find("支持 {{变量}} 与 ${__函数} · 下方为调试响应"); ok {
		t.Error("窄主区应隐藏提示，避免竖排撑高整行")
	}

	// 宽主区：提示正常显示，且与标签同一行。
	wide := render(280)
	hint, ok := wide.Find("支持 {{变量}} 与 ${__函数} · 下方为调试响应")
	if !ok {
		t.Fatal("宽主区应显示提示")
	}
	if p, ok := wide.Find("Params"); ok && p.Y != hint.Y {
		t.Errorf("宽主区提示应与标签同行，提示 y=%.0f 标签 y=%.0f", hint.Y, p.Y)
	}
}

// 回归案例 REG-UI-006（v1.43.4 修复）：相对 URL 无 baseUrl 时发送报错不友好（D3）。
//
// 现象：demo 场景 URL 为 /post，点击发送显示底层错误
// `Post "/post": unsupported protocol scheme ""`，新手不知道要写 {{baseUrl}}/post。
// 修复：发送前检测渲染后的 URL 是否相对路径，给出可操作的提示。
func TestRelativeURLHint(t *testing.T) {
	cases := []struct {
		name     string
		url      string
		vars     map[string]string
		wantSub  string
		wantNone bool
	}{
		{"相对路径且无 baseUrl", "/post", map[string]string{"baseUrl": ""}, "未配置 baseUrl", false},
		{"相对路径且有 baseUrl", "/post", map[string]string{"baseUrl": "https://httpbin.org"}, "当前 baseUrl=https://httpbin.org", false},
		{"变量渲染后仍相对", "{{baseUrl}}/post", map[string]string{"baseUrl": ""}, "未配置 baseUrl", false},
		{"变量渲染后完整", "{{baseUrl}}/post", map[string]string{"baseUrl": "https://httpbin.org"}, "", true},
		{"完整地址", "https://example.com/x", map[string]string{}, "", true},
		{"协议相对地址", "//cdn.example.com/x", map[string]string{}, "", true},
	}
	for _, tc := range cases {
		got := relativeURLHint(tc.url, tc.vars)
		if tc.wantNone {
			if got != "" {
				t.Errorf("%s：不应给出相对路径提示，得到 %q", tc.name, got)
			}
			continue
		}
		if !strings.Contains(got, tc.wantSub) {
			t.Errorf("%s：提示 %q 应包含 %q", tc.name, got, tc.wantSub)
		}
	}
	// 被拦截时不应发起请求（debugSending 保持 false），错误写入 debugResult。
	a := &App{scenario: &model.Scenario{}, debugURL: "/post"}
	a.doDebugSend()
	if a.debugResult == nil || a.debugResult.OK {
		t.Fatal("相对路径应直接给出失败结果")
	}
	if a.debugSending {
		t.Error("被拦截的请求不应进入发送状态")
	}
	if !strings.Contains(a.debugResult.Err, "baseUrl") {
		t.Errorf("错误提示应引导配置 baseUrl，得到 %q", a.debugResult.Err)
	}
}
