package engine

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestJmeterTimestampAndRandomInt(t *testing.T) {
	c := NewContext(nil)
	sec := c.Render("${__timestamp()}")
	ms := c.Render("${__timestamp(ms)}")
	s, err := strconv.ParseInt(sec, 10, 64)
	if err != nil || s < 1_600_000_000 || s > 4_000_000_000 {
		t.Errorf("秒级时间戳不合理: %q", sec)
	}
	m, err := strconv.ParseInt(ms, 10, 64)
	if err != nil || m/1000 < s || m/1000 > s+2 {
		t.Errorf("毫秒时间戳应与秒级一致: %q vs %q", ms, sec)
	}
	if got := c.Render("${__timestamp(foo)}"); got != "" {
		t.Errorf("非法单位应返回空串: %q", got)
	}
	// 区间端点与单参数写法
	for i := 0; i < 50; i++ {
		v, err := strconv.Atoi(c.Render("${__RandomInt(3,7)}"))
		if err != nil || v < 3 || v > 7 {
			t.Fatalf("RandomInt(3,7) 越界: %v", v)
		}
		if v, _ := strconv.Atoi(c.Render("${__RandomInt(5)}")); v < 0 || v > 5 {
			t.Fatalf("RandomInt(5) 应按 0..5: %v", v)
		}
		if v, _ := strconv.Atoi(c.Render("${__RandomInt(9,2)}")); v < 2 || v > 9 {
			t.Fatalf("min>max 应自动交换: %v", v)
		}
	}
	if got := c.Render("${__RandomInt(x,2)}"); got != "" {
		t.Errorf("非法参数应返回空串: %q", got)
	}
	if got := c.Render("${__RandomInt()}"); got == "" {
		t.Error("缺省应返回 0..9999 的整数")
	}
}

func TestJmeterRandomFromListAndUUID(t *testing.T) {
	c := NewContext(nil)
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		v := c.Render("${__RandomFromList(甲|乙|丙)}")
		if v != "甲" && v != "乙" && v != "丙" {
			t.Fatalf("不在候选列表内: %q", v)
		}
		seen[v] = true
	}
	if len(seen) < 2 {
		t.Errorf("随机选择未体现多样性: %v", seen)
	}
	demo := NewContext(map[string]string{"opts": "x,y,z"})
	if got := demo.Render(`${__RandomFromList({{opts}})}`); got != "x" && got != "y" && got != "z" {
		t.Errorf("逗号分隔列表失败: %q", got)
	}
	if got := c.Render("${__RandomFromList()}"); got != "" {
		t.Errorf("空列表应返回空串: %q", got)
	}

	uuidRE := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	first := c.Render("${__UUID()}")
	if !uuidRE.MatchString(first) {
		t.Errorf("UUID v4 格式不符: %q", first)
	}
	if second := c.Render("${__UUID()}"); second == first {
		t.Errorf("两次 UUID 不应相同: %q", first)
	}
	if compact := c.Render("${__UUID(nodash)}"); !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(compact) {
		t.Errorf("紧凑 UUID 应为 32 位 hex: %q", compact)
	}
}

func TestJmeterCounter(t *testing.T) {
	c := NewContext(nil)
	send := func(ctx *Context) string {
		end := ctx.BeginRenderBatch()
		defer end()
		// 同一次请求内头/体取同一个值
		a := ctx.Render("${__Counter(id,1,1)}")
		b := ctx.Render("${__Counter(id,1,1)}")
		if a != b {
			t.Fatalf("同一次请求内计数器应一致: %q != %q", a, b)
		}
		return a
	}
	var got []string
	for i := 0; i < 3; i++ {
		got = append(got, send(c))
	}
	if strings.Join(got, ",") != "1,2,3" {
		t.Errorf("连续请求计数 = %v, want 1,2,3", got)
	}
	// 非事务内连续调用也应递增；不同名字、不同起始/步长独立
	if a, b := c.Render("${__Counter(other,10,5)}"), c.Render("${__Counter(other,10,5)}"); a != "10" || b != "15" {
		t.Errorf("独立计数器/步长 = %q,%q, want 10,15", a, b)
	}
	// 共享进度跨多次“发送”推进，Reset 后回到起始值
	p := NewCSVProgress()
	c2 := NewContext(nil)
	c2.SetCSVProgress(p)
	if send(c2) != "1" || send(c2) != "2" {
		t.Fatalf("共享进度推进异常")
	}
	if !p.Used() || p.Counters() != 1 {
		t.Errorf("进度应记录计数器: used=%v counters=%d", p.Used(), p.Counters())
	}
	p.Reset()
	if send(c2) != "1" {
		t.Errorf("Reset 后应回到起始值")
	}
}

func TestJmeterEncodeHashAndEscape(t *testing.T) {
	c := NewContext(nil)
	if got := c.Render("${__Base64Encode(hello 世界)}"); got != "aGVsbG8g5LiW55WM" {
		t.Errorf("Base64Encode = %q", got)
	}
	if got := c.Render("${__Base64Decode(aGVsbG8g5LiW55WM)}"); got != "hello 世界" {
		t.Errorf("Base64Decode = %q", got)
	}
	if got := c.Render("${__Base64Decode(!@#)}"); got != "" {
		t.Errorf("非法 Base64 应返回空串: %q", got)
	}
	if got := c.Render("${__URLEncode(a b+c/d)}"); got != "a+b%2Bc%2Fd" {
		t.Errorf("URLEncode = %q", got)
	}
	if got := c.Render("${__URLDecode(a+b%2Bc%2Fd)}"); got != "a b+c/d" {
		t.Errorf("URLDecode = %q", got)
	}
	m := md5.Sum([]byte("abc"))
	if got := c.Render("${__MD5(abc)}"); got != hex.EncodeToString(m[:]) {
		t.Errorf("MD5 = %q", got)
	}
	s := sha256.Sum256([]byte("abc"))
	if got := c.Render("${__SHA256(abc)}"); got != hex.EncodeToString(s[:]) {
		t.Errorf("SHA256 = %q", got)
	}
	if got := c.Render(`${__JSONEscape(he said "hi" & <ok>)}`); got != `he said \"hi\" & <ok>` {
		t.Errorf("JSONEscape = %q", got)
	}
	if got := c.Render("${__Upper(abC)}"); got != "ABC" {
		t.Errorf("Upper = %q", got)
	}
	if got := c.Render("${__Lower(AbC)}"); got != "abc" {
		t.Errorf("Lower = %q", got)
	}
	// 嵌套：函数参数可再套函数与变量
	day := time.Now().Format("20060102")
	if got, want := c.Render("${__MD5(${__time(yyyyMMdd)})}"), fmt.Sprintf("%x", md5.Sum([]byte(day))); got != want {
		t.Errorf("嵌套 MD5(time) = %q, want %q", got, want)
	}
	if got := c.Render("${__nope(1)}"); got != "${__nope(1)}" {
		t.Errorf("未知函数应保留原文: %q", got)
	}
}

func TestJmeterEnvAndFileFunctions(t *testing.T) {
	c := NewContext(nil)
	t.Setenv("RF_FUNC_TEST", "值-1")
	if got := c.Render("${__Env(RF_FUNC_TEST,def)}"); got != "值-1" {
		t.Errorf("Env 已设置 = %q", got)
	}
	if got := c.Render("${__Env(RF_FUNC_NOT_SET_XYZ,def)}"); got != "def" {
		t.Errorf("Env 缺省值 = %q", got)
	}
	dir := t.TempDir()
	p := writeCSV(t, dir, "body.txt", "\ufeffhello\nworld")
	c.SetBaseDir(dir)
	if got := c.Render("${__FileToString(body.txt)}"); got != "hello\nworld" {
		t.Errorf("FileToString 相对路径 = %q", got)
	}
	if got := c.Render("${__FileToString(" + p + ")}"); got != "hello\nworld" {
		t.Errorf("FileToString 绝对路径 = %q", got)
	}
	if got := c.Render("${__FileToString(not-exist.txt)}"); got != "" {
		t.Errorf("文件不存在应返回空串: %q", got)
	}
}
