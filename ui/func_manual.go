package ui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"requestflow/engine"
)

// 动态函数手册：集中查询构造请求时可用的生成函数，按分组浏览、按关键字搜索，
// 展示语法、参数、用例与行为说明。文档来自 engine.FuncDocs，与「函数」插入菜单同源。

// openFuncManual 打开函数手册；选中项无效时默认选中第一个函数。
func (a *App) openFuncManual() {
	a.showFuncManual = true
	if _, ok := engine.FuncDocByName(a.funcManualFunc); !ok {
		if docs := engine.FuncDocs(); len(docs) > 0 {
			a.funcManualFunc = docs[0].Name
		}
	}
}

// filterFuncDocs 按关键字过滤函数文档：匹配函数名、分组、语法、说明、参数与用例，
// 不区分大小写；空关键字返回全部（保持分组顺序）。
func filterFuncDocs(query string) []engine.FuncDoc {
	docs := engine.FuncDocs()
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return docs
	}
	out := make([]engine.FuncDoc, 0, len(docs))
	for _, d := range docs {
		if funcDocMatches(d, q) {
			out = append(out, d)
		}
	}
	return out
}

func funcDocMatches(d engine.FuncDoc, q string) bool {
	fields := []string{d.Name, d.Group, d.Syntax, d.Summary, d.Notes}
	for _, arg := range d.Args {
		fields = append(fields, arg.Name, arg.Desc)
	}
	for _, ex := range d.Use {
		fields = append(fields, ex.Expr, ex.Note, ex.Expect)
	}
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), q) {
			return true
		}
	}
	return false
}

// selectedFuncDoc 返回当前应展示的文档：选中项仍在过滤结果中则用它，
// 否则回退到第一条并回写选中项（搜索改变了结果集时保持左右联动）。
func (a *App) selectedFuncDoc(results []engine.FuncDoc) (engine.FuncDoc, bool) {
	if len(results) == 0 {
		return engine.FuncDoc{}, false
	}
	for _, d := range results {
		if d.Name == a.funcManualFunc {
			return d, true
		}
	}
	a.funcManualFunc = results[0].Name
	return results[0], true
}

// funcManualModal 渲染函数手册模态框：顶部搜索，左侧分组列表，右侧函数详情与用例。
func (a *App) funcManualModal(c *ui.Context, t *ui.Theme) {
	docs := engine.FuncDocs()
	results := filterFuncDocs(a.funcManualQuery)
	sel, hasSel := a.selectedFuncDoc(results)
	totalW, listW, detailW, scrollH := funcManualLayout(a.win)
	ui.Column(c).Width(totalW).Padding(18).Gap(10).Background(t.Surface).Radius(12).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Gap(2).Children(func() {
				ui.Text(c, "动态函数手册").FontSize(fs(18)).Bold()
				ui.Text(c, fmt.Sprintf("构造请求可用的生成函数，共 %d 个；点请求内容旁「✦ 函数」插入；参数含逗号时用单引号包住。", len(docs))).
					FontSize(fs(10)).TextColor(t.TextMuted)
			})
			ui.Spacer(c)
			if ui.Button(c, "关闭").Clicked() {
				a.showFuncManual = false
			}
		})
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.TextInput(c, &a.funcManualQuery).
				Placeholder("搜索函数名 / 用途 / 关键字，如 签名、手机号、日期、CSV").Grow(1).AutoFocus()
			ui.Text(c, fmt.Sprintf("匹配 %d / %d", len(results), len(docs))).
				FontSize(fs(10)).TextColor(t.TextMuted)
		})
		ui.Divider(c)
		ui.Row(c).Gap(12).Children(func() {
			ui.Scroll(c).Width(listW).Height(scrollH).Children(func() {
				a.funcManualList(c, t, results, listW-14)
			})
			ui.Box(c).Width(1).Height(scrollH).Background(t.Border.Mix(t.Surface, 0.2))
			ui.Scroll(c).Width(detailW).Height(scrollH).Children(func() {
				if !hasSel {
					ui.Text(c, "没有匹配的函数").FontSize(fs(13)).Bold()
					ui.Text(c, "换个关键字试试，例如「时间」「随机」「签名」「CSV」「手机号」；清空搜索框可回到全部函数。").
						FontSize(fs(11)).TextColor(t.TextMuted)
					return
				}
				a.funcManualDetail(c, t, sel)
			})
		})
	})
}

// funcManualList 渲染左侧函数列表：按分组显示，当前选中项高亮，点击切换。
func (a *App) funcManualList(c *ui.Context, t *ui.Theme, docs []engine.FuncDoc, rowW float32) {
	lastGroup := ""
	for _, d := range docs {
		d := d
		if d.Group != lastGroup {
			top := float32(2)
			if lastGroup != "" {
				top = 8
			}
			ui.Text(c, d.Group).FontSize(fs(10)).Bold().TextColor(t.TextMuted).Padding(top, 2, 2, 2)
			lastGroup = d.Group
		}
		selected := d.Name == a.funcManualFunc
		row := ui.ButtonBase(c.Key("funcmanual-"+d.Name)).Width(rowW).Padding(6, 8).Radius(6).
			AlignItems(ui.Center).Cursor(ui.CursorPointer)
		if selected {
			row.Background(t.Accent.Mix(t.Surface, 0.88))
		} else if row.Hovered() {
			row.Background(t.SurfaceHover)
		}
		row.Children(func() {
			ui.Column(c).Gap(1).Children(func() {
				nameColor := t.Text
				if selected {
					nameColor = t.Accent
				}
				ui.Text(c, "__"+d.Name).FontSize(fs(12)).Bold().TextColor(nameColor)
				ui.Text(c, d.Summary).FontSize(fs(9)).TextColor(t.TextMuted).SingleLine().Tooltip(d.Summary)
			})
		})
		if row.Clicked() {
			a.funcManualFunc = d.Name
		}
	}
}

// funcManualDetail 渲染右侧函数详情：标题与分组、一句话说明、语法、参数、用例与备注。
func (a *App) funcManualDetail(c *ui.Context, t *ui.Theme, d engine.FuncDoc) {
	ui.Column(c).Gap(8).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "${__"+d.Name+"}").FontSize(fs(17)).Bold()
			g := ui.Box(c).Padding(2, 6).Radius(4).Background(t.Accent.Mix(t.Surface, 0.86))
			g.Children(func() {
				ui.Text(c, d.Group).FontSize(fs(9)).TextColor(t.Accent)
			})
		})
		ui.Text(c, d.Summary).FontSize(fs(12)).TextColor(t.Text)
		ui.Box(c).Padding(8, 10).Radius(6).Background(t.SurfaceHover).Children(func() {
			ui.Text(c, d.Syntax).FontSize(fs(12))
		})
		if len(d.Args) > 0 {
			ui.Text(c, "参数").FontSize(fs(11)).Bold().TextColor(t.TextMuted)
			for _, arg := range d.Args {
				arg := arg
				ui.Row(c).Gap(8).AlignItems(ui.Start).Children(func() {
					ui.Text(c, arg.Name).FontSize(fs(11)).Bold().Width(92)
					ui.Text(c, arg.Desc).FontSize(fs(11)).TextColor(t.TextMuted).Grow(1)
				})
			}
		}
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "用例").FontSize(fs(11)).Bold().TextColor(t.TextMuted)
			if d.Live {
				ui.Text(c, "（结果仅示意：每次生成的值都不同）").FontSize(fs(9)).TextColor(t.TextMuted)
			}
		})
		for i, ex := range d.Use {
			i, ex := i, ex
			ui.Column(c).Gap(2).Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Text(c, ex.Expr).FontSize(fs(11))
					if ex.Note != "" {
						ui.Text(c, "· "+ex.Note).FontSize(fs(10)).TextColor(t.TextMuted)
					}
				})
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "→").FontSize(fs(10)).TextColor(t.TextMuted)
					ui.Text(c, truncateRunes(ex.Expect, 60)).FontSize(fs(11)).TextColor(t.Accent).
						Tooltip(ex.Expect)
					if d.Live {
						ui.Text(c, "（示意）").FontSize(fs(9)).TextColor(t.TextMuted)
					}
					ui.Spacer(c)
					copyBtn := ui.ButtonBase(c.Key(fmt.Sprintf("fmcopy-%s-%d", d.Name, i))).
						Width(50).Height(20).Padding(0, 6).Radius(4).Cursor(ui.CursorPointer).
						AlignItems(ui.Center).Tooltip("复制这条用例的写法")
					if copyBtn.Hovered() {
						copyBtn.Background(t.SurfaceHover)
					} else {
						copyBtn.Border(1, t.Border.Mix(t.Surface, 0.35))
					}
					copyBtn.Children(func() {
						ui.Row(c).Gap(3).AlignItems(ui.Center).Children(func() {
							ui.Icon(c, iconCopy).Size(11, 11).TextColor(t.TextMuted)
							ui.Text(c, "复制").FontSize(fs(9)).TextColor(t.TextMuted)
						})
					})
					if copyBtn.Clicked() {
						_ = mygo.Clipboard.Write(transfer.New(transfer.NewItem(
							transfer.Bytes(transfer.Text, []byte(ex.Expr)),
						)))
						a.log("已复制函数写法：" + ex.Expr)
					}
				})
			})
		}
		if d.Notes != "" {
			ui.Text(c, "说明").FontSize(fs(11)).Bold().TextColor(t.TextMuted)
			ui.Text(c, d.Notes).FontSize(fs(11)).TextColor(t.TextMuted)
		}
	})
}

// funcManualLayout 计算手册弹窗与分栏尺寸：默认 900 宽；窗口较小时按可用区域收缩，
// 同时收窄左栏、压缩滚动高度，避免弹窗超出窗口被裁切（与响应式工具栏同一出发点）。
func funcManualLayout(win *mygo.Window) (totalW, listW, detailW, scrollH float32) {
	totalW, listW, scrollH = 900, 250, 430
	if win != nil {
		if cw, ch := win.ContentSize(); cw > 0 && ch > 0 {
			if maxW := float32(cw) - 32; maxW < totalW {
				totalW = maxW
			}
			if maxH := float32(ch) - 90; maxH < scrollH+170 {
				scrollH = maxH - 170
			}
		}
	}
	if totalW < 440 {
		totalW = 440
	}
	if scrollH < 160 {
		scrollH = 160
	}
	switch {
	case totalW < 600:
		listW = 160
	case totalW < 700:
		listW = 190
	}
	detailW = totalW - 36 - listW - 25
	if detailW < 200 {
		detailW = 200
	}
	return
}
