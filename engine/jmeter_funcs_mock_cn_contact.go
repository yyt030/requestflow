package engine

import (
	"strings"
)

// 中文习惯·联系方式与行政区划：号段手机号、固定电话、QQ、微信、省份、区县。

var mockPhonePrefixes = []string{
	"130", "131", "132", "133", "134", "135", "136", "137", "138", "139",
	"145", "147", "150", "151", "152", "153", "155", "156", "157", "158", "159",
	"166", "167", "175", "176", "177", "178", "180", "181", "182", "183", "184",
	"185", "186", "187", "188", "189", "196", "198", "199",
}

var mockAreaCodes = []string{
	"010", "020", "021", "022", "023", "024", "025", "027", "028", "029",
	"0512", "0571", "0592", "0755", "0756",
}

func allASCIIDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// jmeterMockPhone 生成中国大陆手机号，支持指定号段/前缀与 +86 国际区号。
// 例：${__MockPhone()}、${__MockPhone(138)}、${__MockPhone(+86 199)}。
func jmeterMockPhone(prefix string) string {
	prefix = strings.TrimSpace(prefix)
	plus86 := false
	if strings.HasPrefix(prefix, "+86") {
		plus86 = true
		prefix = strings.TrimSpace(strings.TrimPrefix(prefix, "+86"))
		prefix = strings.TrimPrefix(prefix, "-")
	}
	head := ""
	if allASCIIDigits(prefix) && len(prefix) >= 2 && len(prefix) <= 11 {
		head = prefix
		if len(head) == 2 && head[0] == '1' && head[1] >= '3' && head[1] <= '9' {
			head += mockDigits(1)
		}
	} else {
		head = mockPick(mockPhonePrefixes)
	}
	if len(head) >= 11 {
		head = head[:11]
	} else {
		head += mockDigits(11 - len(head))
	}
	if plus86 {
		return "+86" + head
	}
	return head
}

// jmeterMockLandline 生成「区号-号码」形式的中国固定电话，如 010-82635190。
func jmeterMockLandline() string {
	area := mockPick(mockAreaCodes)
	n := 8
	if len(area) == 4 {
		n = 7
	}
	first, ok := randomInt64(2, 9)
	if !ok {
		return ""
	}
	tail := mockDigits(n - 1)
	if tail == "" {
		return ""
	}
	return area + "-" + string(byte('0'+first)) + tail
}

// jmeterMockQQ 生成 5..11 位 QQ 号（首位非 0）。
func jmeterMockQQ() string {
	length, ok := randomInt64(5, 11)
	if !ok {
		return ""
	}
	first, ok := randomInt64(1, 9)
	if !ok {
		return ""
	}
	tail := mockDigits(int(length) - 1)
	if tail == "" {
		return ""
	}
	return string(byte('0'+first)) + tail
}

// jmeterMockWeChat 生成 wxid_ 开头的随机微信号。
func jmeterMockWeChat() string {
	return "wxid_" + jmeterRandomString("8", mockLowerLetters+"0123456789")
}

// mockUniqueRegions 从行政区划样例中提取去重后的字段。
func mockUniqueRegions(pick func(mockRegion) string) []string {
	seen := make(map[string]bool, len(mockRegions))
	var out []string
	for _, r := range mockRegions {
		v := pick(r)
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// jmeterMockProvince 随机返回一个省级行政区名称。
func jmeterMockProvince() string {
	return mockPick(mockUniqueRegions(func(r mockRegion) string { return r.province }))
}

// jmeterMockDistrict 随机返回一个区县名称。
func jmeterMockDistrict() string {
	return mockPick(mockUniqueRegions(func(r mockRegion) string { return r.district }))
}
