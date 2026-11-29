package ui

import (
	"github.com/egoist/mygo"
)

// pickSendFile 弹出文件选择对话框，选中后用 onPicked 回填目标字段。
// 用于 HTTP 请求体 / TCP 发送内容的「从文件读取」来源。
// 对话框在后台 goroutine 打开，回调切回主线程执行，符合 mygo 线程约束。
func (a *App) pickSendFile(onPicked func(string)) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title: "选择要发送的文件",
			Filters: []mygo.FileFilter{
				{Name: "所有文件", Extensions: []string{"*"}},
			},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		p := paths[0]
		mygo.RunOnMain(func() {
			if onPicked != nil {
				onPicked(p)
			}
		})
	}()
}
