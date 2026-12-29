package engine

import (
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"requestflow/model"
)

func TestDebugJmeterFuncsInHeadersAndBody(t *testing.T) {
	var mu sync.Mutex
	var gotBody, gotUser, gotDay, gotRand string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		gotBody = string(b)
		gotUser = r.Header.Get("X-User")
		gotDay = r.Header.Get("X-Day")
		gotRand = r.Header.Get("X-Rand")
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"ok":true}`)
	}))
	defer srv.Close()

	dir := t.TempDir()
	writeCSV(t, dir, "users.csv", "name,age\nalice,18\nbob,20\n")
	res := Debug(DebugRequest{
		Method: "POST",
		URL:    srv.URL + "/submit",
		Headers: map[string]string{
			"Content-Type": "application/json",
			"X-Day":        "${__time(yyyyMMdd)}",
			"X-Rand":       "${__RandomString(4,0123456789)}",
			"X-User":       "${__CSVRead(users.csv,0)}",
		},
		Body:    `{"user":"${__CSVRead(users.csv,0)}","age":"${__CSVRead(users.csv,1)}","code":"${__RandomString(3,abc)}"}`,
		BaseDir: dir,
	}, nil)
	if !res.OK {
		t.Fatalf("调试请求失败: %s", res.Err)
	}
	mu.Lock()
	defer mu.Unlock()
	if gotDay != time.Now().Format("20060102") {
		t.Errorf("X-Day = %q", gotDay)
	}
	if !regexp.MustCompile(`^\d{4}$`).MatchString(gotRand) {
		t.Errorf("X-Rand 应为 4 位数字，got %q", gotRand)
	}
	if gotUser != "alice" {
		t.Errorf("X-User = %q, want alice", gotUser)
	}
	if !strings.Contains(gotBody, `"user":"alice"`) {
		t.Errorf("Body 与 Header 应读同一行 alice: %s", gotBody)
	}
	if !strings.Contains(gotBody, `"age":"18"`) {
		t.Errorf("Body 应读同一行第 1 列 18: %s", gotBody)
	}
	if !regexp.MustCompile(`"code":"[abc]{3}"`).MatchString(gotBody) {
		t.Errorf("Body 随机串异常: %s", gotBody)
	}
}

func TestRunJmeterCSVAdvancesPerStep(t *testing.T) {
	var mu sync.Mutex
	var users []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		users = append(users, r.Header.Get("X-User"))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{}`)
	}))
	defer srv.Close()

	dir := t.TempDir()
	writeCSV(t, dir, "users.csv", "name,age\nalice,18\nbob,20\ncarol,22\n")

	mk := func(id, name string) model.Step {
		s := enabledStep(id, name, model.StepRequest)
		s.Method = "GET"
		s.URL = srv.URL + "/u"
		s.Headers = map[string]string{"X-User": "${__CSVRead(users.csv,0)}"}
		return s
	}
	sc := &model.Scenario{Name: "csv-per-step", Steps: []model.Step{mk("1", "一"), mk("2", "二"), mk("3", "三")}}
	eng := NewEngine(sc, nil)
	eng.SetBaseDir(dir)
	if res := eng.Run(); !res.OK {
		t.Fatalf("场景运行失败: %v", res.Err)
	}
	mu.Lock()
	defer mu.Unlock()
	want := []string{"alice", "bob", "carol"}
	if strings.Join(users, ",") != strings.Join(want, ",") {
		t.Errorf("逐步骤读取 = %v, want %v", users, want)
	}
}

func TestRunJmeterTimeAndRandomInBody(t *testing.T) {
	var mu sync.Mutex
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, string(b))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{}`)
	}))
	defer srv.Close()

	step := enabledStep("1", "发送", model.StepRequest)
	step.Method = "POST"
	step.URL = srv.URL + "/t"
	step.BodyType = "raw"
	step.Body = `{"day":"${__time(yyyyMMdd)}","nonce":"${__RandomString(6,0123456789)}"}`
	sc := &model.Scenario{Name: "func-body", Steps: []model.Step{step}}
	if res := NewEngine(sc, nil).Run(); !res.OK {
		t.Fatalf("场景运行失败: %v", res.Err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(bodies) != 1 {
		t.Fatalf("收到请求数 = %d, want 1", len(bodies))
	}
	day := time.Now().Format("20060102")
	if !strings.Contains(bodies[0], `"day":"`+day+`"`) {
		t.Errorf("Body 日期未渲染: %s", bodies[0])
	}
	if !regexp.MustCompile(`"nonce":"\d{6}"`).MatchString(bodies[0]) {
		t.Errorf("Body 随机数异常: %s", bodies[0])
	}
}

// 单步调试连续点击发送：每次重新生成报文，CSV 依次取下一行；重置后回到首行。
// 场景运行不传进度，始终从首行开始。
func TestDebugJmeterCSVProgressAcrossSends(t *testing.T) {
	var mu sync.Mutex
	var users, bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		users = append(users, r.Header.Get("X-User"))
		bodies = append(bodies, string(b))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{}`)
	}))
	defer srv.Close()

	dir := t.TempDir()
	writeCSV(t, dir, "users.csv", "name,age\nalice,18\nbob,20\n")
	progress := NewCSVProgress()
	mkReq := func(p *CSVProgress) DebugRequest {
		return DebugRequest{
			Method:      "POST",
			URL:         srv.URL + "/u",
			Headers:     map[string]string{"X-User": "${__CSVRead(users.csv,0)}"},
			Body:        `{"user":"${__CSVRead(users.csv,0)}","age":"${__CSVRead(users.csv,1)}"}`,
			BaseDir:     dir,
			CSVProgress: p,
		}
	}
	send := func(p *CSVProgress) {
		t.Helper()
		if res := Debug(mkReq(p), nil); !res.OK {
			t.Fatalf("发送失败: %s", res.Err)
		}
	}
	send(progress) // alice
	if progress.Files() != 1 {
		t.Errorf("用过 1 个 CSV 文件，进度记录数 = %d", progress.Files())
	}
	progress.Reset()
	send(progress) // 重置后重新从首行：alice
	send(progress) // 下一次：bob
	send(nil)      // 不带进度（场景运行）：从首行开始：alice

	mu.Lock()
	defer mu.Unlock()
	wantUsers := []string{"alice", "alice", "bob", "alice"}
	if strings.Join(users, ",") != strings.Join(wantUsers, ",") {
		t.Errorf("连续发送读取 = %v, want %v", users, wantUsers)
	}
	// 同一次发送内请求头与请求体取同一行
	if !strings.Contains(bodies[2], `"user":"bob"`) || !strings.Contains(bodies[2], `"age":"20"`) {
		t.Errorf("第 3 次发送请求体应与第 2 行一致: %s", bodies[2])
	}
	if !strings.Contains(bodies[0], `"user":"alice"`) || !strings.Contains(bodies[0], `"age":"18"`) {
		t.Errorf("第 1 次发送请求体应与第 1 行一致: %s", bodies[0])
	}
}

// 自增序号：同一请求内头/体一致，跨请求递增；单步调试共享进度跨发送推进，重置后回起始值；
// 场景运行每次新建 Context，从起始值开始。
func TestCounterAcrossSendsAndReset(t *testing.T) {
	var mu sync.Mutex
	var pairs []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		pairs = append(pairs, r.Header.Get("X-Seq")+"|"+string(b))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{}`)
	}))
	defer srv.Close()

	progress := NewCSVProgress()
	req := func(p *CSVProgress) DebugRequest {
		return DebugRequest{
			Method:      "POST",
			URL:         srv.URL + "/seq",
			Headers:     map[string]string{"X-Seq": "${__Counter(seq,100,10)}"},
			Body:        `{"seq":"${__Counter(seq,100,10)}"}`,
			CSVProgress: p,
		}
	}
	send := func(p *CSVProgress) {
		t.Helper()
		if res := Debug(req(p), nil); !res.OK {
			t.Fatalf("发送失败: %s", res.Err)
		}
	}
	send(progress)
	send(progress)
	progress.Reset()
	send(progress)
	send(nil) // 无共享进度：从 100 开始

	mu.Lock()
	defer mu.Unlock()
	want := []string{`100|{"seq":"100"}`, `110|{"seq":"110"}`, `100|{"seq":"100"}`, `100|{"seq":"100"}`}
	if strings.Join(pairs, ";") != strings.Join(want, ";") {
		t.Errorf("计数器结果 = %v, want %v", pairs, want)
	}
}

// 场景运行两步请求共享同一 Context：计数器按请求递增（第一步 1，第二步 2）。
func TestRunCounterAdvancesPerStep(t *testing.T) {
	var mu sync.Mutex
	var seqs []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seqs = append(seqs, r.Header.Get("X-Seq"))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{}`)
	}))
	defer srv.Close()

	mk := func(id, name string) model.Step {
		s := enabledStep(id, name, model.StepRequest)
		s.Method = "GET"
		s.URL = srv.URL + "/seq"
		s.Headers = map[string]string{"X-Seq": "${__Counter(run,1,1)}"}
		return s
	}
	sc := &model.Scenario{Name: "counter-per-step", Steps: []model.Step{mk("1", "一"), mk("2", "二")}}
	if res := NewEngine(sc, nil).Run(); !res.OK {
		t.Fatalf("场景运行失败: %v", res.Err)
	}
	mu.Lock()
	defer mu.Unlock()
	if strings.Join(seqs, ",") != "1,2" {
		t.Errorf("场景运行计数器 = %v, want 1,2", seqs)
	}
}
