package engine

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

// 新增生成函数走完整请求链路：请求头/体中的时间偏移、随机数据、签名与字符串处理都生效。
func TestDebugExtFuncsInHeadersAndBody(t *testing.T) {
	var mu sync.Mutex
	var hdr http.Header
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		hdr = r.Header.Clone()
		body = string(b)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{}`)
	}))
	defer srv.Close()

	res := Debug(DebugRequest{
		Method: "POST",
		URL:    srv.URL + "/ext",
		Headers: map[string]string{
			"X-Phone": "${__RandomPhone()}",
			"X-Date":  "${__TimeAdd(yyyy-MM-dd, -1d)}",
			"X-Hmac":  "${__HmacSHA256(key,abc)}",
			"X-Jwt":   `${__JWT({"sub":"u1"},secret)}`,
		},
		Body: `{"phone":"${__RandomPhone()}","email":"${__RandomEmail(test.com)}","user":"${__RandomName()}",` +
			`"ip":"${__RandomIP()}","n":"${__RandomFloat(1,2,2)}","ok":"${__RandomBool(是,否)}",` +
			`"sub":"${__Substring(hello,1,3)}","pad":"${__PadLeft(7,4,0)}","date":"${__RandomDate(yyyy-MM-dd,2024-01-01,2024-12-31)}"}`,
	}, nil)
	if !res.OK {
		t.Fatalf("调试请求失败: %s", res.Err)
	}
	mu.Lock()
	defer mu.Unlock()
	if !regexp.MustCompile(`^1[3-9]\d{9}$`).MatchString(hdr.Get("X-Phone")) {
		t.Errorf("X-Phone 格式不符: %q", hdr.Get("X-Phone"))
	}
	if got := hdr.Get("X-Date"); got == "" || got == time.Now().Format("2006-01-02") {
		t.Errorf("X-Date 应为昨天: %q", got)
	}
	if got := hdr.Get("X-Hmac"); got != "9c196e32dc0175f86f4b1cb89289d6619de6bee699e4c378e68309ed97a1a6ab" {
		t.Errorf("X-Hmac = %q", got)
	}
	if got := hdr.Get("X-Jwt"); got != "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJ1MSJ9.e1nQDHRa3tJWY02MUXI8-wDl0Q6cpqw0JpzJLvJOUZk" {
		t.Errorf("X-Jwt = %q", got)
	}
	for _, want := range []string{`"sub":"ell"`, `"pad":"0007"`} {
		if !strings.Contains(body, want) {
			t.Errorf("请求体缺少 %s: %s", want, body)
		}
	}
	var parsed map[string]string
	if err := json.Unmarshal([]byte(body), &parsed); err != nil {
		t.Fatalf("请求体不是合法 JSON: %v\n%s", err, body)
	}
	if !strings.HasSuffix(parsed["email"], "@test.com") {
		t.Errorf("email 域名不符: %q", parsed["email"])
	}
	if parsed["ok"] != "是" && parsed["ok"] != "否" {
		t.Errorf("RandomBool 自定义值不符: %q", parsed["ok"])
	}
	if parsed["date"] < "2024-01-01" || parsed["date"] > "2024-12-31" {
		t.Errorf("RandomDate 越界: %q", parsed["date"])
	}
}
