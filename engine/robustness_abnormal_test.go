package engine

// 本文件是「异常/健壮性冲击测试」：用畸形、极端、恶意输入轰炸核心纯函数，
// 验证它们不 panic、不越界、不产生无法控制的行为。与功能测试互补，
// 功能测试验证「正确输入 → 正确结果」，这里验证「异常输入 → 可控结果」。

import (
	"math"
	"strings"
	"testing"

	"requestflow/model"
)

// noPanic 在子测试里执行 fn，任何 panic 都视为失败。
func noPanic(t *testing.T, name string, fn func()) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("panic: %v", r)
			}
		}()
		fn()
	})
}

// ---------- 表达式求值：畸形/超长/特殊字符/极端数值 ----------

func TestAbnormalEval(t *testing.T) {
	ctx := NewContext(map[string]string{
		"rows": `[{"x":1},{"x":2}]`,
		"n":    "5",
	})
	exprs := []string{
		"", "   ", "{{", "}}", "{{}}", "{{ }}", "{{{{", "}}}}",
		"{{rows}}", "{{rows.x}}", "len(rows)", "len(", "len()", "len((",
		"default()", "default(,)", "contains()", "add(,)", "toint(ab)",
		"1/0", "1e999", "NaN", "Inf", "-Inf", "0xZZ", "999999999999999999999999",
		"a.b.c.d.e.f", "..", ".", "a..b", "[]", "[", "]", "{}", "{", "}",
		"'unclosed", "\"unclosed", "'a' > 'b'", "1==1==1", "&&", "||", "a&&", "||b",
		strings.Repeat("(", 200) + "1" + strings.Repeat(")", 200),
		strings.Repeat("a.", 500) + "x",
		"json(garbage)", "json(", "json('{bad}')",
		"len({{rows}})", "{{len(rows)}}", "{{ len(rows) }}",
		"含中文路径", "emoji😀", "\x00\x01\x02",
	}
	for i, e := range exprs {
		noPanic(t, "expr-"+strconvItoa(i)+"-"+shortLabel(e), func() {
			_ = ctx.Eval(e)
			_ = ctx.Render("前缀{{" + e + "}}后缀")
		})
	}
}

// ---------- 数据处理：nil / 缺字段 / 极端索引 / 非法数值 ----------

func TestAbnormalProcess(t *testing.T) {
	steps := []model.Step{
		{Op: "set", Args: nil},
		{Op: "set", Args: map[string]string{"name": "", "value": ""}},
		{Op: "json_to_table", Args: map[string]string{"from": "missing", "to": ""}},
		{Op: "filter", Args: map[string]string{"from": "n", "op": "gt", "value": "NaN"}},
		{Op: "sort", Args: map[string]string{"from": "n", "field": ""}},
		{Op: "pick", Args: map[string]string{"from": "rows", "fields": ""}},
		{Op: "append", Args: map[string]string{"to": "", "from": ""}},
		{Op: "flatten", Args: map[string]string{"from": ", ,,"}},
		{Op: "format_time", Args: map[string]string{"from": "n", "in": "unixms", "layout": "{{"}},
		{Op: "dedup", Args: map[string]string{"from": "n", "field": "x"}},
		{Op: "zip", Args: map[string]string{"from": "", "fields": ""}},
		{Op: "row", Args: map[string]string{}},
		{Op: "limit", Args: map[string]string{"from": "rows", "start": "999999999999", "count": "-5"}},
		{Op: "limit", Args: map[string]string{"from": "rows", "start": "-3", "end": "999999"}},
		{Op: "resolve_url", Args: map[string]string{"from": "n", "base": "://bad"}},
		{Op: "base64encode", Args: map[string]string{"from": "rows"}},
		{Op: "base64decode", Args: map[string]string{"from": "n"}},
		{Op: "urlencode", Args: map[string]string{"from": "%"}},
		{Op: "urldecode", Args: map[string]string{"from": "%ZZ"}},
		{Op: "join", Args: map[string]string{"values": "", "sep": ""}},
		{Op: "unknown_op_!@#", Args: map[string]string{}},
		{Op: "", Args: nil},
	}
	for i, st := range steps {
		noPanic(t, "process-"+strconvItoa(i)+"-"+st.Op, func() {
			ctx := NewContext(map[string]string{"rows": `[{"x":1},{"x":2}]`, "n": "5"})
			_ = runProcess(ctx, st)
		})
	}

	// 预览路径：畸形 step 不应 panic
	for i, st := range steps {
		noPanic(t, "preview-"+strconvItoa(i), func() {
			_ = PreviewProcess(st, nil)
			_ = PreviewProcess(st, map[string]string{"rows": "not json"})
		})
	}
}

// ---------- 提取：畸形 JSON / 非法正则 / 恶意 CSS 选择器 / 空响应 ----------

func TestAbnormalExtract(t *testing.T) {
	bodies := []string{
		"", " ", "{", "[", "{{", "null", "undefined", "NaN",
		strings.Repeat("[", 500), strings.Repeat("{\"a\":", 200) + "1" + strings.Repeat("}", 200),
		"\x00\xff\xfe", "<div>", "<a href='x'",
	}
	extracts := []model.Extract{
		{Name: "v", Source: "body", Kind: "jsonpath", Path: ""},
		{Name: "v", Source: "body", Kind: "jsonpath", Path: "@#$.[[["},
		{Name: "v", Source: "body", Kind: "jsonpath", Path: ".."},
		{Name: "v", Source: "body", Kind: "regex", Path: "(", Group: 999},
		{Name: "v", Source: "body", Kind: "regex", Path: "[", Group: -5},
		{Name: "v", Source: "body", Kind: "regex", Path: "(a)(b)", Group: 3},
		{Name: "v", Source: "body", Kind: "css", Path: ":::invalid", CssField: "attr", CssAttr: ""},
		{Name: "v", Source: "body", Kind: "css", Path: "div", CssField: "html"},
		{Name: "v", Source: "body", Kind: "cssrows", Path: "div", CssFields: nil},
		{Name: "v", Source: "header", Path: ""},
		{Name: "v", Source: "cookie", Path: "none"},
		{Name: "v", Source: "status", Path: "ignored"},
		{Name: "", Source: "body", Kind: "whole"},
	}
	for bi, body := range bodies {
		for ei, ex := range extracts {
			ctx := NewContext(nil)
			resp := &model.Response{
				Text:       body,
				Body:       []byte(body),
				Headers:    map[string][]string{"X-Test": {}, "Empty": nil},
				Cookies:    []*model.HTTPCookie{nil, {Name: "c", Value: "v"}},
				StatusCode: 200,
			}
			noPanic(t, "extract-b"+strconvItoa(bi)+"-e"+strconvItoa(ei), func() {
				_, _ = extractOne(ctx, resp, ex)
				_ = applyExtracts(ctx, resp, []model.Extract{ex})
			})
		}
	}

	// nil 响应：PreviewExtracts 应安全降级（生产路径已判空）
	noPanic(t, "preview-extract-nil-resp", func() {
		_ = PreviewExtracts([]model.Extract{{Name: "v"}}, nil, nil)
	})
}

// ---------- 解码：畸形压缩数据 / 非法 charset ----------

func TestAbnormalDecode(t *testing.T) {
	samples := [][]byte{
		nil, {}, {0x1f}, {0x1f, 0x8b}, {0x78, 0x9c}, {0x78, 0x9c, 0xff, 0xff},
		[]byte("not compressed at all"), {0xff, 0xfe, 0x00, 0x01},
	}
	encdings := []string{"", "gzip", "deflate", "br", "gzip, br", "GZIP", "unknown", "gzip, gzip"}
	ctypes := []string{"", "text/html; charset=garbage-xyz", "text/plain; charset=gbk", ";;;", "text/html"}
	for _, data := range samples {
		for _, enc := range encdings {
			noPanic(t, "decode-enc-"+enc, func() {
				_ = decodeContentEncoding(data, enc)
			})
		}
		for _, ct := range ctypes {
			noPanic(t, "decode-ct-"+ct, func() {
				_ = decodeCharset(data, ct)
			})
		}
	}
	noPanic(t, "charset-html-meta", func() {
		for _, d := range samples {
			_ = charsetFromHTMLMeta(d)
		}
		_ = charsetFromHTMLMeta([]byte(strings.Repeat("<meta charset=", 1000)))
	})
}

// ---------- 数据集：畸形 CSV / JSON ----------

func TestAbnormalDataset(t *testing.T) {
	jsonCases := []string{
		"", " ", "null", "{}", "[]", "[{}]", "[1,2,3]", "{\"data\":null}",
		"{\"data\":[1,2]}", "{\"rows\":[{},null]}", "not json", "{", "[",
		strings.Repeat("[", 200),
	}
	for i, s := range jsonCases {
		noPanic(t, "dataset-json-"+strconvItoa(i), func() {
			_, _ = parseJSONDataset([]byte(s))
		})
	}
	csvCases := []string{
		"", ",", "a,b\n", "a,b\n1", "a,b\n1,2,3", "\"unclosed", "a,a\n1,2",
		"\x00\xff", strings.Repeat("a,", 5000),
	}
	for i, s := range csvCases {
		noPanic(t, "dataset-csv-"+strconvItoa(i), func() {
			_, _ = parseCSVDataset([]byte(s))
		})
	}
	// nil 场景 / 空行的数据驱动
	noPanic(t, "dataset-run-nil", func() {
		_ = RunDataset(nil, nil, nil)
		_ = RunDataset(model.NewScenario("s"), []DataRow{nil, {}}, nil)
	})
}

// ---------- 导出表格：任意畸形值 ----------

func TestAbnormalBuildTable(t *testing.T) {
	vals := []interface{}{
		nil, "", "not json", "[", "[1,2]", `{"a":1}`,
		[]interface{}{}, []interface{}{nil, 1, "x", map[string]interface{}{"a": 1}},
		[]map[string]interface{}{{}, {"a": nil}},
		math.NaN(), math.Inf(1), make(chan int), func() {},
	}
	for i, v := range vals {
		noPanic(t, "table-"+strconvItoa(i), func() {
			_, _, _ = BuildTable(v)
			_ = IsTabular(v)
			_ = cellStr(v)
			_ = toStr(v)
			_ = valueLen(v)
		})
	}
}

// ---------- cURL 解析：畸形命令 ----------

func TestAbnormalCurl(t *testing.T) {
	cmds := []string{
		"", " ", "curl", "curl '", "curl \"", "curl \\", "curl -X", "curl -H",
		"curl http://", "curl 'http://x' -H ':", "curl -d", "curl -u",
		"curl\ttab\nnewline", "curl ^\r\n", "curl `\n", "curl -H '' http://x",
		"curl --url", "curl -x", "curl -X'' --url=''",
		strings.Repeat("curl ", 500) + "http://x",
	}
	for i, cmd := range cmds {
		noPanic(t, "curl-"+strconvItoa(i), func() {
			req, err := ParseCurl(cmd)
			if err == nil && req != nil {
				_ = req.ToStep("", "")
				_ = req.ToStep("name", "http://x")
			}
		})
	}
}

// ---------- 小工具 ----------

func strconvItoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [24]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

func shortLabel(s string) string {
	r := []rune(s)
	if len(r) > 12 {
		return string(r[:12])
	}
	return s
}
