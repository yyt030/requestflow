package engine

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestParseDateShiftAndTimeAdd(t *testing.T) {
	base := time.Date(2026, 1, 31, 10, 0, 0, 0, time.Local)
	cases := []struct {
		offset string
		want   string
	}{
		{"-1d", "2026-01-30 10:00:00"},
		{"+30m", "2026-01-31 10:30:00"},
		{"+1d12h", "2026-02-01 22:00:00"},
		{"-1M", "2025-12-31 10:00:00"},
		{"+1M", "2026-03-03 10:00:00"}, // 1 月 31 日加一个月会顺延
		{"+1y", "2027-01-31 10:00:00"},
		{"+1w-1h", "2026-02-07 09:00:00"},
	}
	for _, tc := range cases {
		sh, ok := parseDateShift(tc.offset)
		if !ok {
			t.Fatalf("parseDateShift(%q) 失败", tc.offset)
		}
		if got := sh.apply(base).Format("2006-01-02 15:04:05"); got != tc.want {
			t.Errorf("%s = %s, want %s", tc.offset, got, tc.want)
		}
	}
	for _, bad := range []string{"", "abc", "+d", "1", "+1x"} {
		if _, ok := parseDateShift(bad); ok {
			t.Errorf("非法偏移 %q 应解析失败", bad)
		}
	}

	c := NewContext(nil)
	got := c.Render("${__TimeAdd(yyyyMMddHHmmss, +1d)}")
	parsed, err := time.ParseInLocation("20060102150405", got, time.Local)
	if err != nil {
		t.Fatalf("TimeAdd 输出无法解析: %q (%v)", got, err)
	}
	if diff := time.Until(parsed); diff < 23*time.Hour || diff > 25*time.Hour {
		t.Errorf("+1d 结果偏差过大: %v", diff)
	}
	if got := c.Render("${__TimeAdd(yyyyMMdd, bad)}"); got != "" {
		t.Errorf("非法偏移应返回空串: %q", got)
	}
}

func TestRandomDateRange(t *testing.T) {
	c := NewContext(nil)
	for i := 0; i < 100; i++ {
		got := c.Render("${__RandomDate(yyyy-MM-dd,2020-01-01,2024-12-31)}")
		d, err := time.ParseInLocation("2006-01-02", got, time.Local)
		if err != nil {
			t.Fatalf("随机日期格式不符: %q", got)
		}
		if d.Before(time.Date(2020, 1, 1, 0, 0, 0, 0, time.Local)) ||
			d.After(time.Date(2024, 12, 31, 23, 59, 59, 0, time.Local)) {
			t.Fatalf("随机日期越界: %s", got)
		}
	}
	// 只写日期作上界时应包含当天；from>to 自动交换
	for i := 0; i < 50; i++ {
		got := c.Render("${__RandomDate(yyyy-MM-dd,2024-05-05,2024-05-05)}")
		if got != "2024-05-05" {
			t.Fatalf("单日区间应固定为 2024-05-05: %q", got)
		}
		if v := c.Render("${__RandomDate(yyyy-MM-dd,2024-01-10,2024-01-01)}"); v < "2024-01-01" || v > "2024-01-10" {
			t.Fatalf("from>to 应自动交换: %q", v)
		}
	}
	if v := c.Render("${__RandomDate()}"); !regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`).MatchString(v) {
		t.Errorf("默认格式应为 yyyy-MM-dd: %q", v)
	}
	if got := c.Render("${__RandomDate(yyyy-MM-dd, not-a-date, 2024-01-01)}"); got != "" {
		t.Errorf("非法日期应返回空串: %q", got)
	}
}

func TestRandomFloatBoolAndIdentityData(t *testing.T) {
	c := NewContext(nil)
	for i := 0; i < 100; i++ {
		v, err := strconv.ParseFloat(c.Render("${__RandomFloat(9.9,99.9,1)}"), 64)
		if err != nil {
			t.Fatalf("RandomFloat 输出非法: %v", err)
		}
		if v < 9.9 || v > 99.9 || strings.Count(c.Render("${__RandomFloat(9.9,99.9,1)}"), ".") != 1 {
			t.Fatalf("RandomFloat 越界或格式不符: %v", v)
		}
	}
	if got := c.Render("${__RandomFloat(0,10,0)}"); strings.Contains(got, ".") {
		t.Errorf("decimals=0 不应有小数点: %q", got)
	}
	if got := c.Render("${__RandomFloat(1,2,abc)}"); got != "" {
		t.Errorf("非法小数位应返回空串: %q", got)
	}

	for i := 0; i < 30; i++ {
		if v := c.Render("${__RandomBool()}"); v != "true" && v != "false" {
			t.Fatalf("RandomBool 默认值不符: %q", v)
		}
		if v := c.Render("${__RandomBool(是,否)}"); v != "是" && v != "否" {
			t.Fatalf("RandomBool 自定义值不符: %q", v)
		}
	}

	phoneRE := regexp.MustCompile(`^1[3-9]\d{9}$`)
	for i := 0; i < 50; i++ {
		if v := c.Render("${__RandomPhone()}"); !phoneRE.MatchString(v) {
			t.Fatalf("手机号格式不符: %q", v)
		}
	}
	emailRE := regexp.MustCompile(`^user_[a-z0-9]{8}@example\.com$`)
	if v := c.Render("${__RandomEmail()}"); !emailRE.MatchString(v) {
		t.Errorf("默认邮箱不符: %q", v)
	}
	if v := c.Render("${__RandomEmail(@test.com)}"); !strings.HasSuffix(v, "@test.com") {
		t.Errorf("自定义域名未生效: %q", v)
	}
	seen := map[string]bool{}
	for i := 0; i < 50; i++ {
		v := c.Render("${__RandomName()}")
		if len([]rune(v)) < 2 {
			t.Fatalf("姓名过短: %q", v)
		}
		seen[v] = true
	}
	if len(seen) < 5 {
		t.Errorf("姓名多样性不足: %v", seen)
	}
	ipRE := regexp.MustCompile(`^(\d{1,3}\.){3}\d{1,3}$`)
	for i := 0; i < 50; i++ {
		v := c.Render("${__RandomIP()}")
		if !ipRE.MatchString(v) {
			t.Fatalf("IP 格式不符: %q", v)
		}
		for _, p := range strings.Split(v, ".") {
			n, _ := strconv.Atoi(p)
			if n < 1 || n > 254 {
				t.Fatalf("IP 段越界: %q", v)
			}
		}
	}
}

func TestSignAndStringFuncs(t *testing.T) {
	c := NewContext(nil)
	cases := []struct{ expr, want string }{
		{"${__SHA1(abc)}", "a9993e364706816aba3e25717850c26c9cd0d89d"},
		{"${__HmacSHA256(key, The quick brown fox jumps over the lazy dog)}", "f7bc83f430538424b13298e6aa6fb143ef4d59a14946175997479dbc2d1a3cd8"},
		{"${__JWT({\"sub\":\"1001\",\"role\":\"tester\"},secret)}", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMDAxIiwicm9sZSI6InRlc3RlciJ9.I-3RbeNLlE37UNsYROb4bK5XhPVg2Y8GQK81zzreQ9Q"},
		{"${__Substring(hello,1,3)}", "ell"},
		{"${__Substring(abcdef,-2,2)}", "ef"},
		{"${__Substring(hello,2)}", "llo"},
		{"${__Substring(hello,99,2)}", ""},
		{"${__Substring(中文测试,1,2)}", "文测"},
		{"${__Replace(a-b-c,-,_)}", "a_b_c"},
		{"${__Replace(aXbXc,X,-)}", "a-b-c"},
		{"${__Replace(abc,,x)}", "abc"},
		{"${__PadLeft(7,4,0)}", "0007"},
		{"${__PadLeft(42,5)}", "00042"},
		{"${__PadLeft(12345,3,0)}", "12345"},
		{"${__PadRight(7,3,.)}", "7.."},
		{"${__PadRight(1,4)}", "1000"},
	}
	for _, tc := range cases {
		if got := c.Render(tc.expr); got != tc.want {
			t.Errorf("%s = %q, want %q", tc.expr, got, tc.want)
		}
	}
	if got := c.Render("${__JWT(not json,secret)}"); got != "" {
		t.Errorf("非法 payload 应返回空串: %q", got)
	}
}
