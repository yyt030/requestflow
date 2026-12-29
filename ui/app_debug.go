package ui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

// jsonPathPlaceholder 短占位确保在 240px 输入框内完整可见，保留「原文本不变」关键说明。
const jsonPathPlaceholder = "如 data.id（原文本不变）"

// debugPanel 接口调试面板：上半请求配置，下半响应展示。
func (a *App) debugPanel(c *ui.Context, t *ui.Theme) {
	ui.SplitVerticalPercent(c, &a.splitDebug, func() {
		a.debugRequestArea(c, t)
	}, func() {
		a.debugResponseArea(c, t)
	}).Fill()
}

// debugRequestArea Postman 风格请求构建区：请求行(方法徽章+URL+Send) + 配置子标签。

// debugRequestArea Postman 风格请求构建区：请求行(方法徽章+URL+Send) + 配置子标签。
func (a *App) debugRequestArea(c *ui.Context, t *ui.Theme) {
	ui.Column(c).Fill().Children(func() {
		ui.Column(c).Gap(8).Padding(10, 12, 6, 12).Children(func() {
			// 标题行。
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "接口调试").FontSize(fs(13)).Bold()
				ui.Text(c, "单独发送请求并查看响应").FontSize(fs(10)).TextColor(t.TextMuted)
				ui.Spacer(c)
				if a.debugResult != nil && a.debugResult.Curl != "" {
					if iconTextButton(c, t, "importcurl", iconImport, "导入此 cURL", "把当前请求作为 cURL 导入", false, false).Clicked() {
						a.importText = a.debugResult.Curl
						a.showImport = true
						a.mainTab = 0
					}
				}
			})
			// 请求行：方法色标 + 方法选择 + URL + 醒目 Send（Postman 标志性布局）。
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				method := a.debugMethod
				if method == "" {
					method = "GET"
				}
				ui.Box(c).Width(6).Height(30).Radius(3).Background(methodColor(method))
				ui.Select(c, &a.debugMethod, []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD"}).Width(96)
				urlInput := ui.TextInput(c, &a.debugURL).Placeholder("{{baseUrl}}/path 或完整 URL").Grow(1).Height(30)
				anchor, caret := urlInput.TextAnchorCaret()
				a.captureCaret("dbg.url", anchor, caret)
				a.funcInsertButton(c, t, "dbg.url", &a.debugURL, false, nil)
				if iconTextButton(c, t, "send", iconPlay, "发送", "发送当前请求（{{变量}} 与动态函数每次发送重新生成）", true, a.debugSending).Clicked() {
					a.doDebugSend()
				}
			})
			// 超时与证书：收起为一行小字，默认不占视觉重心。
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "超时(秒)").FontSize(fs(10)).TextColor(t.TextMuted)
				ui.TextInput(c, &a.debugTimeout).Width(60)
				ui.Checkbox(c, &a.debugInsecure, "跳过 TLS 校验")
				// 用过 ${__CSVRead}/${__Counter} 后提供重置入口：单步调试连续发送依次取下一行/递增。
				if a.debugCSV != nil && a.debugCSV.Used() {
					ui.Spacer(c)
					if ui.Button(c, "重置动态游标").FontSize(fs(10)).Padding(2, 6).Radius(4).
						Tooltip("调试时每次发送都会重新生成报文内容：${__CSVRead} 依次取下一行、${__Counter} 递增；点击后下次发送回到首行/起始值（场景运行不受影响）").Clicked() {
						a.resetDebugCSV()
					}
				}
			})
		})
		// 配置子标签（Postman：Params / Headers / Body / Authorization）。
		// 相对最近载入内容改过的标签，名字后带绿色圆点，便于定位改动。
		ui.Row(c).Padding(0, 12).AlignItems(ui.Center).Children(func() {
			dirtyCount := a.debugTabBarWithDots(c, t)
			ui.Spacer(c)
			if dirtyCount > 0 {
				ui.Text(c, "已修改").FontSize(fs(10)).TextColor(t.Success)
			}
			ui.Text(c, "支持 {{变量}}").FontSize(fs(10)).TextColor(t.TextMuted)
		})
		ui.Divider(c)
		ui.Scroll(c).Grow(1).Padding(10, 12, 8, 12).Children(func() {
			vars := collectVarNames(a.scenario)
			switch a.debugReqTab {
			case 0: // Params
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "查询参数 Query").FontSize(fs(12)).Bold()
					ui.Spacer(c)
					a.varInsertButton(c, t, &a.debugQuery, vars)
					a.funcInsertButton(c, t, "dbg.query", &a.debugQuery, true, nil)
				})
				fieldHint(c, t, "查询参数，每行 key: value；发送时拼接到 URL。")
				_, anchor, caret := resizableTextAreaCaret(c, t, &a.debugQuery, &a.queryHeight, "page: 1", 40, 600)
				a.captureCaret("dbg.query", anchor, caret)
			case 1: // Headers
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "请求头 Headers").FontSize(fs(12)).Bold()
					ui.Spacer(c)
					a.varInsertButton(c, t, &a.debugHeaders, vars)
					a.funcInsertButton(c, t, "dbg.headers", &a.debugHeaders, true, nil)
				})
				fieldHint(c, t, "请求头，每行 key: value；可直接粘贴 Chrome 复制的请求头。")
				_, anchor, caret := resizableTextAreaCaret(c, t, &a.debugHeaders, &a.headersHeight, "Authorization: Bearer {{token}}", 40, 600)
				a.captureCaret("dbg.headers", anchor, caret)
			case 2: // Body
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "请求体 Body").FontSize(fs(12)).Bold()
					ui.Spacer(c)
					a.varInsertButton(c, t, &a.debugBody, vars)
					a.funcInsertButton(c, t, "dbg.body", &a.debugBody, false, nil)
				})
				a.bodyEditor(c, t, "dbg.body", &a.debugBodyType, &a.debugBody, &a.debugFormData,
					&a.debugGQLQuery, &a.debugGQLVars, &a.bodyHeight, &a.gqlVarsHeight, `{"key": "{{value}}"}`, &a.debugBodyFmtMsg,
					&a.debugBodyFrom, &a.debugBodyFile, a.pickSendFile)
			case 3: // Authorization
				authEditor(c, t, &a.debugAuthType, &a.debugAuthToken, &a.debugUser, &a.debugPass,
					&a.debugKeyName, &a.debugKeyValue, &a.debugKeyIn,
					&a.debugTokenURL, &a.debugClientID, &a.debugClientSecret, &a.debugScope, &a.debugGrantType)
			}
		})
	})
}

// debugResponseArea Postman 风格响应区：状态/耗时/大小概览 + 分段标签。

// debugResponseArea Postman 风格响应区：状态/耗时/大小概览 + 分段标签。
func (a *App) debugResponseArea(c *ui.Context, t *ui.Theme) {
	ui.Column(c).Fill().Children(func() {
		// 响应概览行：分段标签 + 状态码/耗时/大小 + 过滤框 + 复制，全部同一行。
		// 固定高度，避免切换子标签时内容区高度跳变。
		ui.Row(c).Padding(2, 12).Gap(10).AlignItems(ui.Center).Height(40).Children(func() {
			// 标签页风格：选中项高亮文字 + 底部指示线，与 Postman 响应区一致。
			ui.Tabs(c, &a.debugView, "Body", "Headers", "Cookies", "Test", "代码", "耗时")
			ui.Box(c).Width(1).Height(18).Background(t.Border.Mix(t.Surface, 0.2))
			if a.debugResult != nil && a.debugResult.OK {
				statusColor := t.Success
				if a.debugResult.StatusCode >= 400 {
					statusColor = t.Danger
				}
				ui.Badge(c, fmt.Sprintf("%d %s", a.debugResult.StatusCode, a.debugResult.StatusText)).TextColor(statusColor)
				ui.Text(c, fmt.Sprintf("%d ms", a.debugResult.DurationMS)).FontSize(fs(11)).TextColor(t.TextMuted)
				ui.Text(c, fmt.Sprintf("%d B", a.debugResult.Size)).FontSize(fs(11)).TextColor(t.TextMuted)
			}
			ui.Spacer(c)
			// 过滤输入框：对当前视图内容按行过滤；提示用户单行原文需切格式化。
			ui.SearchField(c, &a.respFilter).Placeholder("过滤响应…").Width(160).
				Tooltip("按行过滤：保留含关键字的行。原始模式 JSON 常为单行，切到「格式化」可逐行筛选")
			if a.debugResult != nil && a.debugResult.OK && a.debugView <= 2 {
				if iconTextButton(c, t, "copyresp", iconCopy, "复制", "复制当前标签内容", false, false).Clicked() {
					a.copyDebugResponse()
				}
				if iconTextButton(c, t, "saveresp", iconSave, "保存", "把当前响应内容保存到选择的文件", false, false).Clicked() {
					a.saveDebugResponse()
				}
			}
			if a.debugSending {
				ui.Text(c, "发送中…").FontSize(fs(11)).TextColor(t.Accent)
			}
		})
		ui.Divider(c)
		// 工具行固定占位：所有子标签都渲染同一高度，避免 Body/Headers 切换时
		// 内容区高度跳变。Body 时放原始/格式化/Hex + JSONPath，其它标签放提示。
		ui.Row(c).Padding(2, 12).Height(34).Gap(8).AlignItems(ui.Center).Children(func() {
			if a.debugView == 0 {
				ui.Tabs(c, &a.respBodyMode, "原始", "格式化", "Hex")
				if a.respBodyMode != 2 {
					ui.Box(c).Width(1).Height(14).Background(t.Border.Mix(t.Surface, 0.2)).Margin(0, 0, 0, 4)
					ui.Text(c, "JSONPath").FontSize(fs(10)).TextColor(t.TextMuted)
					ui.TextInput(c, &a.respJSONPath).Placeholder(jsonPathPlaceholder).
						Tooltip("输入 JSONPath 表达式，右侧实时显示提取结果；响应原文本不会被修改").Width(240)
				} else {
					ui.Text(c, "十六进制转储：偏移 | 字节(16/行) | ASCII；不可打印字节显示为 .").FontSize(fs(10)).TextColor(t.TextMuted)
				}
			} else {
				ui.Text(c, "提示：切回 Body 可使用 原始 / 格式化 / Hex 与 JSONPath 分屏对照").FontSize(fs(10)).TextColor(t.TextMuted)
			}
		})
		// JSONPath 分屏需要独立的宽度测量，不能嵌在 Scroll 内部（否则左右栏宽度失衡）。
		// 因此：Body + 有路径时直接用 Split（两栏各自 Scroll），其余情况用单一 Scroll。
		path := strings.TrimSpace(a.respJSONPath)
		splitMode := a.debugView == 0 && path != "" && a.respBodyMode != 2 &&
			!a.debugSending && a.debugResult != nil && a.debugResult.OK
		if splitMode {
			a.bodyJSONPathSplit(c, t, a.debugResult)
			return
		}
		ui.Scroll(c).Grow(1).Padding(10, 12, 20, 12).Children(func() {
			a.responseContent(c, t)
		})
	})
}

// responseContent 在单一 Scroll 内按当前子标签分发响应内容。
func (a *App) responseContent(c *ui.Context, t *ui.Theme) {
	if a.debugView == 4 {
		a.codeSnippetView(c, t)
		return
	}
	if a.debugView == 3 {
		a.testResultView(c, t)
		return
	}
	if a.debugView == 5 {
		if a.debugResult == nil || !a.debugResult.OK {
			ui.Text(c, "发送一次 HTTP 请求后查看分段耗时。").FontSize(fs(11)).TextColor(t.TextMuted)
			return
		}
		a.debugTimingView(c, t, a.debugResult)
		return
	}
	if a.debugSending || a.debugResult == nil {
		ui.Column(c).Fill().Center().Gap(6).Children(func() {
			ui.Icon(c, iconSend).Size(24, 24).TextColor(t.TextMuted)
			ui.Text(c, "配置好请求后点击【发送】，响应将显示在这里。").FontSize(fs(11)).TextColor(t.TextMuted)
		})
		return
	}
	res := a.debugResult
	if !res.OK {
		ui.Text(c, "错误: "+res.Err).FontSize(fs(11)).TextColor(t.Danger)
		return
	}
	a.responseBodyView(c, t, res)
}

// testResultView 测试结果视图：展示最近响应的断言摘要。
func (a *App) testResultView(c *ui.Context, t *ui.Theme) {
	if a.debugResult == nil {
		ui.Text(c, "发送一次请求后查看测试结果。").FontSize(fs(11)).TextColor(t.TextMuted)
		return
	}
	res := a.debugResult
	ui.Text(c, "测试结果").FontSize(fs(12)).Bold()
	ui.Box(c).Height(6)
	pass := res.OK && res.StatusCode > 0 && res.StatusCode < 400
	if pass {
		ui.Text(c, "✓ 状态断言通过：HTTP "+fmt.Sprintf("%d", res.StatusCode)).FontSize(fs(11)).TextColor(t.Success)
	} else {
		ui.Text(c, "✗ 状态断言未通过："+fmt.Sprintf("%d", res.StatusCode)).FontSize(fs(11)).TextColor(t.Danger)
	}
	ui.Box(c).Height(6)
	fieldHint(c, t, "断言规则在请求的「断言」标签配置；运行结果视图可查看完整断言明细。")
}

// codeSnippetView 代码生成面板：把当前请求转成 Python/Go/JS/cURL 代码片段。

// codeSnippetView 代码生成面板：把当前请求转成 Python/Go/JS/cURL 代码片段。
func (a *App) codeSnippetView(c *ui.Context, t *ui.Theme) {
	ui.Column(c).Gap(8).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "代码生成").FontSize(fs(12)).Bold()
			langs := []string{"python", "go", "javascript", "curl"}
			lang := a.snippetLang
			if ui.Select(c, &lang, langs).Label("语言").Width(150).Changed() {
				a.snippetLang = lang
			}
			ui.Spacer(c)
			if iconTextButton(c, t, "copycode", iconCopy, "复制代码", "复制生成的代码片段", false, false).Clicked() {
				if a.snippetText != "" {
					_ = mygo.Clipboard.Write(transfer.New(transfer.NewItem(
						transfer.Bytes(transfer.Text, []byte(a.snippetText)),
					)))
					a.log("代码片段已复制到剪贴板")
				}
			}
		})
		fieldHint(c, t, "基于最近一次调试的请求（已解析 {{变量}}）生成；先发送一次即可得到对应代码。")
		if a.debugResult == nil || len(a.debugResult.Snippets) == 0 {
			ui.Column(c).Fill().Center().Gap(6).Children(func() {
				ui.Text(c, "先点击【发送】，再切换到此标签查看生成的代码。").FontSize(fs(11)).TextColor(t.TextMuted)
			})
			return
		}
		code := a.debugResult.Snippets[a.snippetLang]
		a.snippetText = code
		resizableTextArea(c, t, &a.snippetText, &a.importHeight, "", 120, 800)
	})
}

// doDebugSend 异步发送调试请求，避免阻塞 UI 线程。
