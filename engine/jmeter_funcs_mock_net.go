package engine

import (
	"strconv"
	"strings"
)

// 账号与网络类 Mock 数据：用户名、密码、域名、URL、IPv6、MAC。

const mockLowerLetters = "abcdefghijklmnopqrstuvwxyz"
const mockUpperLetters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
const mockPasswordSymbols = "!@#$%^&*_-+="

var mockDomainTLDs = []string{"com", "cn", "net", "org", "io", "xyz"}

// jmeterMockUserName 生成以小写字母开头、由小写字母/数字/下划线组成的用户名，默认 8 位。
func jmeterMockUserName(lenStr string) string {
	n := mockIntArg(lenStr, 8, 4, 32)
	first, ok := randomInt64(0, 25)
	if !ok {
		return ""
	}
	tail := jmeterRandomString(strconv.Itoa(n-1), mockLowerLetters+"0123456789_")
	if tail == "" {
		return ""
	}
	return string(mockLowerLetters[first]) + tail
}

// jmeterMockPassword 生成至少含小写/大写/数字/特殊符号各一个的密码，默认 12 位。
func jmeterMockPassword(lenStr string) string {
	n := mockIntArg(lenStr, 12, 8, 64)
	all := mockLowerLetters + mockUpperLetters + "0123456789" + mockPasswordSymbols
	var out []byte
	for _, pool := range []string{mockLowerLetters, mockUpperLetters, "0123456789", mockPasswordSymbols} {
		ch := jmeterRandomString("1", pool)
		if ch == "" {
			return ""
		}
		out = append(out, ch[0])
	}
	rest := jmeterRandomString(strconv.Itoa(n-len(out)), all)
	if rest == "" {
		return ""
	}
	out = append(out, rest...)
	// Fisher-Yates 打乱，避免前四位固定为四类字符。
	for i := len(out) - 1; i > 0; i-- {
		j, ok := randomInt64(0, int64(i))
		if !ok {
			return ""
		}
		out[i], out[j] = out[j], out[i]
	}
	return string(out)
}

// jmeterMockDomain 生成随机域名（如 x7k9abc.com），标签仅含小写字母与数字。
func jmeterMockDomain() string {
	first, ok := randomInt64(0, 25)
	if !ok {
		return ""
	}
	tail := jmeterRandomString("6", mockLowerLetters+"0123456789")
	if tail == "" {
		return ""
	}
	return string(mockLowerLetters[first]) + tail + "." + mockPick(mockDomainTLDs)
}

// jmeterMockURL 生成随机 HTTPS 接口地址，便于占位请求或回调地址测试。
func jmeterMockURL() string {
	domain := jmeterMockDomain()
	path := jmeterMockUserName("6")
	id := mockDigits(4)
	if domain == "" || path == "" || id == "" {
		return ""
	}
	return "https://" + domain + "/api/" + path + "/" + id
}

// jmeterMockIPv6 生成 2001:db8::/32 文档保留段内的随机 IPv6 地址。
func jmeterMockIPv6() string {
	groups := []string{"2001", "db8"}
	for i := 0; i < 6; i++ {
		groups = append(groups, mockHex(4))
	}
	return strings.Join(groups, ":")
}

// jmeterMockMAC 生成本地管理单播 MAC 地址（首字节固定 02，避免与真实网卡冲突）。
func jmeterMockMAC() string {
	groups := []string{"02", mockHex(2), mockHex(2), mockHex(2), mockHex(2), mockHex(2)}
	return strings.Join(groups, ":")
}
