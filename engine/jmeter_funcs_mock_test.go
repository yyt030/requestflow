package engine

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// 逐个校验 Mock 函数的格式与校验位规则，确保生成值可直接用于接口造数。
func TestMockFuncsFormats(t *testing.T) {
	c := NewContext(nil)

	// 身份证：18 位，GB 11643 校验码正确
	id := c.Render("${__MockIDCard()}")
	if len(id) != 18 {
		t.Fatalf("MockIDCard = %q, want 18 chars", id)
	}
	weights := []int{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2}
	sum := 0
	for i := 0; i < 17; i++ {
		if id[i] < '0' || id[i] > '9' {
			t.Fatalf("MockIDCard 前 17 位应为数字: %q", id)
		}
		sum += int(id[i]-'0') * weights[i]
	}
	if want := string(idCardCheckChars[sum%11]); id[17:] != want {
		t.Errorf("MockIDCard 校验码 = %q, want %q", id[17:], want)
	}

	// 银行卡：Luhn 校验通过，支持 16/19 位
	for _, tc := range []struct {
		expr string
		n    int
	}{
		{"${__MockBankCard()}", 16},
		{"${__MockBankCard(19)}", 19},
	} {
		card := c.Render(tc.expr)
		if len(card) != tc.n || !luhnValid(card) {
			t.Errorf("%s = %q (len=%d, luhn=%v)", tc.expr, card, len(card), luhnValid(card))
		}
	}

	// 统一社会信用代码：18 位，GB 32100 校验码正确
	uscc := c.Render("${__MockUSCC()}")
	if len([]rune(uscc)) != 18 {
		t.Fatalf("MockUSCC = %q, want 18 runes", uscc)
	}
	usum := 0
	for i, ch := range []rune(uscc)[:17] {
		idx := usccIndex(ch)
		if idx < 0 {
			t.Fatalf("MockUSCC 含非法字符 %q: %q", ch, uscc)
		}
		usum += idx * mockUSCCWeights[i]
	}
	if want := string(mockUSCCChars[(31-usum%31)%31]); string([]rune(uscc)[17]) != want {
		t.Errorf("MockUSCC 校验码 = %q, want %q", string([]rune(uscc)[17]), want)
	}

	// 地址 / 城市 / 公司 / 邮编 / 车牌
	if addr := c.Render("${__MockAddress()}"); !strings.Contains(addr, "号") || len([]rune(addr)) < 8 {
		t.Errorf("MockAddress = %q", addr)
	}
	if city := c.Render("${__MockCity()}"); city == "" || !strings.Contains(city, "市") {
		t.Errorf("MockCity = %q", city)
	}
	if company := c.Render("${__MockCompany()}"); !strings.HasSuffix(company, "有限公司") {
		t.Errorf("MockCompany = %q", company)
	}
	if zip := c.Render("${__MockZipCode()}"); !regexp.MustCompile(`^\d{6}$`).MatchString(zip) {
		t.Errorf("MockZipCode = %q", zip)
	}
	plate := c.Render("${__MockCarPlate()}")
	if len([]rune(plate)) != 7 || !regexp.MustCompile(`^[京沪粤浙苏川鄂鲁豫闽辽陕渝][A-Z][0-9A-Z]{5}$`).MatchString(plate) {
		t.Errorf("MockCarPlate = %q", plate)
	}

	// 用户名 / 密码 / 域名 / URL / IPv6 / MAC
	if u := c.Render("${__MockUserName()}"); !regexp.MustCompile(`^[a-z][a-z0-9_]{7}$`).MatchString(u) {
		t.Errorf("MockUserName = %q", u)
	}
	if u := c.Render("${__MockUserName(12)}"); !regexp.MustCompile(`^[a-z][a-z0-9_]{11}$`).MatchString(u) {
		t.Errorf("MockUserName(12) = %q", u)
	}
	pw := c.Render("${__MockPassword()}")
	if len(pw) != 12 || !hasAllClasses(pw) {
		t.Errorf("MockPassword = %q", pw)
	}
	if p := c.Render("${__MockPassword(16)}"); len(p) != 16 || !hasAllClasses(p) {
		t.Errorf("MockPassword(16) = %q", p)
	}
	if d := c.Render("${__MockDomain()}"); !regexp.MustCompile(`^[a-z][a-z0-9]{6}\.(com|cn|net|org|io|xyz)$`).MatchString(d) {
		t.Errorf("MockDomain = %q", d)
	}
	if u := c.Render("${__MockURL()}"); !strings.HasPrefix(u, "https://") || !strings.Contains(u, "/api/") {
		t.Errorf("MockURL = %q", u)
	}
	if ip := c.Render("${__MockIPv6()}"); !regexp.MustCompile(`^2001:db8(:[0-9A-F]{4}){6}$`).MatchString(ip) {
		t.Errorf("MockIPv6 = %q", ip)
	}
	if mac := c.Render("${__MockMAC()}"); !regexp.MustCompile(`^02(:[0-9A-F]{2}){5}$`).MatchString(mac) {
		t.Errorf("MockMAC = %q", mac)
	}

	// 订单号 / SKU / 金额 / 颜色 / 经纬度 / 段落 / 词
	if no := c.Render("${__MockOrderNo()}"); !regexp.MustCompile(`^ORD\d{21}$`).MatchString(no) {
		t.Errorf("MockOrderNo = %q", no)
	}
	if no := c.Render("${__MockOrderNo(PAY)}"); !regexp.MustCompile(`^PAY\d{21}$`).MatchString(no) {
		t.Errorf("MockOrderNo(PAY) = %q", no)
	}
	if sku := c.Render("${__MockSKU()}"); !regexp.MustCompile(`^SKU-[A-Z]{3}\d{6}-[0-9A-F]{2}$`).MatchString(sku) {
		t.Errorf("MockSKU = %q", sku)
	}
	if amt := c.Render("${__MockAmount(10,20,2)}"); !regexp.MustCompile(`^\d+\.\d{2}$`).MatchString(amt) {
		t.Errorf("MockAmount = %q", amt)
	}
	if amt := c.Render("${__MockAmount(10,20,0)}"); !regexp.MustCompile(`^\d+$`).MatchString(amt) {
		t.Errorf("MockAmount(0 decimals) = %q", amt)
	}
	if color := c.Render("${__MockColor()}"); !regexp.MustCompile(`^#[0-9A-F]{6}$`).MatchString(color) {
		t.Errorf("MockColor = %q", color)
	}
	geo := c.Render("${__MockGeo()}")
	parts := strings.Split(geo, ",")
	if len(parts) != 2 {
		t.Fatalf("MockGeo = %q", geo)
	}
	lat, e1 := strconv.ParseFloat(parts[0], 64)
	lon, e2 := strconv.ParseFloat(parts[1], 64)
	if e1 != nil || e2 != nil || lat < 18 || lat > 54 || lon < 73 || lon > 136 {
		t.Errorf("MockGeo 超出中国范围: %q", geo)
	}
	if p := c.Render("${__MockParagraph()}"); strings.Count(p, "，") != 2 || !strings.HasSuffix(p, "。") {
		t.Errorf("MockParagraph = %q", p)
	}
	if p := c.Render("${__MockParagraph(5)}"); strings.Count(p, "，") != 4 {
		t.Errorf("MockParagraph(5) = %q", p)
	}
	if w := c.Render("${__MockWord()}"); !containsString(mockWords, w) {
		t.Errorf("MockWord = %q", w)
	}
	if unknown := c.Render("${__MockNotExist()}"); unknown != "${__MockNotExist()}" {
		t.Errorf("未知函数应保留原文: %q", unknown)
	}
}

func luhnValid(s string) bool {
	sum, double := 0, false
	for i := len(s) - 1; i >= 0; i-- {
		d := int(s[i] - '0')
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return sum%10 == 0
}

func hasAllClasses(s string) bool {
	var lower, upper, digit, symbol bool
	for _, ch := range s {
		switch {
		case ch >= 'a' && ch <= 'z':
			lower = true
		case ch >= 'A' && ch <= 'Z':
			upper = true
		case ch >= '0' && ch <= '9':
			digit = true
		case strings.ContainsRune(mockPasswordSymbols, ch):
			symbol = true
		}
	}
	return lower && upper && digit && symbol
}

func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// 同一次发送内订单号稳定；连续两次发送重新生成不同值。
func TestMockOrderNoBatchConsistency(t *testing.T) {
	c := NewContext(nil)
	c.BeginRenderBatch()
	first := c.Render(`{"order":"${__MockOrderNo()}","confirm":"${__MockOrderNo()}"}`)
	parts := strings.Split(first, `","confirm":"`)
	if len(parts) != 2 || parts[0][10:] != strings.TrimSuffix(parts[1], `"}`) {
		t.Errorf("同一次请求内订单号应一致: %s", first)
	}
	c.BeginRenderBatch()
	second := c.Render("${__MockOrderNo()}")
	want := strings.Split(strings.Trim(first, `{}"`), `","confirm":"`)[0][10:]
	if second == want {
		t.Errorf("下一次发送应重新生成订单号，仍为 %s", second)
	}
}

// Mock 函数在请求头/体中可混合使用，且支持变量作参数。
func TestMockFuncsInRequestAndWithVars(t *testing.T) {
	c := NewContext(map[string]string{"pwlen": "16", "prefix": "WX"})
	c.BeginRenderBatch()
	got := c.Render(fmt.Sprintf(`{"id":"${__MockIDCard()}","pw":"${__MockPassword({{pwlen}})}","no":"${__MockOrderNo({{prefix}})}"}`))
	for _, frag := range []string{`"id":"`, `"pw":"`, `"no":"WX`} {
		if !strings.Contains(got, frag) {
			t.Errorf("渲染结果缺少 %q: %s", frag, got)
		}
	}
	if strings.Contains(got, "${__") || strings.Contains(got, "{{") {
		t.Errorf("仍有未渲染片段: %s", got)
	}
}
