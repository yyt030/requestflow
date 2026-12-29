package engine

import (
	"strconv"
	"strings"
)

// 业务造数（Mock）函数：生成符合接口格式约束的测试数据，用于注册、下单、实名、风控等场景。
// 与所有 ${__函数(参数)} 共用同一渲染链路，每次发送重新生成：
//
//	身份联系：${__MockIDCard()} / ${__MockBankCard()} / ${__MockUSCC()} / ${__MockAddress()}
//	          ${__MockCity()} / ${__MockCompany()} / ${__MockZipCode()} / ${__MockCarPlate()}
//	账号网络：${__MockUserName()} / ${__MockPassword()} / ${__MockDomain()} / ${__MockURL()}
//	          ${__MockIPv6()} / ${__MockMAC()}
//	业务交易：${__MockOrderNo(prefix)} / ${__MockSKU()} / ${__MockAmount()} / ${__MockColor()}
//	          ${__MockGeo()} / ${__MockParagraph()} / ${__MockWord()}
//
// 实现按类别拆分到 jmeter_funcs_mock_*.go，避免单文件过长。
func (c *Context) evalMockFuncs(low string, arg func(int) string) (string, bool) {
	switch low {
	case "mockidcard":
		return jmeterMockIDCard(), true
	case "mockbankcard":
		return jmeterMockBankCard(arg(0)), true
	case "mockuscc":
		return jmeterMockUSCC(), true
	case "mockaddress":
		return jmeterMockAddress(), true
	case "mockcity":
		return jmeterMockCity(), true
	case "mockcompany":
		return jmeterMockCompany(), true
	case "mockzipcode":
		return jmeterMockZipCode(), true
	case "mockcarplate":
		return jmeterMockCarPlate(), true
	case "mockusername":
		return jmeterMockUserName(arg(0)), true
	case "mockpassword":
		return jmeterMockPassword(arg(0)), true
	case "mockdomain":
		return jmeterMockDomain(), true
	case "mockurl":
		return jmeterMockURL(), true
	case "mockipv6":
		return jmeterMockIPv6(), true
	case "mockmac":
		return jmeterMockMAC(), true
	case "mockorderno":
		return c.jmeterMockOrderNo(arg(0)), true
	case "mocksku":
		return jmeterMockSKU(), true
	case "mockamount":
		return jmeterMockAmount(arg(0), arg(1), arg(2)), true
	case "mockcolor":
		return jmeterMockColor(), true
	case "mockgeo":
		return jmeterMockGeo(), true
	case "mockparagraph":
		return jmeterMockParagraph(arg(0)), true
	case "mockword":
		return jmeterMockWord(), true
	}
	return "", false
}

// mockPickIndex 在 [0,n) 内等概率取一个下标。
func mockPickIndex(n int) (int, bool) {
	if n <= 0 {
		return 0, false
	}
	v, ok := randomInt64(0, int64(n-1))
	return int(v), ok
}

// mockPick 从非空字符串切片中等概率取一项。
func mockPick(list []string) string {
	i, ok := mockPickIndex(len(list))
	if !ok {
		return ""
	}
	return list[i]
}

// mockDigits 生成 n 位随机数字串。
func mockDigits(n int) string {
	if n <= 0 {
		return ""
	}
	var b strings.Builder
	b.Grow(n)
	for i := 0; i < n; i++ {
		v, ok := randomInt64(0, 9)
		if !ok {
			return ""
		}
		b.WriteByte(byte('0' + v))
	}
	return b.String()
}

// mockHex 生成 n 位大写十六进制字符。
func mockHex(n int) string {
	const hexChars = "0123456789ABCDEF"
	var b strings.Builder
	b.Grow(n)
	for i := 0; i < n; i++ {
		v, ok := randomInt64(0, 15)
		if !ok {
			return ""
		}
		b.WriteByte(hexChars[v])
	}
	return b.String()
}

// mockIntArg 解析可选整数参数，缺省或非法时返回默认值并限定在 [lo,hi]。
func mockIntArg(s string, def, lo, hi int) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
