package engine

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"os"
	"strings"
)

// evalTextFuncs 求值编码/哈希/转义/环境变量/文件读取类函数；
// 未识别返回 ok=false，调用方继续尝试其它函数组。
func (c *Context) evalTextFuncs(low string, arg func(int) string) (string, bool) {
	switch low {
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
