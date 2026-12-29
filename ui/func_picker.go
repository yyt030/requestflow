package ui

import (
	"strings"

	"github.com/egoist/mygo/ui"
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

// funcSnippets 按分组顺序列出常用动态函数；参数为占位示例，插入后可直接改写。
var funcSnippets = []funcSnippet{
	{"时间", "当前日期  ${__time(yyyyMMdd)}", "${__time(yyyyMMdd)}", "按 Java 格式输出当前时间；同一次请求内请求头/体取同一时刻"},
	{"时间", "当前时间  ${__time(yyyy-MM-dd HH:mm:ss)}", "${__time(yyyy-MM-dd HH:mm:ss)}", "常用日期时间格式；每次发送重新取值"},
	{"时间", "时分秒毫秒  ${__time(HHmmssSSS)}", "${__time(HHmmssSSS)}", "常用于流水号/幂等键后缀"},
	{"时间", "时间戳(秒)  ${__timestamp()}", "${__timestamp()}", "Unix 时间戳，10 位秒级"},
	{"时间", "时间戳(毫秒)  ${__timestamp(ms)}", "${__timestamp(ms)}", "Unix 时间戳，13 位毫秒级"},
	{"随机", "随机整数  ${__RandomInt(1000,9999)}", "${__RandomInt(1000,9999)}", "含端点的随机整数；只写一个参数表示 0..该值"},
	{"随机", "随机 8 位字符  ${__RandomString(8)}", "${__RandomString(8)}", "从字母+数字中随机取 8 位"},
	{"随机", "随机 4 位数字  ${__RandomString(4,0123456789)}", "${__RandomString(4,0123456789)}", "从指定字符集随机取 N 位"},
	{"随机", "随机选项  ${__RandomFromList(选项A|选项B|选项C)}", "${__RandomFromList(选项A|选项B|选项C)}", "用 | 分隔候选值（也可用逗号），随机取一项"},
	{"随机", "UUID  ${__UUID()}", "${__UUID()}", "UUID v4；${__UUID(nodash)} 输出 32 位无连字符"},
	{"唯一", "自增序号  ${__Counter(id,1,1)}", "${__Counter(id,1,1)}", "参数为 名称,起始值,步长；同一请求头/体一致，跨请求递增；调试时可重置"},
	{"数据", "CSV 第 0 列  ${__CSVRead(users.csv,0)}", "${__CSVRead(users.csv,0)}", "逐行读取 CSV 第 0 列（首行默认表头）；相对路径按当前目录→场景目录查找"},
	{"数据", "文件内容  ${__FileToString(body.txt)}", "${__FileToString(body.txt)}", "读取文本文件内容（相对路径规则同上）"},
	{"数据", "环境变量  ${__Env(NAME,default)}", "${__Env(NAME,default)}", "读取系统环境变量，未设置时用第二个参数"},
	{"转换", "Base64 编码  ${__Base64Encode(text)}", "${__Base64Encode(text)}", "标准 Base64 编码"},
	{"转换", "Base64 解码  ${__Base64Decode(text)}", "${__Base64Decode(text)}", "标准 Base64 解码，非法输入返回空串"},
	{"转换", "URL 编码  ${__URLEncode(text)}", "${__URLEncode(text)}", "按表单/查询参数规则做百分号编码"},
	{"转换", "URL 解码  ${__URLDecode(text)}", "${__URLDecode(text)}", "还原 URL 编码内容"},
	{"转换", "MD5  ${__MD5(text)}", "${__MD5(text)}", "32 位小写十六进制 MD5"},
	{"转换", "SHA256  ${__SHA256(text)}", "${__SHA256(text)}", "64 位小写十六进制 SHA-256"},
	{"转换", "JSON 转义  ${__JSONEscape(text)}", "${__JSONEscape(text)}", "转义引号/换行/反斜杠，便于嵌入 JSON 字符串（不含外侧引号）"},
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
		Tooltip("插入动态生成函数（时间/随机/UUID/自增/CSV/编码等）；每次发送重新生成，支持在光标处插入")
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
			if len(items) == 1 {
				s := items[0]
				if m.Item(s.label).Tooltip(s.tip).Chosen() {
					anchor, caret := a.caretAt(key)
					insertSnippetAt(target, s.snippet, multiline, anchor, caret)
					if after != nil {
						after()
					}
				}
				continue
			}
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
	})
}

// funcGroups 子菜单分组顺序（与 funcSnippets 的 group 对应）。
var funcGroups = []string{"时间", "随机", "唯一", "数据", "转换"}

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
