package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"requestflow/engine"
)

// TestResponseExportText 验证「保存/复制」共用的文本生成逻辑在各标签下都取到正确内容。
func TestResponseExportText(t *testing.T) {
	res := &engine.DebugResult{
		OK:   true,
		Body: `{"name":"rf","n":1}`,
		Headers: []engine.KV{
			{Key: "Content-Type", Value: "application/json"},
			{Key: "X-Test", Value: "yes"},
		},
		Cookies: []engine.KV{
			{Key: "sid", Value: "abc"},
		},
	}

	t.Run("Body-原始", func(t *testing.T) {
		a := &App{debugResult: res, debugView: 0, respBodyMode: 0}
		text, label, errMsg := a.responseExportText()
		if errMsg != "" {
			t.Fatalf("不应报错: %s", errMsg)
		}
		if label != "响应体" {
			t.Fatalf("label=%q", label)
		}
		if text != res.Body {
			t.Fatalf("原始模式应返回原文，got=%q", text)
		}
	})

	t.Run("Body-格式化", func(t *testing.T) {
		a := &App{debugResult: res, debugView: 0, respBodyMode: 1}
		text, _, errMsg := a.responseExportText()
		if errMsg != "" {
			t.Fatalf("不应报错: %s", errMsg)
		}
		if !strings.Contains(text, "\n") || !strings.Contains(text, `"name"`) {
			t.Fatalf("格式化应含换行与字段名，got=%q", text)
		}
	})

	t.Run("Body-Hex", func(t *testing.T) {
		a := &App{debugResult: res, debugView: 0, respBodyMode: 2}
		text, _, errMsg := a.responseExportText()
		if errMsg != "" {
			t.Fatalf("不应报错: %s", errMsg)
		}
		// hex dump 应含 ASCII 区，能看到 "name" 字样。
		if !strings.Contains(text, "name") {
			t.Fatalf("hex dump 应含可读 ASCII，got=%q", text)
		}
	})

	t.Run("Headers", func(t *testing.T) {
		a := &App{debugResult: res, debugView: 1}
		text, label, _ := a.responseExportText()
		if label != "响应头" {
			t.Fatalf("label=%q", label)
		}
		if !strings.Contains(text, "Content-Type: application/json") ||
			!strings.Contains(text, "X-Test: yes") {
			t.Fatalf("Headers 格式不对，got=%q", text)
		}
		if strings.HasSuffix(text, "\n") {
			t.Fatalf("末尾不应有多余换行，got=%q", text)
		}
	})

	t.Run("Cookies", func(t *testing.T) {
		a := &App{debugResult: res, debugView: 2}
		text, label, _ := a.responseExportText()
		if label != "Cookie" {
			t.Fatalf("label=%q", label)
		}
		if !strings.Contains(text, "sid = abc") {
			t.Fatalf("Cookie 格式不对，got=%q", text)
		}
	})

	t.Run("Body-过滤生效", func(t *testing.T) {
		// 格式化后 "rf" 只出现在 name 行；过滤后应仅保留该行，不含 "n": 1。
		a := &App{debugResult: res, debugView: 0, respBodyMode: 1, respFilter: "rf"}
		text, _, _ := a.responseExportText()
		if !strings.Contains(text, "name") || strings.Contains(text, `"n": 1`) {
			t.Fatalf("过滤结果不对，got=%q", text)
		}
	})

	t.Run("无结果返回空", func(t *testing.T) {
		a := &App{}
		text, _, errMsg := a.responseExportText()
		if text != "" || errMsg != "" {
			t.Fatalf("无结果应返回空，got text=%q err=%q", text, errMsg)
		}
	})
}

// TestWriteResponseFile 验证响应内容真正按字节落盘（含中文、二进制样式文本、换行）。
func TestWriteResponseFile(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name    string
		content string
	}{
		{"UTF-8 中文", "{\"msg\":\"你好，世界\"}\n"},
		{"多行文本", "line1\nline2\nline3"},
		{"十六进制转储", "00000000  7b 22 6e 61 6d 65 22 3a  {\"name\":\n"},
		{"空串", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(dir, tc.name+".txt")
			if err := writeResponseFile(path, tc.content); err != nil {
				t.Fatalf("写文件失败: %v", err)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("读回失败: %v", err)
			}
			if string(got) != tc.content {
				t.Fatalf("落盘内容不一致: got=%q want=%q", string(got), tc.content)
			}
		})
	}
}

// TestGuessExtFromBody 验证保存默认扩展名按内容类型猜测。
func TestGuessExtFromBody(t *testing.T) {
	cases := []struct {
		body string
		want string
	}{
		{`{"a":1}`, ".json"},
		{`  [1,2,3]`, ".json"},
		{`<html><body>x</body></html>`, ".html"},
		{`<root><a/></root>`, ".xml"},
		{`plain text`, ""},
		{``, ""},
	}
	for _, tc := range cases {
		if got := guessExtFromBody(tc.body); got != tc.want {
			t.Errorf("guessExtFromBody(%q)=%q want=%q", tc.body, got, tc.want)
		}
	}
}

// TestResponseSaveDefaultName 验证建议文件名随标签变化。
func TestResponseSaveDefaultName(t *testing.T) {
	cases := []struct {
		view int
		want string
	}{
		{0, "response-body.txt"},
		{1, "response-headers.txt"},
		{2, "response-cookies.txt"},
	}
	for _, tc := range cases {
		a := &App{debugView: tc.view}
		if got := a.responseSaveDefaultName(); got != tc.want {
			t.Errorf("view=%d got=%q want=%q", tc.view, got, tc.want)
		}
	}
}
