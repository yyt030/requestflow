package engine

// Fuzz 目标：把任意字节喂给核心纯函数，验证任何输入都不 panic。
// 这些 fuzz 测试也可作为回归语料——go test 默认会跑种子语料。

import (
	"net/http"
	"testing"

	"requestflow/model"
)

// FuzzFormatContent 不在本包（属 ui），这里覆盖 engine 侧的关键解析器。

func FuzzParseCurl(f *testing.F) {
	seeds := []string{
		"curl http://x", "curl -X POST -d 'a=1' http://x", "curl '", "curl \\",
		"curl -H 'X: y' --url http://x", "curl.cmd ^\r\n http://x", "",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		req, err := ParseCurl(s)
		if err == nil && req != nil {
			_ = req.ToStep("", "")
			_ = req.ToStep("n", "http://base")
		}
	})
}

func FuzzEvalExpr(f *testing.F) {
	seeds := []string{
		"", "len(rows)", "1==1", "{{rows}}", "a&&b", "default(x,y)", "json({})", "..",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		ctx := NewContext(map[string]string{"rows": `[1,2,3]`, "x": "v", "y": "z"})
		_ = ctx.Eval(s)
		_ = ctx.Render(s)
	})
}

func FuzzExtractOne(f *testing.F) {
	seeds := []string{"", "{}", `{"a":1}`, "[1,2]", "<div>x</div>", "(", "not json"}
	for _, s := range seeds {
		f.Add(s, "jsonpath", "a")
		f.Add(s, "regex", "(")
		f.Add(s, "css", "div")
	}
	f.Fuzz(func(t *testing.T, body, kind, path string) {
		ctx := NewContext(nil)
		resp := &model.Response{Text: body, Body: []byte(body), StatusCode: 200}
		ex := model.Extract{Name: "v", Source: "body", Kind: kind, Path: path}
		_, _ = extractOne(ctx, resp, ex)
	})
}

func FuzzDecodeResponse(f *testing.F) {
	seeds := []struct {
		b   []byte
		enc string
	}{
		{nil, ""}, {[]byte("x"), "gzip"}, {[]byte{0x1f, 0x8b}, "gzip"},
		{[]byte{0x78, 0x9c}, "deflate"}, {[]byte("x"), "br"},
	}
	for _, s := range seeds {
		f.Add(s.b, s.enc)
	}
	f.Fuzz(func(t *testing.T, b []byte, enc string) {
		_ = decodeContentEncoding(b, enc)
		_ = decodeCharset(b, enc)
		_ = charsetFromHTMLMeta(b)
		_ = decodeResponseBody(b, http.Header{})
	})
}

func FuzzParseJSONDataset(f *testing.F) {
	seeds := []string{"", "[]", "{}", `[{"a":1}]`, `{"data":[{"a":1}]}`, "not json"}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		_, _ = parseJSONDataset([]byte(s))
	})
}

func FuzzBuildTCPPayload(f *testing.F) {
	seeds := []struct {
		text, mode string
		digits     int
	}{
		{"", "hex", 8}, {"abc", "frame", 8}, {"\\x41", "raw", 8},
		{"01", "frame", -1}, {"zz", "hex", 0},
	}
	for _, s := range seeds {
		f.Add(s.text, s.mode, s.digits)
	}
	f.Fuzz(func(t *testing.T, text, mode string, digits int) {
		fs := frameSpec{kind: "ascii", digits: digits}
		_, _ = buildTCPPayload(text, mode, fs)
		_ = frameLengthHead(len(text), digits)
	})
}
