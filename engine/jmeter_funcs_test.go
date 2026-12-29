package engine

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

func writeCSV(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("写 CSV 失败: %v", err)
	}
	return p
}

func TestJmeterTimeFunction(t *testing.T) {
	c := NewContext(nil)
	day := time.Now().Format("20060102")
	if got := c.Render("${__time(yyyyMMdd)}"); got != day {
		t.Errorf("yyyyMMdd = %q, want %q", got, day)
	}
	got := c.Render("${__time(yyyy-MM-dd HH:mm:ss)}")
	if !regexp.MustCompile(`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}$`).MatchString(got) {
		t.Errorf("yyyy-MM-dd HH:mm:ss = %q", got)
	}
	if got := c.Render("${__time()}"); !regexp.MustCompile(`^\d{14}$`).MatchString(got) {
		t.Errorf("默认格式应为 14 位 yyyyMMddHHmmss，got %q", got)
	}
	// Go layout 直接透传
	if got := c.Render("${__time(20060102)}"); got != day {
		t.Errorf("Go layout = %q, want %q", got, day)
	}
	// 单引号字面量
	if got := c.Render("${__time(yyyy'T'MM)}"); !strings.Contains(got, "T") {
		t.Errorf("单引号字面量丢失: %q", got)
	}
}

func TestJmeterRandomStringFunction(t *testing.T) {
	c := NewContext(nil)
	for i := 0; i < 20; i++ {
		got := c.Render("${__RandomString(4,0123456789)}")
		if len(got) != 4 {
			t.Fatalf("长度 = %d, want 4 (%q)", len(got), got)
		}
		for _, r := range got {
			if r < '0' || r > '9' {
				t.Fatalf("出现非数字字符 %q", got)
			}
		}
	}
	if got := c.Render("${__RandomString(8)}"); len(got) != 8 {
		t.Errorf("缺省字符集长度 = %d, want 8", len(got))
	}
	for _, bad := range []string{"${__RandomString(0,abc)}", "${__RandomString(-1,abc)}", "${__RandomString(x,abc)}"} {
		if got := c.Render(bad); got != "" {
			t.Errorf("%s = %q, want 空串", bad, got)
		}
	}
	// 带引号的字符集（含逗号）与参数中的变量
	vars := map[string]string{"n": "3", "pool": "a,b"}
	c2 := NewContext(vars)
	got := c2.Render(`${__RandomString({{n}},"{{pool}}")}`)
	if len(got) != 3 {
		t.Errorf("变量参数结果 = %q, want 长度 3", got)
	}
	for _, r := range got {
		if r != 'a' && r != 'b' && r != ',' {
			t.Errorf("字符集外字符 %q", string(r))
		}
	}
}

func TestJmeterCSVReadSequentialAndLoop(t *testing.T) {
	dir := t.TempDir()
	p := writeCSV(t, dir, "users.csv", "name,age\nalice,18\nbob,20\ncarol,22\n")
	c := NewContext(nil)
	expr := "${__CSVRead(" + p + ",0)}"
	want := []string{"alice", "bob", "carol", "alice"}
	for i, w := range want {
		if got := c.Render(expr); got != w {
			t.Fatalf("第 %d 次 = %q, want %q", i+1, got, w)
		}
	}
	// 不同列共用行游标（上一步读完 alice 后游标停在 bob）
	if got := c.Render("${__CSVRead(" + p + ",1)}"); got != "20" {
		t.Errorf("第 2 列 = %q, want 20", got)
	}
	// 越界列与不存在文件
	if got := c.Render("${__CSVRead(" + p + ",9)}"); got != "" {
		t.Errorf("越界列 = %q, want 空串", got)
	}
	if got := c.Render("${__CSVRead(" + filepath.Join(dir, "nope.csv") + ",0)}"); got != "" {
		t.Errorf("不存在文件 = %q, want 空串", got)
	}
	// 第三参数关闭表头跳过：首行 name 也是数据
	c2 := NewContext(nil)
	if got := c2.Render("${__CSVRead(" + p + ",0,noHeader)}"); got != "name" {
		t.Errorf("noHeader 首行 = %q, want name", got)
	}
	if got := c2.Render("${__CSVRead(" + p + ",0,noHeader)}"); got != "alice" {
		t.Errorf("noHeader 次行 = %q, want alice", got)
	}
}

func TestJmeterCSVReadBatchSharesRow(t *testing.T) {
	dir := t.TempDir()
	p := writeCSV(t, dir, "users.csv", "name,age\nalice,18\nbob,20\n")
	c := NewContext(nil)
	fn := func() string {
		end := c.BeginRenderBatch()
		defer end()
		// 同一请求内 Header 与 Body 各自 Render，读同一行
		head := c.Render("${__CSVRead(" + p + ",0)}")
		body := c.Render("${__CSVRead(" + p + ",1)}")
		return head + ":" + body
	}
	if got := fn(); got != "alice:18" {
		t.Errorf("首行 = %q, want alice:18", got)
	}
	if got := fn(); got != "bob:20" {
		t.Errorf("次行 = %q, want bob:20", got)
	}
	if got := fn(); got != "alice:18" {
		t.Errorf("循环回首行 = %q, want alice:18", got)
	}
}

func TestJmeterCSVReadRelativeBaseDirQuotedAndVar(t *testing.T) {
	dir := t.TempDir()
	writeCSV(t, dir, "data.csv", "\xEF\xBB\xBFname,note\nalice,\"a,b\"\n")
	c := NewContext(map[string]string{"f": "data.csv"})
	c.SetBaseDir(dir)
	// 相对路径按 baseDir 解析；文件名可来自变量；引号内逗号不切参数
	got := c.Render(`${__CSVRead("{{f}}",1)}`)
	if got != "a,b" {
		t.Errorf("带 BOM/引号 CSV 第 1 列 = %q, want a,b", got)
	}
	// 引号包裹的带逗号文件名
	comma := writeCSV(t, dir, "a,b.csv", "k\nv1\nv2\n")
	if got := c.Render(`${__CSVRead("` + comma + `",0)}`); got != "v1" {
		t.Errorf("带逗号文件名 = %q, want v1", got)
	}
}

func TestJmeterFuncWithVarsAndLiteralResult(t *testing.T) {
	dir := t.TempDir()
	p := writeCSV(t, dir, "tpl.csv", "v\n{{notvar}}\n")
	c := NewContext(map[string]string{
		"notvar": "SHOULD_NOT_APPEAR",
		"dyn":    "T${__time(yyyy)}",
	})
	// 变量值中的函数会被展开（变量先渲染，函数后渲染）
	if got := c.Render("{{dyn}}"); !strings.HasPrefix(got, "T") || len(got) != 5 {
		t.Errorf("变量内函数未展开: %q", got)
	}
	// CSV 单元格里的 {{...}} 不应被二次渲染
	if got := c.Render("${__CSVRead(" + p + ",0)}"); got != "{{notvar}}" {
		t.Errorf("CSV 值被二次渲染: %q", got)
	}
	// 未知函数原样保留
	if got := c.Render("${__UnknownFunc(1)}"); got != "${__UnknownFunc(1)}" {
		t.Errorf("未知函数应原样保留: %q", got)
	}
}

func TestJmeterFuncConcurrentRender(t *testing.T) {
	dir := t.TempDir()
	p := writeCSV(t, dir, "c.csv", "a,b\n1,2\n3,4\n")
	c := NewContext(nil)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				_ = c.Render("${__CSVRead(" + p + ",0)}|${__RandomString(4,0123456789)}|${__time(yyyyMMdd)}")
			}
		}()
	}
	wg.Wait()
}

// 同一次发送（渲染事务）内时间固定，跨发送重新取当前时间。
func TestJmeterTimeFrozenWithinBatch(t *testing.T) {
	c := NewContext(nil)
	end := c.BeginRenderBatch()
	t1 := c.Render("${__time(HH:mm:ss.SSS)}")
	time.Sleep(30 * time.Millisecond)
	t2 := c.Render("${__time(HH:mm:ss.SSS)}")
	end()
	if t1 != t2 {
		t.Errorf("同一次发送内时间应一致：%q != %q", t1, t2)
	}
	end2 := c.BeginRenderBatch()
	t3 := c.Render("${__time(HH:mm:ss.SSS)}")
	end2()
	if t3 == t2 {
		t.Errorf("新的发送应重新取时间，仍为 %q", t3)
	}
}

// 共享 CSVProgress 时，事务内多次读取同一行，事务结束后推进；读完循环。
func TestJmeterCSVProgressSharedWithinBatch(t *testing.T) {
	dir := t.TempDir()
	p := writeCSV(t, dir, "u.csv", "n\na\nb\n")
	c := NewContext(nil)
	c.SetCSVProgress(NewCSVProgress())
	expr := "${__CSVRead(" + p + ",0)}"
	send := func() string {
		end := c.BeginRenderBatch()
		defer end()
		return c.Render(expr) + "|" + c.Render(expr)
	}
	for i, want := range []string{"a|a", "b|b", "a|a"} {
		if got := send(); got != want {
			t.Fatalf("第 %d 次发送 = %q, want %q", i+1, got, want)
		}
	}
}
