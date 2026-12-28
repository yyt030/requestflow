package ui

// editorMainWidth 估算主区可用宽度（窗口内容宽 - 侧栏宽）。
// side <= 44 视为侧栏未初始化，按默认 280 估算；折叠态由调用方传实际宽度。
func editorMainWidth(winW, side int) int {
	if side < 44 {
		side = 280
	}
	w := winW - side
	if w < 0 {
		return 0
	}
	return w
}

// editorCompact 按主区宽度返回紧凑策略：
// hideHints 隐藏步骤标签行右侧提示（窄宽度下提示会被压成竖排，撑高整行并裁掉标签）；
// tightTabs 缩小标签内边距，保证 7 个标签在窄主区也能完整显示。
func editorCompact(mainW int) (hideHints, tightTabs bool) {
	return mainW < 620, mainW < 480
}

// editorCompactFlags 读取当前窗口与侧栏状态，计算主区紧凑策略。
// win 为 nil（首帧）时按宽屏处理，避免启动瞬间闪一下紧凑态。
func (a *App) editorCompactFlags() (bool, bool) {
	winW := 1440
	if a.win != nil {
		if cw, _ := a.win.ContentSize(); cw > 0 {
			winW = cw
		}
	}
	return editorCompact(editorMainWidth(winW, int(a.splitSide)))
}
