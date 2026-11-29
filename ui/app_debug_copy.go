package ui

import (
	"os"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
)

// responseExportText 按当前响应标签生成用于「复制 / 保存」的文本与标签。
// 复制与保存共用此逻辑，保证两者拿到的内容与界面所见完全一致。
// 返回 (text, label, errMsg)；errMsg 非空表示生成失败。
func (a *App) responseExportText() (text, label string, errMsg string) {
	res := a.debugResult
	if res == nil {
		return "", "", ""
	}
	switch a.debugView {
	case 1: // Headers
		label = "响应头"
		var b strings.Builder
		for _, kv := range res.Headers {
			b.WriteString(kv.Key)
			b.WriteString(": ")
			b.WriteString(kv.Value)
			b.WriteByte('\n')
		}
		text = strings.TrimRight(b.String(), "\n")
	case 2: // Cookies
		label = "Cookie"
		var b strings.Builder
		for _, kv := range res.Cookies {
			b.WriteString(kv.Key)
			b.WriteString(" = ")
			b.WriteString(kv.Value)
			b.WriteByte('\n')
		}
		text = strings.TrimRight(b.String(), "\n")
	default: // Body：当前展示文本，与界面所见一致（原始/格式化/Hex + 过滤）
		label = "响应体"
		text, errMsg = a.responseBodyText(res)
	}
	return text, label, errMsg
}

// copyDebugResponse 按当前响应标签复制对应内容到剪贴板。
func (a *App) copyDebugResponse() {
	text, label, errMsg := a.responseExportText()
	if errMsg != "" {
		a.log("复制失败：" + errMsg)
		return
	}
	if text == "" {
		a.log(label + "为空，无可复制内容")
		return
	}
	_ = mygo.Clipboard.Write(transfer.New(transfer.NewItem(
		transfer.Bytes(transfer.Text, []byte(text)),
	)))
	a.log(label + "已复制到剪贴板（" + itoa(len([]rune(text))) + " 字）")
}

// responseSaveDefaultName 根据当前标签给出建议保存文件名。
func (a *App) responseSaveDefaultName() string {
	switch a.debugView {
	case 1:
		return "response-headers.txt"
	case 2:
		return "response-cookies.txt"
	default:
		return "response-body.txt"
	}
}

// responseSaveFilters 按内容类型给出文件类型过滤器，默认名带合适扩展名。
func (a *App) responseSaveFilters() ([]mygo.FileFilter, string) {
	if a.debugView == 0 && a.respBodyMode != 2 {
		// Body 文本：优先按扩展名猜测（json/xml/html），兜底 txt。
		ext := ".txt"
		if a.debugResult != nil {
			if guess := guessExtFromBody(a.debugResult.Body); guess != "" {
				ext = guess
			}
		}
		name := "response-body" + ext
		return []mygo.FileFilter{
			{Name: "文本文件 (*.txt *.json *.xml *.html)", Extensions: []string{"txt", "json", "xml", "html"}},
			{Name: "所有文件", Extensions: []string{"*"}},
		}, name
	}
	return []mygo.FileFilter{
		{Name: "文本文件 (*.txt)", Extensions: []string{"txt"}},
		{Name: "所有文件", Extensions: []string{"*"}},
	}, a.responseSaveDefaultName()
}

// pickResponseSaveFile 弹出「保存响应」对话框，选中路径后回调切回主线程执行。
// 对话框在后台 goroutine 打开，符合 mygo 线程约束。
func (a *App) pickResponseSaveFile(onPicked func(string)) {
	filters, defName := a.responseSaveFilters()
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       "保存响应内容",
			DefaultPath: defName,
			ButtonLabel: "保存",
			Filters:     filters,
		})
		if err != nil || path == "" {
			return
		}
		mygo.RunOnMain(func() {
			if onPicked != nil {
				onPicked(path)
			}
		})
	}()
}

// saveDebugResponse 把当前响应内容保存到用户选择的文件。
// 弹对话框在 pickResponseSaveFile 内异步完成，选完路径后回到主线程写文件。
func (a *App) saveDebugResponse() {
	text, label, errMsg := a.responseExportText()
	if errMsg != "" {
		a.log("保存失败：" + errMsg)
		return
	}
	if text == "" {
		a.log(label + "为空，无可保存内容")
		return
	}
	// 先快照当前文本与标签，避免异步回调时界面状态已变化。
	snapText := text
	snapLabel := label
	a.pickResponseSaveFile(func(path string) {
		if err := writeResponseFile(path, snapText); err != nil {
			a.log("保存失败：" + err.Error())
			return
		}
		a.log(snapLabel + "已保存到 " + path + "（" + itoa(len([]rune(snapText))) + " 字）")
	})
}

// writeResponseFile 把响应文本写入指定路径（UTF-8，0644）。
// 独立成纯函数便于单测直接验证落盘内容，不依赖系统对话框。
func writeResponseFile(path, text string) error {
	return os.WriteFile(path, []byte(text), 0644)
}

// guessExtFromBody 依据响应体首段内容猜测文件扩展名（含点），无法识别返回空。
func guessExtFromBody(body string) string {
	s := strings.TrimSpace(body)
	if s == "" {
		return ""
	}
	switch s[0] {
	case '{', '[':
		return ".json"
	case '<':
		low := strings.ToLower(s)
		if strings.Contains(low, "<html") {
			return ".html"
		}
		return ".xml"
	}
	return ""
}
