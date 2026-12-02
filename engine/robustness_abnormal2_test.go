package engine

// 异常冲击测试（续）：TCP 帧、断言、请求片段生成。
// 与 robustness_abnormal_test.go 同属 engine 包，共享 noPanic/strconvItoa/shortLabel。

import (
	"math"
	"net/http"
	"strings"
	"testing"

	"requestflow/model"
)

// ---------- TCP 帧：畸形长度 / 极端 digits / 短头 ----------

func TestAbnormalTCPFrame(t *testing.T) {
	specs := []frameSpec{
		{}, {kind: "ascii", digits: 0}, {kind: "ascii", digits: -5},
		{kind: "ascii", digits: 1}, {kind: "bin1"}, {kind: "bin2", bigEnd: true},
		{kind: "weird"},
	}
	texts := []string{"", "\\x", "\\xZ", "\\", "abc\\xGG", "\x00", strings.Repeat("a", 100)}
	for _, fs := range specs {
		for _, txt := range texts {
			noPanic(t, "tcp-payload-"+fs.kind+"-"+shortLabel(txt), func() {
				_, _ = buildTCPPayload(txt, "hex", fs)
				_, _ = buildTCPPayload(txt, "frame", fs)
				_, _ = buildTCPPayload(txt, "raw", fs)
				_ = fs.headSize()
			})
		}
	}
	// 帧头编解码极端值
	noPanic(t, "tcp-frame-extremes", func() {
		_ = frameLengthHead(0, 8)
		_ = frameLengthHead(123456789, 8)
		_ = frameLengthHead(999999999999, 3)
		_, _ = decodeFrameHeader(nil, frameSpec{kind: "bin1"})
		_, _ = decodeFrameHeader([]byte{0xff}, frameSpec{kind: "bin2"})
		_, _ = decodeFrameHeader([]byte("notnum"), frameSpec{kind: "ascii"})
		_, _ = decodeFrameHeader([]byte("-1"), frameSpec{kind: "ascii"})
		_, _ = decodeFrameHeader([]byte("999999999999"), frameSpec{kind: "ascii"})
		_, _ = encodeFrameHeader(math.MaxInt32, frameSpec{kind: "bin1"})
		_, _ = encodeFrameHeader(math.MaxInt32, frameSpec{kind: "bin2"})
	})
	// 伪造 step 的文件来源
	noPanic(t, "tcp-step-file-missing", func() {
		st := &model.Step{TCPSendFrom: "file", TCPSendFile: "/nonexistent/\x00path"}
		_, _ = buildTCPPayloadFromStep(st, "", "raw", frameSpec{})
	})
}

// ---------- 断言：畸形输入 ----------

func TestAbnormalAssert(t *testing.T) {
	ctx := NewContext(map[string]string{"v": "5"})
	resp := &model.Response{Text: `{"a":1}`, StatusCode: 200, Headers: map[string][]string{}}
	asserts := []model.Assert{
		{}, {Source: "status", Op: "eq", Value: "200"},
		{Source: "body", Op: "contains", Value: "a"},
		{Source: "jsonpath", Path: "a", Op: "eq", Value: "1"},
		{Source: "jsonpath", Path: "[[", Op: "gt", Value: "x"},
		{Source: "variable", Path: "v", Op: "gte", Value: "bad"},
		{Source: "header", Path: "", Op: "exists"},
		{Source: "??", Op: "??", Value: "??"},
	}
	for i, as := range asserts {
		noPanic(t, "assert-"+strconvItoa(i), func() {
			_ = applyAsserts(ctx, resp, []model.Assert{as})
			_, _, _ = assertOne(ctx, resp, as)
		})
	}
}

// ---------- HTTP 头/查询字符串转换：畸形 ----------

func TestAbnormalHeaderConvert(t *testing.T) {
	// 用畸形 Step 喂给请求片段生成器，验证头/变量渲染不 panic。
	steps := []*model.Step{
		nil,
		{Headers: nil},
		{Headers: map[string]string{"": "", "a": "{{", "b": "}}"}},
		{Headers: map[string]string{"Cookie": "\x00", "X": strings.Repeat("v", 5000)}},
		{Body: "{{\x00}}", AuthToken: "{{"},
	}
	for i, st := range steps {
		noPanic(t, "snippet-"+strconvItoa(i), func() {
			m := map[string]string{}
			if st != nil {
				m = collectHeaders(m, st)
			}
			_ = pyHeaders(m)
			_ = jsHeaders(m)
			if st != nil {
				_ = BuildSnippet("curl", st.Method, st.URL, m, st.Query, st.Body, st)
				_ = BuildSnippet("python", st.Method, st.URL, m, st.Query, st.Body, st)
			}
		})
	}
	noPanic(t, "header-http", func() {
		_ = decodeResponseBody(nil, http.Header{})
		_ = decodeResponseBody([]byte("x"), http.Header{"Content-Encoding": []string{"gzip"}})
	})
}
