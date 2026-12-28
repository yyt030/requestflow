package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// 回归案例 REG-UI-002（v1.43.1 修复）：顶栏窄窗口菜单被裁切/重合。
//
// 现象：窗口缩到 900px 时「运行」按钮被裁掉一半，760px 时右侧「数据驱动/
// 运行/更多/辅助面板」整体消失，品牌副标题还换行挤压。
// 根因：顶栏是单行 Row，所有元素固定宽度、不收缩不换行。
// 修复：按窗口内容宽度分四档渐进收起次要元素，Wrap 兜底。
// 复现：把窗口缩到 900/760px，确认运行按钮完整可见、无重叠。
// 每次回归必跑（make regress / make check）。
func TestToolbarModeThresholds(t *testing.T) {
	cases := []struct {
		w    float32
		want toolbarMode
	}{
		{1440, tbWide},
		{1200, tbWide},
		{1199, tbMedium},
		{1000, tbMedium},
		{999, tbNarrow},
		{850, tbNarrow},
		{849, tbTiny},
		{680, tbTiny},
		{0, tbTiny},
	}
	for _, tc := range cases {
		if got := toolbarModeForWidth(tc.w); got != tc.want {
			t.Errorf("宽度 %.0f 档位 = %v, 期望 %v", tc.w, got, tc.want)
		}
	}
	// 首帧 win 为 nil 时按最宽档处理，避免启动瞬间闪一下收起态。
	if got := toolbarModeFor(nil); got != tbWide {
		t.Fatalf("nil 窗口应返回 tbWide，得到 %v", got)
	}
}

// TestToolbarSearchWidthByMode 搜索框按档位缩窄直至隐藏。
func TestToolbarSearchWidthByMode(t *testing.T) {
	cases := []struct {
		m    toolbarMode
		want float32
	}{
		{tbWide, 180},
		{tbMedium, 120},
		{tbNarrow, 0},
		{tbTiny, 0},
	}
	for _, tc := range cases {
		if got := toolbarSearchWidth(tc.m); got != tc.want {
			t.Errorf("档位 %v 搜索框宽度 = %.0f, 期望 %.0f", tc.m, got, tc.want)
		}
	}
}

// TestToolbarLabelShrinksToIcon 宽档显示文字，窄档只渲染图标，避免撑破顶栏。
func TestToolbarLabelShrinksToIcon(t *testing.T) {
	render := func(m toolbarMode) *ui.Tester {
		return ui.NewTester(func(c *ui.Context) {
			toolbarLabel(c, c.Theme(), m, iconImport, "导入", c.Theme().Text)
		}, 400, 100)
	}
	wide := render(tbWide)
	wide.Frame()
	if _, ok := wide.Find("导入"); !ok {
		t.Fatal("宽档应显示「导入」文字标签")
	}
	narrow := render(tbNarrow)
	narrow.Frame()
	if _, ok := narrow.Find("导入"); ok {
		t.Fatal("窄档应退化为纯图标，不应再显示「导入」文字标签")
	}
}
