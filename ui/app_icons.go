package ui

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"requestflow/model"
)

// resizeGripIcon 是标准 textarea 右下角的缩放手柄（两条斜线的小三角）。
// 用 currentColor 绘制，随主题文字色变化；比底部整条横线更通用、克制，
// 与浏览器/主流编辑器的 textarea resize handle 视觉一致。
var resizeGripIcon = ui.MustParseSVG([]byte(
	`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"><path d="M14 5L5 14"/><path d="M14 10l-4 4"/></svg>`))

// 步骤列表右侧的工具按钮图标：细线箭头与垃圾桶，用 currentColor 随文字色变化。

// 步骤列表右侧的工具按钮图标：细线箭头与垃圾桶，用 currentColor 随文字色变化。
var (
	iconMoveUp = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M8 13V3.5"/><path d="M4.5 7L8 3.5 11.5 7"/></svg>`))
	iconMoveDown = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M8 3v9.5"/><path d="M4.5 9L8 12.5 11.5 9"/></svg>`))
	iconDelete = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M2.7 4.2h10.6"/><path d="M6.2 4.2V2.7h3.6v1.5"/><path d="M4.2 4.2l.6 8.9h6.4l.6-8.9"/><path d="M6.6 6.6v4.1M9.4 6.6v4.1"/></svg>`))
	// 顶栏与 Collection 图标。
	iconSearch = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><circle cx="7" cy="7" r="4.2"/><path d="M10.2 10.2L14 14"/></svg>`))
	iconFolder = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"><path d="M2 4.5h4l1.4 1.6H14v6.4H2z"/></svg>`))
	iconSend = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M2 8l12-5-4 12-2.2-5.2L2 8z"/><path d="M7.8 9.8L14 3"/></svg>`))
	iconPlus = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"><path d="M8 3v10M3 8h10"/></svg>`))
	iconNew = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"><path d="M4 2h5l3 3v9H4z"/><path d="M9 2v3h3"/></svg>`))
	iconOpen = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"><path d="M2 5V3.5h4l1.3 1.5H14V13H2z"/></svg>`))
	iconSave = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"><path d="M3 2.5h8.5L13.5 5v8.5h-11z"/><path d="M5 2.5v4h6v-4M5 13.5v-4h6v4"/></svg>`))
	iconImport = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M8 2v8M5 7l3 3 3-3"/><path d="M3 11.5V14h10v-2.5"/></svg>`))
	// 文件树：通用文件图标（步骤作为文件节点，用类型色着色）。
	iconFile = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round"><path d="M4 1.8h5l3 3v9.4H4z"/><path d="M9 1.8v3h3"/></svg>`))

	// ── 统一线性图标集 ──
	// 顶栏/树/标签栏此前用 Unicode 字符（▦◈⇩⊞■▶⋯▤▾▸＋‹›✕↗⧉）当图标，
	// 这些字符字形高度与基线各异，和 SVG 图标混排必然参差。统一改为下列
	// currentColor 线性图标（统一 16×16 viewBox、1.4 描边、圆角端点），保证
	// 任意尺寸下都垂直居中、基线一致。

	// iconWorkspace 工作区：2×2 网格。
	iconWorkspace = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"><rect x="2.5" y="2.5" width="4.5" height="4.5" rx="1"/><rect x="9" y="2.5" width="4.5" height="4.5" rx="1"/><rect x="2.5" y="9" width="4.5" height="4.5" rx="1"/><rect x="9" y="9" width="4.5" height="4.5" rx="1"/></svg>`))
	// iconEnv 环境：菱形标签。
	iconEnv = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"><path d="M8 2.2l5.8 5.8L8 13.8 2.2 8z"/><circle cx="8" cy="8" r="1.4"/></svg>`))
	// iconData 数据驱动：表格网格。
	iconData = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"><rect x="2.2" y="2.5" width="11.6" height="11" rx="1.4"/><path d="M2.2 6.2h11.6M6.4 6.2v7.3"/></svg>`))
	// iconStop 停止：实心方块。
	iconStop = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"><rect x="4" y="4" width="8" height="8" rx="1.2"/></svg>`))
	// iconPlay 运行：实心三角。
	iconPlay = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"><path d="M5 3.2l8 4.8-8 4.8z"/></svg>`))
	// iconMore 更多：水平三点。
	iconMore = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor"><circle cx="3.5" cy="8" r="1.3"/><circle cx="8" cy="8" r="1.3"/><circle cx="12.5" cy="8" r="1.3"/></svg>`))
	// iconPanel 辅助面板：矩形 + 右侧栏。
	iconPanel = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"><rect x="2" y="2.5" width="12" height="11" rx="1.4"/><path d="M10.5 2.5v11"/></svg>`))
	// iconChevronDown / iconChevronRight / iconChevronLeft：折叠与下拉箭头。
	iconChevronDown = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M4 6l4 4 4-4"/></svg>`))
	iconChevronRight = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M6 3.5l4.5 4.5L6 12.5"/></svg>`))
	iconChevronLeft = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M10 3.5L5.5 8 10 12.5"/></svg>`))
	// iconClose 关闭：叉号。
	iconClose = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><path d="M4 4l8 8M12 4l-8 8"/></svg>`))
	// iconExternal 打开流程：箭头出框。
	iconExternal = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M8.5 3.5H12.5V7.5"/><path d="M12.5 3.5L7 9"/><path d="M11 9.5v3H3.5V5h3"/></svg>`))
	// iconCopy 复制：两个叠放方框。
	iconCopy = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"><rect x="5.5" y="5.5" width="8" height="8" rx="1.2"/><path d="M10.5 5.5V4a1.5 1.5 0 00-1.5-1.5H4A1.5 1.5 0 002.5 4v5A1.5 1.5 0 004 10.5h1.5"/></svg>`))
	// iconCheck 勾选。
	iconCheck = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M3 8.5l3.2 3.2L13 4.5"/></svg>`))
	// iconSparkle 格式化：星芒。
	iconSparkle = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"><path d="M8 2l1.4 4.6L14 8l-4.6 1.4L8 14l-1.4-4.6L2 8l4.6-1.4z"/></svg>`))
	// iconInfo 信息：圆圈 i。
	iconInfo = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"><circle cx="8" cy="8" r="6"/><path d="M8 7v4"/><circle cx="8" cy="4.8" r="0.6" fill="currentColor" stroke="none"/></svg>`))
	// iconEdit 编辑/重命名：铅笔。
	iconEdit = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M11.2 2.8l2 2 0 0-7.7 7.7-2.8.8.8-2.8z"/><path d="M10 4l2 2"/></svg>`))
	// iconX 叉号（断言失败等场景的语义标记）。
	iconX = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><path d="M4 4l8 8M12 4l-8 8"/></svg>`))
)

// Postman 风格配色：品牌橙与 HTTP 方法的语义色。

// Postman 风格配色：品牌橙与 HTTP 方法的语义色。
var (
	brandOrange  = ui.RGB(255, 108, 55) // Postman 标志橙
	methodColors = map[string]ui.Color{
		"GET": ui.RGB(97, 175, 254), "POST": ui.RGB(73, 204, 144),
		"PUT": ui.RGB(252, 161, 48), "PATCH": ui.RGB(80, 227, 194),
		"DELETE": ui.RGB(249, 62, 62), "HEAD": ui.RGB(144, 18, 254),
	}
	// 步骤类型图标色，让左侧 Collection 树一眼区分组件类型。
	stepColors = map[model.StepType]ui.Color{
		model.StepRequest: ui.RGB(97, 175, 254), model.StepTCP: ui.RGB(34, 197, 94), model.StepLoop: ui.RGB(144, 18, 254),
		model.StepBranch: ui.RGB(252, 161, 48), model.StepSwitch: ui.RGB(80, 227, 194),
		model.StepParallel: ui.RGB(59, 130, 246), model.StepMerge: ui.RGB(59, 130, 246),
		model.StepProcess: ui.RGB(148, 163, 184), model.StepScript: ui.RGB(234, 179, 8),
		model.StepAssert: ui.RGB(73, 204, 144), model.StepExport: ui.RGB(249, 115, 22),
	}
)

// methodColor 返回 HTTP 方法的语义色，未知方法用强调色。

// methodColor 返回 HTTP 方法的语义色，未知方法用强调色。
func methodColor(m string) ui.Color {
	if c, ok := methodColors[strings.ToUpper(strings.TrimSpace(m))]; ok {
		return c
	}
	return ui.RGB(148, 163, 184)
}

// iconButton 是通用图标按钮：透明底、hover 高亮，用于顶栏与侧栏。

// iconButton 是通用图标按钮：透明底、hover 高亮，用于顶栏与侧栏。
func iconButton(c *ui.Context, t *ui.Theme, key string, icon *ui.SVG, tip string, size float32, col ui.Color) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Size(size, size).Radius(5).Label(tip).Tooltip(tip).Cursor(ui.CursorPointer)
	b.Children(func() {
		ui.Icon(c, icon).Size(size-8, size-8).TextColor(col)
	})
	if b.Hovered() {
		b.Background(t.SurfaceHover)
	}
	return b
}

// toolbarIconButton 是顶栏统一的图标按钮：固定 30×30 与工具栏其它控件等高，
// 默认描边框（与相邻文字按钮视觉重量一致），hover 高亮。替代此前 size=28、
// 透明无框、与按钮高矮不一的老 iconButton 调用。
func toolbarIconButton(c *ui.Context, t *ui.Theme, key string, icon *ui.SVG, tip string, col ui.Color) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Size(30, 30).Radius(6).
		Label(tip).Tooltip(tip).Cursor(ui.CursorPointer).
		AlignItems(ui.Center).Justify(ui.Center)
	if b.Hovered() {
		b.Background(t.SurfaceHover).Border(1, t.Border)
	} else {
		b.Border(1, t.Border.Mix(t.Surface, 0.35))
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(16, 16).TextColor(col)
	})
	return b
}

// toolbarIconLabel 渲染顶栏「图标 + 文字」组合，图标与文字基线严格对齐：
// 两者放进同一 Row、AlignItems Center，图标尺寸固定 15×15，文字 12px。
// 返回 Row 供外层 ButtonBase 作为 Children 使用。
func toolbarIconLabel(c *ui.Context, t *ui.Theme, icon *ui.SVG, label string, iconCol ui.Color) {
	ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, icon).Size(15, 15).TextColor(iconCol)
		ui.Text(c, label).FontSize(fs(12)).SingleLine()
	})
}

// iconTextButton 是通用的「SVG 图标 + 文字」按钮，替代散落各处的
// "⧉ 复制" / "✨ 格式化" / "▶ 发送" 等 Unicode 符号按钮。
// 图标与文字放进同一 Row、AlignItems Center，尺寸/字号固定，基线一致。
// primary 时着强调色，否则普通描边按钮。
func iconTextButton(c *ui.Context, t *ui.Theme, key string, icon *ui.SVG, label, tip string, primary, disabled bool) ui.Element {
	var b ui.Element
	if primary {
		b = ui.ButtonBase(c.Key(key)).Height(30).Padding(0, 12).Radius(6).
			AlignItems(ui.Center).Cursor(ui.CursorPointer).Disabled(disabled).Tooltip(tip)
		if disabled {
			b.Background(t.Accent.Mix(t.Surface, 0.6))
		} else if b.Hovered() {
			b.Background(t.AccentHover)
		} else {
			b.Background(t.Accent)
		}
	} else {
		b = ui.ButtonBase(c.Key(key)).Height(28).Padding(0, 10).Radius(6).
			AlignItems(ui.Center).Cursor(ui.CursorPointer).Disabled(disabled).Tooltip(tip)
		if !disabled {
			if b.Hovered() {
				b.Background(t.SurfaceHover).Border(1, t.Border)
			} else {
				b.Border(1, t.Border.Mix(t.Surface, 0.35))
			}
		} else {
			b.Border(1, t.Border.Mix(t.Surface, 0.55))
		}
	}
	fg := t.Text
	iconCol := t.Text
	if primary {
		fg = t.AccentText
		iconCol = t.AccentText
	}
	txt := label
	ic := icon
	b.Children(func() {
		ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, ic).Size(15, 15).TextColor(iconCol)
			ui.Text(c, txt).FontSize(fs(12)).SingleLine().TextColor(fg)
		})
	})
	return b
}

// stepToolButton 渲染步骤列表右侧的轻量图标按钮：默认透明无边框，仅 hover 时淡色高亮，
// 比标准小方块按钮更克制；danger 用于删除按钮，图标着危险色。

// stepToolButton 渲染步骤列表右侧的轻量图标按钮：默认透明无边框，仅 hover 时淡色高亮，
// 比标准小方块按钮更克制；danger 用于删除按钮，图标着危险色。
func stepToolButton(c *ui.Context, t *ui.Theme, key string, icon *ui.SVG, tip string, disabled, danger bool) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Size(22, 22).Radius(4).Label(tip).Tooltip(tip).
		Cursor(ui.CursorPointer).Disabled(disabled)
	col := t.TextMuted
	if danger {
		col = t.Danger
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(13, 13).TextColor(col)
	})
	if b.Hovered() && !disabled {
		b.Background(t.SurfaceHover)
	}
	return b
}

// App 保存界面所有可变状态。view 是纯函数：从状态构建界面。
