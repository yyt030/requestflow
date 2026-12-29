package ui

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"requestflow/engine"
	"requestflow/model"
)

// 单步调试的 CSV 进度：连续发送依次取下一行；点「重置 CSV 游标」或切换场景后回到首行。
func TestDebugCSVProgressReset(t *testing.T) {
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "u.csv")
	if err := os.WriteFile(csvPath, []byte("n\nalice\nbob\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var users []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		users = append(users, r.Header.Get("X-User"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	p := engine.NewCSVProgress()
	req := engine.DebugRequest{
		Method:      "GET",
		URL:         srv.URL,
		Headers:     map[string]string{"X-User": "${__CSVRead(" + csvPath + ",0)}"},
		CSVProgress: p,
	}
	for i := 0; i < 2; i++ {
		if res := engine.Debug(req, nil); !res.OK {
			t.Fatalf("第 %d 次发送失败: %s", i+1, res.Err)
		}
	}
	if p.Files() != 1 {
		t.Fatalf("进度记录文件数 = %d, want 1", p.Files())
	}
	// 重置后下次发送重新从首行读取。
	a := &App{debugCSV: p}
	a.resetDebugCSV()
	if p.Files() != 0 {
		t.Errorf("重置后进度应清空，got %d", p.Files())
	}
	if res := engine.Debug(req, nil); !res.OK {
		t.Fatalf("重置后发送失败: %s", res.Err)
	}
	// 切换/新建场景后不保留上一次的 CSV 进度。
	a = &App{debugCSV: p}
	a.applyLoadedScenario(&model.Scenario{}, "")
	if a.debugCSV != nil {
		t.Error("切换场景后应丢弃旧 CSV 进度")
	}
	want := []string{"alice", "bob", "alice"}
	for i, w := range want {
		if i >= len(users) {
			t.Fatalf("收到请求数 = %d, want %d", len(users), len(want))
		}
		if users[i] != w {
			t.Errorf("第 %d 次发送 X-User = %q, want %q", i+1, users[i], w)
		}
	}
}

// Ctrl+Enter 等「发送当前步骤」入口先同步步骤最新字段再发送，
// 避免用到旧快照（与点击「发送」一致，每次都用最新配置重新生成报文）。
func TestDebugSendCurrentSyncsStepBeforeSend(t *testing.T) {
	step := model.Step{ID: "s1", Name: "空 URL", Type: model.StepRequest, Enabled: true, Method: "POST"}
	a := &App{
		scenario:     &model.Scenario{Name: "sync", Steps: []model.Step{step}},
		selectedStep: 0,
		debugURL:     "http://stale.invalid/old",
		debugMethod:  "GET",
	}
	a.debugSendCurrent()
	if a.debugURL != "" {
		t.Errorf("应先同步步骤字段（空 URL），仍为旧快照 %q", a.debugURL)
	}
	if a.debugMethod != "POST" {
		t.Errorf("方法未同步: %q", a.debugMethod)
	}
	if a.debugResult == nil || a.debugResult.Err != "URL 不能为空" {
		t.Errorf("同步后应走空 URL 拦截，得到 %+v", a.debugResult)
	}
	if a.debugSending {
		t.Error("被拦截的请求不应进入发送状态")
	}
}
