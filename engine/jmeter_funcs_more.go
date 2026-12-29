package engine

import (
	"bytes"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// 扩展的动态生成函数（与 ${__time}/${__RandomString}/${__CSVRead} 同一套 ${__函数(参数)} 语法）：
//
//	${__timestamp([ms])}                 Unix 时间戳（秒/毫秒）
//	${__RandomInt(min,max)}              区间内随机整数（含端点）
//	${__RandomFromList(a|b|c)}           从选项列表中随机取一个
//	${__UUID([nodash])}                  UUID v4
//	${__Counter(name,start,step)}        自增序号（同一次请求内头/体一致）
//	${__Base64Encode(text)} / __Base64Decode
//	${__URLEncode(text)} / __URLDecode
//	${__MD5(text)} / ${__SHA256(text)}
//	${__JSONEscape(text)} / ${__Upper(text)} / ${__Lower(text)}
//	${__Env(name,default)}               读取操作系统环境变量
//	${__FileToString(path)}              读取文本文件内容（相对路径规则同 CSV）

// evalMoreFuncs 求值扩展函数；未识别返回 ok=false，调用方保留函数原文。
func (c *Context) evalMoreFuncs(name string, args []string, arg func(int) string, _ int) (string, bool) {
	switch strings.ToLower(name) {
	case "timestamp":
		return c.jmeterTimestamp(arg(0)), true
	case "randomint", "random":
		return jmeterRandomInt(arg(0), arg(1)), true
	case "randomfromlist", "randomfrommultiplevars":
		return jmeterRandomFromList(args, arg), true
	case "uuid":
		compact := isCompactFlag(arg(0))
		return jmeterUUID(compact), true
	case "counter", "seq":
		return c.jmeterCounter(arg(0), arg(1), arg(2)), true
	case "base64encode":
		return base64.StdEncoding.EncodeToString([]byte(arg(0))), true
	case "base64decode":
		return jmeterBase64Decode(arg(0)), true
	case "urlencode":
		return url.QueryEscape(arg(0)), true
	case "urldecode":
		return jmeterURLDecode(arg(0)), true
	case "md5":
		sum := md5.Sum([]byte(arg(0)))
		return hex.EncodeToString(sum[:]), true
	case "sha256":
		sum := sha256.Sum256([]byte(arg(0)))
		return hex.EncodeToString(sum[:]), true
	case "jsonescape":
		return jmeterJSONEscape(arg(0)), true
	case "upper":
		return strings.ToUpper(arg(0)), true
	case "lower":
		return strings.ToLower(arg(0)), true
	case "env":
		return jmeterEnv(arg(0), arg(1)), true
	case "filetostring":
		return jmeterFileToString(arg(0), c.baseDirSnapshot()), true
	}
	return "", false
}

// jmeterTimestamp 生成 Unix 时间戳：默认秒，参数 ms 时为毫秒；同一次发送内取值一致。
func (c *Context) jmeterTimestamp(unit string) string {
	now := c.funcNow()
	switch strings.ToLower(strings.TrimSpace(unit)) {
	case "ms", "millis", "millisecond", "milliseconds":
		return strconv.FormatInt(now.UnixMilli(), 10)
	case "", "s", "sec", "second", "seconds":
		return strconv.FormatInt(now.Unix(), 10)
	}
	return ""
}

// jmeterRandomInt 生成 [min,max] 内的随机整数；只给一个参数时表示 0..max，
// 两个都省略时默认 0..9999；min>max 时自动交换。
func jmeterRandomInt(minStr, maxStr string) string {
	minStr, maxStr = strings.TrimSpace(minStr), strings.TrimSpace(maxStr)
	if minStr == "" && maxStr == "" {
		minStr, maxStr = "0", "9999"
	} else if maxStr == "" {
		maxStr, minStr = minStr, "0"
	}
	lo, err1 := strconv.ParseInt(minStr, 10, 64)
	hi, err2 := strconv.ParseInt(maxStr, 10, 64)
	if err1 != nil || err2 != nil {
		return ""
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	v, ok := randomInt64(lo, hi)
	if !ok {
		return ""
	}
	return strconv.FormatInt(v, 10)
}

// randomInt64 用 crypto/rand 均匀取 [lo,hi] 内的整数。
func randomInt64(lo, hi int64) (int64, bool) {
	span := new(big.Int).Sub(big.NewInt(hi), big.NewInt(lo))
	span.Add(span, big.NewInt(1))
	n, err := rand.Int(rand.Reader, span)
	if err != nil {
		return 0, false
	}
	return new(big.Int).Add(n, big.NewInt(lo)).Int64(), true
}

// jmeterRandomFromList 从候选列表随机取一项；支持 | 分隔，也支持多个逗号参数。
func jmeterRandomFromList(args []string, arg func(int) string) string {
	var items []string
	if len(args) <= 1 {
		items = splitList(arg(0))
	} else {
		for i := range args {
			items = append(items, splitList(arg(i))...)
		}
	}
	if len(items) == 0 {
		return ""
	}
	v, ok := randomInt64(0, int64(len(items)-1))
	if !ok {
		return ""
	}
	return items[v]
}

func splitList(s string) []string {
	parts := strings.Split(s, "|")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func isCompactFlag(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "nodash", "no-dash", "compact", "32", "true", "1":
		return true
	}
	return false
}

// jmeterUUID 生成 UUID v4；compact 为 true 时输出 32 位无连字符格式。
func jmeterUUID(compact bool) string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ""
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // RFC 4122 variant
	h := hex.EncodeToString(b[:])
	if compact {
		return h
	}
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

// jmeterCounter 返回自增序号：首次为 start，之后每次请求结束增加 step。
// 支持跨多次调试发送共享进度（与 CSV 游标一起由「重置动态游标」清零）。
func (c *Context) jmeterCounter(name, startStr, stepStr string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "default"
	}
	start, step := int64(1), int64(1)
	if s := strings.TrimSpace(startStr); s != "" {
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return ""
		}
		start = v
	}
	if s := strings.TrimSpace(stepStr); s != "" {
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return ""
		}
		step = v
	}
	return strconv.FormatInt(c.nextCounter(name, start, step), 10)
}

// nextCounter 取计数器当前值并记录推进；同一次渲染事务内同名的多次调用取同一个值。
func (c *Context) nextCounter(name string, start, step int64) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.batch > 0 {
		if c.batchCounters == nil {
			c.batchCounters = make(map[string]counterSnapshot)
		}
		if snap, ok := c.batchCounters[name]; ok {
			return snap.value
		}
		v := start
		if c.progress != nil {
			v = c.progress.counterValue(name, start)
		} else if cur, ok := c.counters[name]; ok {
			v = cur
		}
		c.batchCounters[name] = counterSnapshot{value: v, step: step}
		return v
	}
	if c.progress != nil {
		v := c.progress.counterValue(name, start)
		c.progress.setCounter(name, v+step)
		return v
	}
	v := start
	if cur, ok := c.counters[name]; ok {
		v = cur
	}
	if c.counters == nil {
		c.counters = make(map[string]int64)
	}
	c.counters[name] = v + step
	return v
}

func jmeterBase64Decode(s string) string {
	s = strings.TrimSpace(s)
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		if b, err := enc.DecodeString(s); err == nil {
			return string(b)
		}
	}
	return ""
}

func jmeterURLDecode(s string) string {
	if v, err := url.QueryUnescape(s); err == nil {
		return v
	}
	if v, err := url.PathUnescape(s); err == nil {
		return v
	}
	return ""
}

// jmeterJSONEscape 转义为可嵌入 JSON 字符串的内容（不含两侧引号），保留 < > & 原样。
func jmeterJSONEscape(s string) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return ""
	}
	out := strings.TrimSuffix(buf.String(), "\n")
	if len(out) >= 2 && out[0] == '"' && out[len(out)-1] == '"' {
		out = out[1 : len(out)-1]
	}
	return out
}

func jmeterEnv(name, def string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	if v, ok := os.LookupEnv(name); ok {
		return v
	}
	return def
}

// jmeterFileToString 读取文本文件内容；相对路径按「当前目录 → 场景目录」解析。
func jmeterFileToString(name, baseDir string) string {
	p := resolveCSVPath(name, baseDir)
	if p == "" {
		return ""
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	return string(data)
}
