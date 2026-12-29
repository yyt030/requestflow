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
)

// 中文习惯 Mock 函数走完整请求链路：请求头/体中的中文姓名、号段手机号、金额大写等均实际渲染。
func TestDebugMockCNFuncsInHeadersAndBody(t *testing.T) {
	var mu sync.Mutex
	var bodies []string
	var phoneHdr string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, string(b))
		phoneHdr = r.Header.Get("X-Phone")
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{}`)
	}))
	defer srv.Close()

	req := DebugRequest{
		Method: "POST",
		URL:    srv.URL + "/cn",
		Headers: map[string]string{
			"X-Phone": "${__MockPhone(138)}",
			"X-Date":  "${__MockChineseDate()}",
		},
		Body: `{"gender":"${__MockGender()}","ethnicity":"${__MockEthnicity()}","birthday":"${__MockBirthday()}",` +
			`"education":"${__MockEducation()}","marital":"${__MockMaritalStatus()}","occupation":"${__MockOccupation()}",` +
			`"department":"${__MockDepartment()}","zodiac":"${__MockZodiac()}","constellation":"${__MockConstellation()}",` +
			`"pinyin":"${__MockPinyinName()}","phone":"${__MockPhone(+86 199)}","landline":"${__MockLandline()}",` +
			`"qq":"${__MockQQ()}","wechat":"${__MockWeChat()}","bank":"${__MockBankName()}",` +
			`"amount":"${__MockChineseAmount(10,100)}","status":"${__MockOrderStatus()}",` +
			`"province":"${__MockProvince()}","district":"${__MockDistrict()}"}`,
	}
	for i := 0; i < 2; i++ {
		res := Debug(req, nil)
		if !res.OK {
			t.Fatalf("第 %d 次调试请求失败: %s", i+1, res.Err)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if !regexp.MustCompile(`^138\d{8}$`).MatchString(phoneHdr) {
		t.Errorf("X-Phone 号段不符: %q", phoneHdr)
	}
	if bodies[0] == bodies[1] {
		t.Error("连续两次发送应重新生成中文 Mock 报文")
	}
	if strings.Contains(bodies[0], "${__") || strings.Contains(bodies[0], "{{") {
		t.Errorf("请求体残留未渲染片段: %s", bodies[0])
	}
	var parsed map[string]string
	if err := json.Unmarshal([]byte(bodies[0]), &parsed); err != nil {
		t.Fatalf("请求体不是合法 JSON: %v\n%s", err, bodies[0])
	}
	if len(parsed) != 19 {
		t.Errorf("应渲染 19 个字段，got %d", len(parsed))
	}
	if !regexp.MustCompile(`^\+86199\d{8}$`).MatchString(parsed["phone"]) {
		t.Errorf("phone = %q", parsed["phone"])
	}
	if !regexp.MustCompile(`^wxid_[a-z0-9]{8}$`).MatchString(parsed["wechat"]) {
		t.Errorf("wechat = %q", parsed["wechat"])
	}
	if !strings.Contains(parsed["amount"], "元") {
		t.Errorf("amount = %q", parsed["amount"])
	}
}
