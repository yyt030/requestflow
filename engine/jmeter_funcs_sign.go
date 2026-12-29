package engine

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"
)

// jmeterSHA1 返回 SHA-1 的 40 位小写十六进制结果。
func jmeterSHA1(text string) string {
	sum := sha1.Sum([]byte(text))
	return hex.EncodeToString(sum[:])
}

// jmeterHmacSHA256 返回 HMAC-SHA256 的小写十六进制结果。
func jmeterHmacSHA256(key, text string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(text))
	return hex.EncodeToString(mac.Sum(nil))
}

// jmeterJWT 用 HS256 生成 JWT：header.payload.signature（base64url 无填充）。
// payload 需为合法 JSON；签名为 HMAC-SHA256(secret, header.payload)。
func jmeterJWT(payload, secret string) string {
	payload = strings.TrimSpace(payload)
	if payload == "" || !json.Valid([]byte(payload)) {
		return ""
	}
	enc := base64.RawURLEncoding
	header := enc.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	body := enc.EncodeToString([]byte(payload))
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(header + "." + body))
	return header + "." + body + "." + enc.EncodeToString(mac.Sum(nil))
}

// jmeterSubstring 按 rune 截取：start 从 0 开始，负值表示从末尾倒数；
// length 省略表示截到末尾，越界自动裁剪。
func jmeterSubstring(s, startStr, lenStr string) string {
	runes := []rune(s)
	n := len(runes)
	start, length := 0, n
	if v := strings.TrimSpace(startStr); v != "" {
		i, err := strconv.Atoi(v)
		if err != nil {
			return ""
		}
		if i < 0 {
			i = n + i
		}
		start = clampIndex(i, 0, n)
	}
	if v := strings.TrimSpace(lenStr); v != "" {
		i, err := strconv.Atoi(v)
		if err != nil || i < 0 {
			return ""
		}
		length = i
	}
	end := start + length
	if end > n {
		end = n
	}
	if end < start {
		end = start
	}
	return string(runes[start:end])
}

// clampIndex 把 v 限制在 [lo,hi]。
func clampIndex(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// jmeterReplace 把 text 中的 old 全部替换为 new；old 为空时原样返回。
func jmeterReplace(text, old, repl string) string {
	if old == "" {
		return text
	}
	return strings.ReplaceAll(text, old, repl)
}

// jmeterPad 在一侧用 pad 字符把 text 补到 width 个字符；已够长则原样返回。
// pad 省略时用 '0'。按 rune 计算长度。
func jmeterPad(s, widthStr, padStr string, left bool) string {
	width, err := strconv.Atoi(strings.TrimSpace(widthStr))
	if err != nil || width < 0 {
		return s
	}
	pad := '0'
	if r := []rune(padStr); len(r) > 0 {
		pad = r[0]
	}
	cur := len([]rune(s))
	if cur >= width {
		return s
	}
	fill := strings.Repeat(string(pad), width-cur)
	if left {
		return fill + s
	}
	return s + fill
}
