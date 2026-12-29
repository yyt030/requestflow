package engine

import (
	"strconv"
	"strings"
	"time"
)

// 构造请求时常用的补充生成函数（与其它 ${__函数(参数)} 同一套语法）：
//
//	${__TimeAdd(pattern, offset)}          当前时间偏移（如 -1d、+30m，支持复合）
//	${__RandomDate(pattern, from, to)}     区间内随机日期时间
//	${__RandomFloat(min, max, decimals)}   区间内随机小数
//	${__RandomBool(true, false)}           随机布尔值（可自定义输出文本）
//	${__RandomPhone()}                     中国大陆手机号
//	${__RandomEmail(domain)}               随机邮箱
//	${__RandomName()}                      随机中文姓名
//	${__RandomIP()}                        随机 IPv4 地址
//	${__SHA1(text)} / ${__HmacSHA256(key, text)} / ${__JWT(payload, secret)}
//	${__Substring(text, start, len)} / ${__Replace(text, old, new)}
//	${__PadLeft(text, width, pad)} / ${__PadRight(text, width, pad)}
func (c *Context) evalExtFuncs(name string, arg func(int) string) (string, bool) {
	switch strings.ToLower(name) {
	case "timeadd":
		return c.jmeterTimeAdd(arg(0), arg(1)), true
	case "randomdate":
		return c.jmeterRandomDate(arg(0), arg(1), arg(2)), true
	case "randomfloat":
		return jmeterRandomFloat(arg(0), arg(1), arg(2)), true
	case "randombool":
		return jmeterRandomBool(arg(0), arg(1)), true
	case "randomphone":
		return jmeterRandomPhone(), true
	case "randomemail":
		return jmeterRandomEmail(arg(0)), true
	case "randomname":
		return jmeterRandomName(), true
	case "randomip":
		return jmeterRandomIP(), true
	case "sha1":
		return jmeterSHA1(arg(0)), true
	case "hmacsha256":
		return jmeterHmacSHA256(arg(0), arg(1)), true
	case "jwt":
		return jmeterJWT(arg(0), arg(1)), true
	case "substring", "substr":
		return jmeterSubstring(arg(0), arg(1), arg(2)), true
	case "replace":
		return jmeterReplace(arg(0), arg(1), arg(2)), true
	case "padleft":
		return jmeterPad(arg(0), arg(1), arg(2), true), true
	case "padright":
		return jmeterPad(arg(0), arg(1), arg(2), false), true
	}
	return "", false
}

// dateShift 表示时间偏移：年/月用日历加减，其余用固定时长。
type dateShift struct {
	years  int
	months int
	dur    time.Duration
}

func (s dateShift) apply(t time.Time) time.Time {
	return t.AddDate(s.years, s.months, 0).Add(s.dur)
}

// parseDateShift 解析偏移串，如 -1d、+30m、+1d12h、-1M；单位 s/m/h/d/w/M/y。
// 每段可带正负号，空串或非法格式返回 false。
func parseDateShift(s string) (dateShift, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return dateShift{}, false
	}
	var sh dateShift
	i, segs := 0, 0
	for i < len(s) {
		sign := 1
		if s[i] == '+' || s[i] == '-' {
			if s[i] == '-' {
				sign = -1
			}
			i++
		}
		start := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == start || i >= len(s) {
			return dateShift{}, false
		}
		n, err := strconv.Atoi(s[start:i])
		if err != nil {
			return dateShift{}, false
		}
		switch s[i] {
		case 's':
			sh.dur += time.Duration(sign*n) * time.Second
		case 'm':
			sh.dur += time.Duration(sign*n) * time.Minute
		case 'h':
			sh.dur += time.Duration(sign*n) * time.Hour
		case 'd':
			sh.dur += time.Duration(sign*n) * 24 * time.Hour
		case 'w':
			sh.dur += time.Duration(sign*n) * 7 * 24 * time.Hour
		case 'M':
			sh.months += sign * n
		case 'y':
			sh.years += sign * n
		default:
			return dateShift{}, false
		}
		i++
		segs++
	}
	if segs == 0 {
		return dateShift{}, false
	}
	return sh, true
}

// jmeterTimeAdd 输出当前时间加减偏移后的时间；格式规则同 ${__time}。
func (c *Context) jmeterTimeAdd(pattern, offset string) string {
	sh, ok := parseDateShift(offset)
	if !ok {
		return ""
	}
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		pattern = "yyyyMMddHHmmss"
	}
	return sh.apply(c.funcNow()).Format(javaDateToGoLayout(pattern))
}

// parseFlexibleDate 解析常见日期写法：yyyy-MM-dd、yyyy-MM-dd HH:mm:ss、
// yyyyMMdd、yyyyMMddHHmmss 与 RFC3339；按本地时区解释。
func parseFlexibleDate(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{
		"2006-01-02 15:04:05", "2006-01-02", "20060102150405", "20060102", time.RFC3339,
	} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// isDateOnly 判断是否为不带时间的日期（作为区间上界时补到当天 23:59:59）。
func isDateOnly(s string) bool {
	s = strings.TrimSpace(s)
	return len(s) == 8 || (len(s) == 10 && s[4] == '-' && s[7] == '-')
}

// jmeterRandomDate 在 [from, to] 区间内随机取一个时刻并按 pattern 输出。
// from 缺省 2000-01-01，to 缺省当前时间；仅写日期时 to 视为当天结束。
func (c *Context) jmeterRandomDate(pattern, fromStr, toStr string) string {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		pattern = "yyyy-MM-dd"
	}
	from := time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local)
	to := c.funcNow()
	if s := strings.TrimSpace(fromStr); s != "" {
		t, ok := parseFlexibleDate(s)
		if !ok {
			return ""
		}
		from = t
	}
	if s := strings.TrimSpace(toStr); s != "" {
		t, ok := parseFlexibleDate(s)
		if !ok {
			return ""
		}
		if isDateOnly(s) {
			t = t.Add(24*time.Hour - time.Second)
		}
		to = t
	}
	if from.After(to) {
		from, to = to, from
	}
	span := to.Unix() - from.Unix()
	if span <= 0 {
		return from.Format(javaDateToGoLayout(pattern))
	}
	v, ok := randomInt64(0, span)
	if !ok {
		return ""
	}
	return time.Unix(from.Unix()+v, 0).Format(javaDateToGoLayout(pattern))
}
