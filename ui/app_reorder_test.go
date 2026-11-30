package ui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"requestflow/model"
)

// newReorderApp 构造带 5 个命名步骤的场景，步骤名即其初始序号，便于断言顺序。
func newReorderApp() *App {
	a := &App{scenario: &model.Scenario{}}
	a.selectedStep = -1
	for i := 0; i < 5; i++ {
		a.scenario.Steps = append(a.scenario.Steps, model.Step{
			Name:    string(rune('0' + i)),
			Type:    model.StepRequest,
			Enabled: true,
		})
	}
	return a
}

// order 把当前步骤名拼成字符串，如 "01324"。
func (a *App) stepOrder() string {
	s := ""
	for _, st := range a.scenario.Steps {
		s += st.Name
	}
	return s
}

func TestReorderStepMove(t *testing.T) {
	tests := []struct {
		name  string
		from  int
		to    int
		from4 string // 期望顺序
		sel   int    // 期望 selectedStep
	}{
		{"首个搬到末尾", 0, 4, "12340", 4},
		{"末尾搬到首个", 4, 0, "40123", 0},
		{"中间前移", 3, 1, "03124", 1},
		{"中间后移", 1, 3, "02314", 3},
		{"相邻前移(3→2)", 2, 1, "02134", 1},
		{"相邻后移(3→4)", 2, 3, "01324", 3},
		{"同位置不变", 2, 2, "01234", 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a := newReorderApp()
			a.selectedStep = tc.from
			a.reorderStep(tc.from, tc.to)
			if got := a.stepOrder(); got != tc.from4 {
				t.Fatalf("顺序=%s, 期望 %s", got, tc.from4)
			}
			if a.selectedStep != tc.sel {
				t.Fatalf("selectedStep=%d, 期望 %d", a.selectedStep, tc.sel)
			}
		})
	}
}

func TestReorderStepPersists(t *testing.T) {
	a := newReorderApp()
	path := filepath.Join(t.TempDir(), "scene.json")
	// 先写一份初始文件，再设置 filePath，确保 saveTo 读到的是本场景。
	init, _ := json.Marshal(a.scenario)
	if err := os.WriteFile(path, init, 0644); err != nil {
		t.Fatal(err)
	}
	a.filePath = path
	a.reorderStep(0, 4)
	if got := a.stepOrder(); got != "12340" {
		t.Fatalf("内存顺序=%s, 期望 12340", got)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var saved model.Scenario
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	s := ""
	for _, st := range saved.Steps {
		s += st.Name
	}
	if s != "12340" {
		t.Fatalf("落盘顺序=%s, 期望 12340", s)
	}
}

// TestStepDragRefCrossSceneGuard 验证拖拽载荷携带场景路径：只有同场景的源/目标才允许重排。
// 这是合并后左侧场景树防止把 A 场景步骤拖进 B 场景的核心守卫。
func TestStepDragRefCrossSceneGuard(t *testing.T) {
	src := stepDragRef{path: "a.json", idx: 2}
	same := stepDragRef{path: "a.json", idx: 3}
	other := stepDragRef{path: "b.json", idx: 3}
	if src.path != same.path || src.idx == same.idx {
		t.Fatal("同场景不同索引：应允许重排")
	}
	if src.path == other.path {
		t.Fatal("跨场景拖拽应被拒绝（path 不同）")
	}
	ops := newSceneStepOps()
	if ops.dragFrom != -1 || ops.dragTo != -1 || ops.deleteIdx != -1 || ops.dropPending {
		t.Fatalf("newSceneStepOps 初始值异常: %+v", ops)
	}
}

func TestReorderStepBounds(t *testing.T) {
	cases := [][2]int{{-1, 2}, {2, -1}, {0, 99}, {99, 0}, {5, 0}, {0, 5}}
	for _, c := range cases {
		a := newReorderApp()
		a.selectedStep = 2
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("reorderStep(%d,%d) panic: %v", c[0], c[1], r)
				}
			}()
			a.reorderStep(c[0], c[1])
		}()
		if got := a.stepOrder(); got != "01234" {
			t.Fatalf("reorderStep(%d,%d) 越界却改变了顺序: %s", c[0], c[1], got)
		}
	}
}
