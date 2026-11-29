package ui

import (
	"testing"

	"requestflow/model"
)

// TestBodySourceMapping 验证内容来源的存盘值与界面文案双向映射。
func TestBodySourceMapping(t *testing.T) {
	cases := []struct {
		stored string
		label  string
	}{
		{"", "内联文本"},
		{"text", "内联文本"},
		{"file", "从文件读取"},
		{"FILE", "从文件读取"},
		{"  file  ", "从文件读取"},
	}
	for _, c := range cases {
		if got := bodySourceLabel(c.stored); got != c.label {
			t.Errorf("bodySourceLabel(%q)=%q want %q", c.stored, got, c.label)
		}
	}
	if bodySourceValue("从文件读取") != "file" {
		t.Fatal("从文件读取应映射为 file")
	}
	if bodySourceValue("内联文本") != "text" {
		t.Fatal("内联文本应映射为 text")
	}
}

// TestSyncStepToDebugFileSource 验证请求体文件来源字段能同步到调试快照，
// 且回退到内联文本时快照也跟着清空，避免残留旧文件路径。
func TestSyncStepToDebugFileSource(t *testing.T) {
	a := &App{scenario: model.NewScenario("s")}
	step := &model.Step{
		Type: model.StepRequest, Method: "POST", URL: "/upload",
		BodyFrom: "file", BodyFile: "/data/payload.json", BodyType: "binary",
	}
	a.syncStepToDebug(step)
	if a.debugBodyFrom != "file" || a.debugBodyFile != "/data/payload.json" {
		t.Fatalf("文件来源未同步: from=%q file=%q", a.debugBodyFrom, a.debugBodyFile)
	}
	// 切回内联文本：快照的来源/路径应被清空。
	step.BodyFrom = "text"
	step.BodyFile = ""
	a.syncStepToDebug(step)
	if a.debugBodyFrom != "text" || a.debugBodyFile != "" {
		t.Fatalf("切回内联未同步: from=%q file=%q", a.debugBodyFrom, a.debugBodyFile)
	}
}

// TestDebugTabFingerprintFileSource 验证 Body 子标签指纹包含文件来源字段，
// 切换来源或改路径都会被标记为「已修改」。
func TestDebugTabFingerprintFileSource(t *testing.T) {
	a := &App{scenario: model.NewScenario("s")}
	a.debugBodyFrom = "text"
	base := debugTabFingerprint(a, 2)
	a.debugBodyFrom = "file"
	a.debugBodyFile = "/tmp/a.json"
	if debugTabFingerprint(a, 2) == base {
		t.Fatal("切换文件来源应改变 Body 指纹")
	}
	base = debugTabFingerprint(a, 2)
	a.debugBodyFile = "/tmp/b.json"
	if debugTabFingerprint(a, 2) == base {
		t.Fatal("改文件路径应改变 Body 指纹")
	}
}
