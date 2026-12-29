package ui

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo"

	"requestflow/engine"
	"requestflow/history"
	"requestflow/logger"
	"requestflow/model"
)

// baseDirOf 返回场景文件所在目录，供 ${__CSVRead} 解析相对路径。
func baseDirOf(path string) string {
	if path == "" {
		return ""
	}
	return filepath.Dir(path)
}

// relativeURLHint 检查渲染后的 URL 是否为相对路径（以 / 开头且非 //host）。
// 相对路径不会被自动拼接 baseUrl，返回可操作的修复提示；非相对路径返回空串。
func relativeURLHint(rawURL string, vars map[string]string) string {
	// 含动态函数时不做预渲染（避免 ${__CSVRead} 被提前消耗一行），交由发送流程处理。
	if strings.Contains(rawURL, "${__") {
		return ""
	}
	rendered := engine.NewContext(vars).Render(rawURL)
	if !strings.HasPrefix(rendered, "/") || strings.HasPrefix(rendered, "//") {
		return ""
	}
	base := strings.TrimSpace(vars["baseUrl"])
	tip := "相对路径不会自动拼接 baseUrl"
	if base == "" {
		tip = "未配置 baseUrl：请在右侧「辅助面板 → 全局变量」添加 baseUrl（如 http://127.0.0.1:8080）"
	} else {
		tip += "（当前 baseUrl=" + base + "）"
	}
	return tip + "；请把 URL 写为 {{baseUrl}}" + rendered + "，或填完整地址（https://...）。"
}

// doDebugSend 异步发送调试请求，避免阻塞 UI 线程。
func (a *App) doDebugSend() {
	url := strings.TrimSpace(a.debugURL)
	if url == "" {
		a.debugResult = &engine.DebugResult{OK: false, Err: "URL 不能为空"}
		return
	}
	timeout, _ := strconv.Atoi(strings.TrimSpace(a.debugTimeout))
	vars := map[string]string{"baseUrl": a.scenario.BaseURL}
	for k, v := range a.scenario.Variables {
		vars[k] = v
	}
	// 相对路径不会自动拼接 baseUrl，否则底层 url.Error 会显示难懂的
	// unsupported protocol scheme ""。给出明确的写法引导。
	if hint := relativeURLHint(url, vars); hint != "" {
		a.debugResult = &engine.DebugResult{OK: false, Err: hint}
		return
	}
	req := engine.DebugRequest{
		Method:           a.debugMethod,
		URL:              a.debugURL,
		Headers:          stringToMap(a.debugHeaders, ":"),
		Query:            stringToMap(a.debugQuery, ":"),
		Body:             a.debugBody,
		BodyFrom:         a.debugBodyFrom,
		BodyFile:         a.debugBodyFile,
		BodyType:         a.debugBodyType,
		FormData:         a.debugFormData,
		GraphQLQuery:     a.debugGQLQuery,
		GraphQLVariables: a.debugGQLVars,
		AuthType:         a.debugAuthType,
		AuthToken:        a.debugAuthToken,
		AuthUser:         a.debugUser,
		AuthPass:         a.debugPass,
		AuthKeyName:      a.debugKeyName,
		AuthKeyValue:     a.debugKeyValue,
		AuthKeyIn:        a.debugKeyIn,
		AuthTokenURL:     a.debugTokenURL,
		AuthClientID:     a.debugClientID,
		AuthClientSecret: a.debugClientSecret,
		AuthScope:        a.debugScope,
		AuthGrantType:    a.debugGrantType,
		TimeoutSec:       timeout,
		InsecureTLS:      a.debugInsecure,
		BaseDir:          baseDirOf(a.filePath),
	}
	// 每次点击发送都重新渲染报文：时间/随机取新值；CSV 通过共享进度依次取下一行。
	if a.debugCSV == nil {
		a.debugCSV = engine.NewCSVProgress()
	}
	req.CSVProgress = a.debugCSV
	a.debugSending = true
	a.debugResult = nil
	go func() {
		res := engine.Debug(req, vars)
		// 记录历史（含请求快照），写文件失败仅在日志提示，不影响调试结果。
		histEntry := history.Entry{
			Method: res.Method, URL: res.URL, Status: res.StatusCode,
			DurationMS: res.DurationMS, Error: res.Err, Source: "debug",
			Headers: req.Headers, BodyType: req.BodyType, Body: req.Body,
		}
		if err := history.Append(histEntry); err != nil {
			logger.Printf("记录请求历史失败: %v", err)
		}
		mygo.RunOnMain(func() {
			a.debugSending = false
			a.debugResult = res
			if res.OK {
				a.log(fmt.Sprintf("[调试] %s %s → %d (%d ms)", res.Method, previewURL(res.URL), res.StatusCode, res.DurationMS))
			} else {
				a.log("[调试] 失败: " + res.Err)
			}
		})
	}()
}

// debugSendCurrent 发送当前编辑器中的请求：先同步步骤的最新字段再发送，
// 保证 Ctrl+Enter 与点击「发送」一致——每次都用当前配置重新渲染、重新生成报文内容。
func (a *App) debugSendCurrent() {
	if a.selectedStep >= 0 && a.selectedStep < len(a.scenario.Steps) {
		if step := &a.scenario.Steps[a.selectedStep]; step.Type == model.StepRequest {
			a.debugStep(step)
			return
		}
	}
	a.doDebugSend()
}

// resetDebugCSV 清空单步调试的 CSV 行游标与计数器，使下次发送回到首行/起始值。
// 场景运行时每次运行都会新建上下文，不受此进度影响。
func (a *App) resetDebugCSV() {
	if a.debugCSV != nil {
		a.debugCSV.Reset()
	}
}

// syncStepToDebug 把 request 步骤的请求配置同步为一次发送的快照。
// 合并后 step 是请求配置的唯一数据源：编辑在步骤里完成，发送前用它刷新 debug 快照，
// 不再维护一份独立的、可编辑的调试配置——从根本上消除"编排/调试割裂"。
func (a *App) syncStepToDebug(step *model.Step) {
	if step == nil {
		return
	}
	// 步骤内联字段即请求真相源，直接同步到调试快照。
	a.debugMethod = step.Method
	if a.debugMethod == "" {
		a.debugMethod = "GET"
	}
	a.debugURL = step.URL
	a.debugHeaders = mapToColonString(step.Headers)
	a.debugQuery = mapToColonString(step.Query)
	a.debugBody = step.Body
	a.debugBodyFrom = step.BodyFrom
	a.debugBodyFile = step.BodyFile
	a.debugBodyType = step.BodyType
	if a.debugBodyType == "" {
		a.debugBodyType = "raw"
	}
	a.debugFormData = append([]model.FormField(nil), step.FormData...)
	a.debugGQLQuery = step.GraphQLQuery
	a.debugGQLVars = step.GraphQLVariables
	a.debugAuthType = step.AuthType
	if a.debugAuthType == "" {
		a.debugAuthType = "none"
	}
	a.debugAuthToken = step.AuthToken
	a.debugUser = step.AuthUser
	a.debugPass = step.AuthPass
	a.debugKeyName = step.AuthKeyName
	a.debugKeyValue = step.AuthKeyValue
	a.debugKeyIn = step.AuthKeyIn
	if a.debugKeyIn == "" {
		a.debugKeyIn = "header"
	}
	a.debugTokenURL = step.AuthTokenURL
	a.debugClientID = step.AuthClientID
	a.debugClientSecret = step.AuthClientSecret
	a.debugScope = step.AuthScope
	a.debugGrantType = step.AuthGrantType
	if a.debugGrantType == "" {
		a.debugGrantType = "client_credentials"
	}
	a.debugTimeout = "30"
	a.debugView = 0
}

// loadStepToDebug 兼容旧入口：同步步骤配置为调试快照并清空上次响应，用于双击步骤后查看/发送。
// 不再跳转主标签——编排界面内已内嵌响应区。
func (a *App) loadStepToDebug(step *model.Step) {
	a.syncStepToDebug(step)
	a.debugResult = nil
	a.refreshDebugTabBaseline()
}

// debugStep 把某个 request 步骤载入调试面板并立即发送。

// debugStep 把某个 request 步骤载入调试面板并立即发送。
func (a *App) debugStep(step *model.Step) {
	a.loadStepToDebug(step)
	a.doDebugSend()
}

// importPanel 展示 cURL 粘贴与解析界面。
