package engine

import (
	"strconv"
	"strings"
)

// jmeterRandomFloat 生成 [min,max] 内的随机小数；默认 0..100，保留 2 位。
func jmeterRandomFloat(minStr, maxStr, decStr string) string {
	lo, hi, dec := 0.0, 100.0, 2
	if s := strings.TrimSpace(minStr); s != "" {
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return ""
		}
		lo = v
	}
	if s := strings.TrimSpace(maxStr); s != "" {
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return ""
		}
		hi = v
	}
	if s := strings.TrimSpace(decStr); s != "" {
		v, err := strconv.Atoi(s)
		if err != nil || v < 0 {
			return ""
		}
		dec = v
	}
	if dec > 10 {
		dec = 10
	}
	n, ok := randomInt64(0, 1<<53-1)
	if !ok {
		return ""
	}
	if hi < lo {
		lo, hi = hi, lo
	}
	v := lo + float64(n)/float64(uint64(1)<<53)*(hi-lo)
	return strconv.FormatFloat(v, 'f', dec, 64)
}

// jmeterRandomBool 等概率返回 trueVal/falseVal，缺省为 true/false。
func jmeterRandomBool(trueVal, falseVal string) string {
	if strings.TrimSpace(trueVal) == "" {
		trueVal = "true"
	}
	if strings.TrimSpace(falseVal) == "" {
		falseVal = "false"
	}
	n, ok := randomInt64(0, 1)
	if !ok {
		return ""
	}
	if n == 1 {
		return trueVal
	}
	return falseVal
}

// jmeterRandomPhone 生成中国大陆手机号：1 + [3-9] + 9 位数字。
func jmeterRandomPhone() string {
	d, ok := randomInt64(3, 9)
	if !ok {
		return ""
	}
	var b strings.Builder
	b.Grow(11)
	b.WriteByte('1')
	b.WriteByte(byte('0' + d))
	for i := 0; i < 9; i++ {
		n, ok := randomInt64(0, 9)
		if !ok {
			return ""
		}
		b.WriteByte(byte('0' + n))
	}
	return b.String()
}

const lowerAlnum = "abcdefghijklmnopqrstuvwxyz0123456789"

// jmeterRandomEmail 生成 user_xxxxxxxx@domain 形式的随机邮箱；域名默认 example.com。
func jmeterRandomEmail(domain string) string {
	domain = strings.TrimPrefix(strings.TrimSpace(domain), "@")
	if domain == "" {
		domain = "example.com"
	}
	user := jmeterRandomString("8", lowerAlnum)
	if user == "" {
		return ""
	}
	return "user_" + user + "@" + domain
}

var randomSurnames = []string{
	"王", "李", "张", "刘", "陈", "杨", "黄", "赵", "吴", "周",
	"徐", "孙", "马", "朱", "胡", "郭", "何", "高", "林", "罗",
	"郑", "梁", "谢", "宋", "唐", "许", "韩", "冯", "邓", "曹",
}

var randomGivenNames = []string{
	"伟", "芳", "娜", "敏", "静", "丽", "强", "磊", "军", "洋",
	"勇", "艳", "杰", "娟", "涛", "明", "超", "霞", "平", "刚",
	"子涵", "雨桐", "一鸣", "思远", "嘉怡", "梓豪", "宇轩", "欣怡", "文博", "可馨",
}

// jmeterRandomName 随机生成中文姓名（常见姓 + 常见单/双字名）。
func jmeterRandomName() string {
	i, ok := randomInt64(0, int64(len(randomSurnames)-1))
	if !ok {
		return ""
	}
	j, ok := randomInt64(0, int64(len(randomGivenNames)-1))
	if !ok {
		return ""
	}
	return randomSurnames[i] + randomGivenNames[j]
}

// jmeterRandomIP 生成四段均为 1..254 的随机 IPv4 地址。
func jmeterRandomIP() string {
	var b strings.Builder
	for i := 0; i < 4; i++ {
		n, ok := randomInt64(1, 254)
		if !ok {
			return ""
		}
		if i > 0 {
			b.WriteByte('.')
		}
		b.WriteString(strconv.FormatInt(n, 10))
	}
	return b.String()
}
