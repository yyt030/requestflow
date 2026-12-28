package ui

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// 顶栏响应式档位。窗口变窄时渐进收起次要元素，保证核心操作（运行/文件/导入）
// 始终可见且不重叠；Wrap 作为最后兜底，任何档位下都不允许子元素相互覆盖。
type toolbarMode int

const (
	tbTiny   toolbarMode = iota // < 850：工作区/环境也退化为纯图标
	tbNarrow                    // 850~999：隐藏搜索框，次要按钮纯图标
	tbMedium                    // 1000~1199：隐藏品牌副标题/场景名，搜索框缩窄
	tbWide                      // >= 1200：完整显示
)

// toolbarModeFor 根据窗口内容宽度返回档位。win 为 nil（首帧）时按最宽处理，
// 避免启动瞬间闪一下收起态；ContentSize 读的是上一帧尺寸，resize 时延迟一帧可接受。
func toolbarModeFor(win *mygo.Window) toolbarMode {
	w := 1440
	if win != nil {
		if cw, _ := win.ContentSize(); cw > 0 {
			w = cw
		}
	}
	return toolbarModeForWidth(float32(w))
}

// toolbarModeForWidth 是档位判定的纯函数，便于回归测试直接覆盖阈值边界。
func toolbarModeForWidth(w float32) toolbarMode {
	switch {
	case w >= 1200:
		return tbWide
	case w >= 1000:
		return tbMedium
	case w >= 850:
		return tbNarrow
	default:
		return tbTiny
	}
}

// toolbarSearchWidth 返回当前档位下搜索框宽度，0 表示隐藏。
func toolbarSearchWidth(m toolbarMode) float32 {
	switch m {
	case tbWide:
		return 180
	case tbMedium:
		return 120
	default:
		return 0
	}
}

// toolbarLabel 在允许显示文字的档位下渲染「图标 + 文字」，否则只渲染图标。
// 用于把「导入/数据驱动/更多/辅助面板」等次要按钮在窄窗口下收成纯图标（保留 tooltip）。
func toolbarLabel(c *ui.Context, t *ui.Theme, m toolbarMode, icon *ui.SVG, label string, iconCol ui.Color) {
	if m >= tbMedium {
		toolbarIconLabel(c, t, icon, label, iconCol)
		return
	}
	ui.Icon(c, icon).Size(15, 15).TextColor(iconCol)
}
