package ui

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"requestflow/engine"
)

// 本文件实现请求内容（URL / Params / Headers / Body）旁的「函数」插入菜单：
// 常用动态生成函数按类别列出，点击即把 ${__函数(参数)} 插入到光标处（未聚焦时追加），
// 避免手敲函数名与参数格式出错。函数由 engine 渲染，每次发送重新生成。

// funcSnippet 一条可插入的函数写法。
type funcSnippet struct {
	group   string // 菜单分组标题
	label   string // 菜单显示名（含示例语法）
	snippet string // 实际插入的文本
	tip     string // 悬停说明
}

// funcSnippets 由引擎函数手册生成「函数」插入菜单的条目：菜单与手册共用
// 同一份文档（engine.FuncDocs），写法、分组与说明不会出现两处漂移。
var funcSnippets = buildFuncSnippets()

func buildFuncSnippets() []funcSnippet {
	var out []funcSnippet
	for _, d := range engine.FuncDocs() {
		for _, ex := range d.InsertExamples() {
			out = append(out, funcSnippet{
				group:   d.Group,
				label:   ex.Note + "  " + ex.Expr,
				snippet: ex.Expr,
				tip:     d.Summary,
			})
		}
	}
	return out
}

// caretPos 记录某个输入控件最近一次的光标/选区（按 rune 偏移）。
type caretPos struct {
	anchor int
	caret  int
}

// captureCaret 记录输入框的光标位置，供「函数」菜单在光标处插入。
func (a *App) captureCaret(key string, anchor, caret int) {
	if a.fieldCarets == nil {
		a.fieldCarets = map[string]caretPos{}
	}
	a.fieldCarets[key] = caretPos{anchor: anchor, caret: caret}
}

// caretAt 取最近一次记录的光标位置；没有记录时返回 (0,0)。
func (a *App) caretAt(key string) (int, int) {
	if a.fieldCarets == nil {
		return 0, 0
	}
	p := a.fieldCarets[key]
	return p.anchor, p.caret
}

// insertSnippetAt 在光标处插入片段（替换选区）；没有光标记录时按字段类型追加：
// 多行字段（Params/Headers）另起一行，行内字段直接拼接。
func insertSnippetAt(target *string, snippet string, multiline bool, anchor, caret int) {
	if target == nil {
		return
	}
	runes := []rune(*target)
	if anchor != 0 || caret != 0 {
		if anchor > caret {
			anchor, caret = caret, anchor
		}
		anchor = clampInt(anchor, 0, len(runes))
		caret = clampInt(caret, 0, len(runes))
		out := make([]rune, 0, len(runes)-(caret-anchor)+len([]rune(snippet)))
		out = append(out, runes[:anchor]...)
		out = append(out, []rune(snippet)...)
		out = append(out, runes[caret:]...)
		*target = string(out)
		return
	}
	cur := *target
	if cur == "" {
		*target = snippet
		return
	}
	if multiline && !strings.HasSuffix(cur, "\n") {
		cur += "\n"
	}
	*target = cur + snippet
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// funcInsertButton 渲染「✦ 函数」菜单按钮：按分组列出常用动态函数，点击插入到 target。
// key 用于区分同一帧内多个插入按钮，同时作为光标记录键；after 在插入后调用（用于同步模型）。
func (a *App) funcInsertButton(c *ui.Context, t *ui.Theme, key string, target *string, multiline bool, after func()) {
	btn := ui.ButtonBase(c.Key("funcinsert-"+key)).Height(28).Padding(0, 9).Radius(6).
		AlignItems(ui.Center).Cursor(ui.CursorPointer).
		Tooltip("插入动态生成函数（时间/随机/签名/CSV/编码/Mock 造数/中文习惯等）；每次发送重新生成，支持在光标处插入；菜单底部可打开函数手册")
	if btn.Hovered() {
		btn.Background(t.SurfaceHover).Border(1, t.Border)
	} else {
		btn.Border(1, t.Border.Mix(t.Surface, 0.35))
	}
	btn.Children(func() { toolbarIconLabel(c, t, iconSparkle, "函数", t.Text) })
	btn.PopoverMenuButton(func(m *ui.Menu) {
		m.MaxWidth(250)
		// 按类别折叠为子菜单，避免一屏列出二十多项被窗口底部裁掉。
		for _, g := range funcGroups {
			items := funcGroupItems(g)
			if len(items) == 0 {
				continue
			}
			// 所有分组统一用子菜单，即使该组只有一个函数：一级菜单只列分组名，
			// 避免长标签（如自增序号）被截断，也让「唯一」与其它组行为一致。
			m.Submenu(g, func(sub *ui.Menu) {
				sub.MaxWidth(440)
				for _, s := range items {
					s := s
					if sub.Item(s.label).Tooltip(s.tip).Chosen() {
						anchor, caret := a.caretAt(key)
						insertSnippetAt(target, s.snippet, multiline, anchor, caret)
						if after != nil {
							after()
						}
					}
				}
			})
		}
		m.Separator()
		if m.Item("函数手册…").Shortcut(0, ui.KeyF1).Chosen() {
			a.openFuncManual()
		}
	})
}

// funcGroups 子菜单分组顺序，与函数手册一致。
var funcGroups = engine.FuncGroups

// funcGroupItems 返回某分组的函数条目（保持定义顺序）。
func funcGroupItems(group string) []funcSnippet {
	var out []funcSnippet
	for _, s := range funcSnippets {
		if s.group == group {
			out = append(out, s)
		}
	}
	return out
}
