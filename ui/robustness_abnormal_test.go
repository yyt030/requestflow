package ui

// UI/场景层异常冲击测试：验证畸形场景文件、极端索引、恶意文件名、
// 畸形文本在 UI 侧处理路径上不 panic、不越界。

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"requestflow/model"
)

func uiNoPanic(t *testing.T, name string, fn func()) {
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

func uiItoa(n int) string {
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

// ---------- 畸形场景 JSON 加载 ----------

func TestAbnormalApplyLoadedScenario(t *testing.T) {
	jsons := []string{
		"", " ", "null", "{}", "[]", "{", "[", "\"str\"", "123", "true",
		`{"steps":null}`, `{"steps":[null]}`, `{"steps":[{}]}`,
		`{"name":"x","variables":null,"steps":[{"type":"loop","children":null}]}`,
		`{"steps":[{` + strings.Repeat(`"x":`, 500) + `1` + strings.Repeat(`}`, 500) + `}]}`,
		`{"environments":null,"activeEnv":1}`,
		`{"variables":{"a":1,"b":true}}`, // 非字符串值
	}
	for i, s := range jsons {
		uiNoPanic(t, "load-json-"+uiItoa(i), func() {
			var sc model.Scenario
			if err := json.Unmarshal([]byte(s), &sc); err != nil {
				return
			}
			a := &App{scenario: model.NewScenario("old")}
			a.applyLoadedScenario(&sc, "/tmp/nonexistent-"+uiItoa(i)+".json")
		})
	}

	// 极端：nil 场景指针
	uiNoPanic(t, "load-nil-scenario", func() {
		a := &App{scenario: model.NewScenario("old")}
		a.applyLoadedScenario(nil, "")
	})
}

// ---------- 极端索引：删除 / 重排 / 剪贴板 ----------

func TestAbnormalStepOps(t *testing.T) {
	idxs := []int{-100, -1, 0, 1, 2, 3, 100, 1 << 30}
	for _, from := range idxs {
		for _, to := range idxs {
			uiNoPanic(t, "reorder-"+uiItoa(from)+"-to-"+uiItoa(to), func() {
				a := &App{scenario: model.NewScenario("s"), selectedStep: 0}
				for i := 0; i < 3; i++ {
					a.appendStep(model.StepRequest)
				}
				a.reorderStep(from, to)
			})
		}
	}
	for _, idx := range idxs {
		uiNoPanic(t, "delete-"+uiItoa(idx), func() {
			a := &App{scenario: model.NewScenario("s"), selectedStep: idx}
			a.appendStep(model.StepRequest)
			a.deleteStep(idx)
		})
		uiNoPanic(t, "copy-"+uiItoa(idx), func() {
			a := &App{scenario: model.NewScenario("s")}
			a.appendStep(model.StepRequest)
			a.copySteps("", idx, false)
			a.copySteps("", idx, true)
		})
		uiNoPanic(t, "paste-at-"+uiItoa(idx), func() {
			a := &App{scenario: model.NewScenario("s")}
			a.appendStep(model.StepRequest)
			a.copySteps("", 0, false)
			a.pasteSteps("", idx)
		})
	}

	// 深嵌套子树：clone / 重生 ID 不应栈溢出
	uiNoPanic(t, "deep-clone", func() {
		root := model.Step{ID: "root", Type: model.StepLoop}
		cur := &root
		for i := 0; i < 500; i++ {
			child := model.Step{ID: uiItoa(i), Type: model.StepLoop}
			cur.Children = append(cur.Children, child)
			cur = &cur.Children[0]
		}
		a := &App{scenario: model.NewScenario("s")}
		a.scenario.Steps = append(a.scenario.Steps, root)
		_ = cloneStep(root)
		a.copySteps("", 0, false)
		a.pasteSteps("", 1)
	})
}

// ---------- 格式化：畸形文本 ----------

func TestAbnormalFormatContent(t *testing.T) {
	texts := []string{
		"", " ", "{", "[", "{{", "}}", "<", ">", "</a>", "<a", "<!--",
		"a:1\nb:", "a=1\nb", strings.Repeat("<a>", 1000),
		strings.Repeat("{\"a\":", 300) + "1" + strings.Repeat("}", 300),
		"\x00\xff", strings.Repeat("k:v\n", 5000),
		"中文键：值\n英文键:value", "😀:1\nx:2",
	}
	for i, s := range texts {
		uiNoPanic(t, "format-"+uiItoa(i), func() {
			_, _, _ = FormatContent(s)
		})
	}

	// hexdump：空 / 超长 / 任意字节
	uiNoPanic(t, "hexdump", func() {
		_ = hexDump(nil)
		_ = hexDump([]byte{})
		_ = hexDump([]byte("\x00\xff\xfe"))
		_ = hexDump([]byte(strings.Repeat("x", 200000)))
	})
}

// ---------- 恶意文件名 / 场景名 ----------

func TestAbnormalPathNames(t *testing.T) {
	names := []string{
		"", " ", ".", "..", "/", "../../etc/passwd", "\x00", "a/b\\c",
		strings.Repeat("长", 5000), "😀名", "con", "NUL",
	}
	for i, name := range names {
		uiNoPanic(t, "safe-filename-"+uiItoa(i), func() {
			_ = safeFileName(name)
		})
		uiNoPanic(t, "scenario-name-"+uiItoa(i), func() {
			_ = scenarioNameFromFile(name)
		})
	}

	// 从畸形文件读场景步骤摘要
	uiNoPanic(t, "scene-steps-bad-file", func() {
		a := &App{}
		_ = a.sceneSteps("/nonexistent/\x00bad.json")
		dir := t.TempDir()
		p := filepath.Join(dir, "bad.json")
		_ = os.WriteFile(p, []byte("{not json"), 0644)
		_ = a.sceneSteps(p)
	})

	// 结果错误信息文本
	uiNoPanic(t, "result-err-text", func() {
		_ = resultErrText(nil)
	})
}

// ---------- 剪贴板帧首分发：畸形 pending ----------

func TestAbnormalFlushClipPending(t *testing.T) {
	ops := []string{"", "unknown", "copy", "cut", "pasteBefore", "pasteAfter", "pasteStart", "pasteEnd"}
	for _, op := range ops {
		uiNoPanic(t, "flush-"+op, func() {
			a := &App{scenario: model.NewScenario("s")}
			a.appendStep(model.StepRequest)
			a.clipPending = &clipPendingOp{op: op, path: "", idx: 999}
			a.flushClipPending()
			// 再 flush 一次（pending 应已清空）
			a.flushClipPending()
		})
	}
}
