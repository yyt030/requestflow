package ui

import (
	"testing"

	"requestflow/model"
)

// 回归案例 REG-UI-004：步骤名双击编辑与侧栏步骤搜索过滤。
//
// 现象：步骤名双击进入编辑态后需要确认/取消才能退出；侧栏搜索应按名称或
// 类型过滤（忽略大小写与前后空白），空词时展示全部步骤。
// 复现：双击步骤名改名并点保存；侧栏搜索框输入「翻页」。
// 预期：名称写回 step.Name 且退出编辑态；搜索仅命中匹配步骤。
func TestStepNameDoubleClickCommit(t *testing.T) {
	a := &App{}
	step := &model.Step{Name: "登录"}
	a.stepNameEditing = true
	a.stepNameBuf = "  登录并提取 token  "
	a.commitStepName(step)
	if step.Name != "登录并提取 token" {
		t.Fatalf("名称应写回去掉首尾空白的文本，得到 %q", step.Name)
	}
	if a.stepNameEditing {
		t.Fatal("提交后应退出编辑态")
	}

	// 空名保留原名称，不把步骤改成无名。
	a.stepNameEditing = true
	a.stepNameBuf = "   "
	a.commitStepName(step)
	if step.Name != "登录并提取 token" {
		t.Fatalf("空名不应覆盖原名称，得到 %q", step.Name)
	}
}

// TestSidebarStepSearchMatches 覆盖侧栏搜索的匹配规则。
func TestSidebarStepSearchMatches(t *testing.T) {
	steps := []model.Step{
		{Name: "登录", Type: model.StepRequest},
		{Name: "翻页抓取", Type: model.StepLoop},
		{Name: "导出", Type: model.StepExport},
	}
	cases := []struct {
		q    string
		want []string
	}{
		{"", []string{"登录", "翻页抓取", "导出"}},
		{"   ", []string{"登录", "翻页抓取", "导出"}},
		{"翻页", []string{"翻页抓取"}},
		{"loop", []string{"翻页抓取"}}, // 按类型匹配，忽略大小写
		{"不存在的词", nil},
	}
	for _, tc := range cases {
		var got []string
		for i := range steps {
			if stepMatchesSearch(&steps[i], tc.q) {
				got = append(got, steps[i].Name)
			}
		}
		if len(got) != len(tc.want) {
			t.Errorf("搜索 %q 命中 %v, 期望 %v", tc.q, got, tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("搜索 %q 命中 %v, 期望 %v", tc.q, got, tc.want)
				break
			}
		}
	}
}
