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

// Mock 造数函数走完整请求链路：请求头/体中的身份、账号、业务数据都被实际渲染并通过校验。
func TestDebugMockFuncsInHeadersAndBody(t *testing.T) {
	var mu sync.Mutex
	var bodies []string
	var hdr http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, string(b))
		hdr = r.Header.Clone()
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{}`)
	}))
	defer srv.Close()

	req := DebugRequest{
		Method: "POST",
		URL:    srv.URL + "/mock",
		Headers: map[string]string{
			"X-Order":    "${__MockOrderNo()}",
			"X-IDCard":   "${__MockIDCard()}",
			"X-BankCard": "${__MockBankCard()}",
		},
		Body: `{"idcard":"${__MockIDCard()}","bank":"${__MockBankCard()}","uscc":"${__MockUSCC()}",` +
			`"addr":"${__MockAddress()}","company":"${__MockCompany()}","plate":"${__MockCarPlate()}",` +
			`"user":"${__MockUserName()}","password":"${__MockPassword()}","url":"${__MockURL()}",` +
			`"ipv6":"${__MockIPv6()}","mac":"${__MockMAC()}","order":"${__MockOrderNo(PAY)}",` +
			`"sku":"${__MockSKU()}","amount":"${__MockAmount(10,100,2)}","color":"${__MockColor()}",` +
			`"geo":"${__MockGeo()}","word":"${__MockWord()}","note":"${__MockParagraph(2)}"}`,
	}
	for i := 0; i < 2; i++ {
		res := Debug(req, nil)
		if !res.OK {
			t.Fatalf("第 %d 次调试请求失败: %s", i+1, res.Err)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if len(bodies) != 2 {
		t.Fatalf("服务端应收到 2 次请求，got %d", len(bodies))
	}
	if len(hdr.Get("X-IDCard")) != 18 || !luhnValid(hdr.Get("X-BankCard")) {
		t.Errorf("请求头 Mock 值格式不符: idcard=%q bank=%q", hdr.Get("X-IDCard"), hdr.Get("X-BankCard"))
	}
	if bodies[0] == bodies[1] {
		t.Error("连续两次发送应重新生成 Mock 报文")
	}
	var parsed map[string]string
	if err := json.Unmarshal([]byte(bodies[0]), &parsed); err != nil {
		t.Fatalf("请求体不是合法 JSON: %v\n%s", err, bodies[0])
	}
	if len(parsed) != 18 {
		t.Errorf("应渲染 18 个字段，got %d", len(parsed))
	}
	for _, frag := range []string{"${__", "{{"} {
		if strings.Contains(bodies[0], frag) {
			t.Errorf("请求体残留未渲染片段 %q: %s", frag, bodies[0])
		}
	}
	if !regexp.MustCompile(`^PAY\d{21}$`).MatchString(parsed["order"]) {
		t.Errorf("order = %q", parsed["order"])
	}
	if !regexp.MustCompile(`^SKU-[A-Z]{3}\d{6}-[0-9A-F]{2}$`).MatchString(parsed["sku"]) {
		t.Errorf("sku = %q", parsed["sku"])
	}
	if !regexp.MustCompile(`^\d+\.\d{2}$`).MatchString(parsed["amount"]) {
		t.Errorf("amount = %q", parsed["amount"])
	}
	if !regexp.MustCompile(`^#[0-9A-F]{6}$`).MatchString(parsed["color"]) {
		t.Errorf("color = %q", parsed["color"])
	}
	if !hasAllClasses(parsed["password"]) {
		t.Errorf("password 复杂度不足: %q", parsed["password"])
	}
	if !luhnValid(parsed["bank"]) {
		t.Errorf("银行卡 Luhn 校验失败: %q", parsed["bank"])
	}
}
