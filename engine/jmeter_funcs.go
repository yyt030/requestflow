package engine

import (
	"crypto/rand"
	"math/big"
	"strconv"
	"strings"
	"time"
)

// 支持 JMeter 风格的 ${__函数名(参数)} 动态函数，常用于请求头/请求体的动态值：
//   ${__time(yyyyMMdd)}                 按指定格式生成当前时间
//   ${__RandomString(4,0123456789)}     从字符集随机取 N 个字符
//   ${__CSVRead(filename,0)}            从 CSV 第 0 列逐行读取值
//
// 与 {{变量}} 共用 Context.Render 渲染链路，因此 URL/Params/Headers/Body/认证等
// 所有支持 {{变量}} 的字段都自动支持这些函数；先渲染 {{变量}}，再渲染函数，
// 从而函数参数可引用变量，且函数返回值不会被二次解释。

const maxRenderDepth = 10
const defaultRandomChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const maxRandomLength = 10000

var javaDateTokens = []struct{ java, goFmt string }{
	{"yyyy", "2006"}, {"yy", "06"},
	{"MMMM", "January"}, {"MMM", "Jan"}, {"MM", "01"}, {"M", "1"},
	{"dd", "02"}, {"d", "2"},
	{"HH", "15"}, {"H", "15"}, {"hh", "03"}, {"h", "3"},
	{"mm", "04"}, {"m", "4"}, {"ss", "05"}, {"s", "5"},
	{"SSS", "000"}, {"S", "000"},
	{"EEEE", "Monday"}, {"EEE", "Mon"},
	{"a", "PM"}, {"Z", "Z0700"}, {"X", "Z07"},
}

// renderWithFunctions 渲染 {{变量}} 与 ${__函数(...)}。
func (c *Context) renderWithFunctions(s string, depth int) string {
	if s == "" || depth > maxRenderDepth {
		return s
	}
	s = tokenRE.ReplaceAllStringFunc(s, func(m string) string {
		expr := strings.TrimSpace(m[2 : len(m)-2])
		return toStr(c.Eval(expr))
	})
	return c.renderJmeterFuncs(s, depth)
}

// renderJmeterFuncs 扫描并替换字符串中的 ${__func(args)} 片段。
func (c *Context) renderJmeterFuncs(s string, depth int) string {
	if !strings.Contains(s, "${__") {
		return s
	}
	var out strings.Builder
	rest := s
	for {
		idx := strings.Index(rest, "${__")
		if idx < 0 {
			out.WriteString(rest)
			break
		}
		out.WriteString(rest[:idx])
		tail := rest[idx:]
		name, argStr, consumed, ok := scanJmeterFunc(tail)
		if !ok {
			out.WriteString("${__")
			rest = tail[4:]
			continue
		}
		out.WriteString(c.evalJmeterFunc(name, argStr, depth))
		rest = tail[consumed:]
	}
	return out.String()
}

// scanJmeterFunc 解析以 "${__" 开头的单个函数片段，返回函数名、参数串与消费长度。
func scanJmeterFunc(s string) (name, argStr string, consumed int, ok bool) {
	i := 4 // 跳过 "${__"
	start := i
	for i < len(s) && (s[i] == '_' || isAlnumASCII(s[i])) {
		i++
	}
	name = s[start:i]
	if name == "" || i >= len(s) || s[i] != '(' {
		return "", "", 0, false
	}
	depth := 0
	var quote byte
	argStart := i + 1
	for ; i < len(s); i++ {
		ch := s[i]
		if quote != 0 {
			if ch == '\\' && i+1 < len(s) {
				i++
				continue
			}
			if ch == quote {
				quote = 0
			}
			continue
		}
		switch ch {
		case '\'', '"':
			quote = ch
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				if i+1 >= len(s) || s[i+1] != '}' {
					return "", "", 0, false
				}
				return name, s[argStart:i], i + 2, true
			}
		}
	}
	return "", "", 0, false
}

func isAlnumASCII(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

// evalJmeterFunc 求值单个 JMeter 风格函数；未知函数原样保留，便于排查。
func (c *Context) evalJmeterFunc(name, argStr string, depth int) string {
	args := splitArgs(argStr)
	arg := func(i int) string {
		if i >= len(args) {
			return ""
		}
		v := strings.TrimSpace(args[i])
		if len(v) >= 2 && (v[0] == '\'' && v[len(v)-1] == '\'' || v[0] == '"' && v[len(v)-1] == '"') {
			v = v[1 : len(v)-1]
		}
		return c.renderWithFunctions(v, depth+1)
	}
	switch strings.ToLower(name) {
	case "time":
		return c.jmeterTime(arg(0))
	case "randomstring":
		return jmeterRandomString(arg(0), arg(1))
	case "csvread":
		file := arg(0)
		col := csvColumn(arg(1))
		if file == "" || col < 0 {
			return ""
		}
		return c.csvRead(file, col, csvSkipHeader(arg(2)))
	}
	if out, ok := c.evalMoreFuncs(name, args, arg, depth); ok {
		return out
	}
	return "${__" + name + "(" + argStr + ")}"
}

// jmeterTime 按 Java SimpleDateFormat 风格格式输出时间，缺省为 yyyyMMddHHmmss。
// 一次发送（渲染事务）内固定为事务开始时刻，保证同一次请求的头/体时间一致；
// 每次新的发送都会重新取当前时间。
func (c *Context) jmeterTime(pattern string) string {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		pattern = "yyyyMMddHHmmss"
	}
	return c.funcNow().Format(javaDateToGoLayout(pattern))
}

// funcNow 返回动态函数使用的当前时间：一次发送（渲染事务）内固定为事务开始时刻，
// 保证同一次请求的头/体时间一致；每次新的发送都会重新取当前时间。
func (c *Context) funcNow() time.Time {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.batch > 0 && !c.batchAt.IsZero() {
		return c.batchAt
	}
	return time.Now()
}

// javaDateToGoLayout 把常见 Java 日期格式转换为 Go time layout。
// 若已是 Go layout（含 2006）则直接使用；单引号包裹的内容按字面量输出。
func javaDateToGoLayout(pattern string) string {
	if strings.Contains(pattern, "2006") {
		return pattern
	}
	var b strings.Builder
	runes := []rune(pattern)
	for i := 0; i < len(runes); {
		if runes[i] == '\'' {
			j := i + 1
			for j < len(runes) && runes[j] != '\'' {
				j++
			}
			b.WriteString(string(runes[i+1 : j]))
			if j < len(runes) {
				j++
			}
			i = j
			continue
		}
		matched := false
		for _, tok := range javaDateTokens {
			tr := []rune(tok.java)
			if len(runes)-i >= len(tr) && string(runes[i:i+len(tr)]) == tok.java {
				b.WriteString(tok.goFmt)
				i += len(tr)
				matched = true
				break
			}
		}
		if !matched {
			b.WriteRune(runes[i])
			i++
		}
	}
	return b.String()
}

// jmeterRandomString 从 chars 中均匀随机取 n 个字符；省略字符集时使用字母数字。
func jmeterRandomString(nStr, chars string) string {
	n, err := strconv.Atoi(strings.TrimSpace(nStr))
	if err != nil || n <= 0 || n > maxRandomLength {
		return ""
	}
	if chars == "" {
		chars = defaultRandomChars
	}
	pool := []rune(chars)
	if len(pool) == 0 {
		return ""
	}
	var b strings.Builder
	b.Grow(n)
	for i := 0; i < n; i++ {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(pool))))
		if err != nil {
			return ""
		}
		b.WriteRune(pool[idx.Int64()])
	}
	return b.String()
}
