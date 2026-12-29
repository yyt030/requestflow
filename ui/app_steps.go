package ui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"requestflow/model"
)

// 步骤列表与编排逻辑已全部并入左侧资源管理器（sceneStepRow / sceneTreeFolder）。
// 主区只保留步骤编辑器（editor），不再单独渲染步骤列表。

func (a *App) stepLabel(s model.Step) string {
	icon := map[model.StepType]string{
		model.StepRequest: "⇄", model.StepTCP: "TCP", model.StepLoop: "↻", model.StepBranch: "分", model.StepSwitch: "选",
		model.StepParallel: "扇出", model.StepMerge: "扇入", model.StepProcess: "⚙",
		model.StepScript: "JS", model.StepAssert: "✓", model.StepExport: "⇩",
	}[s.Type]
	name := s.Name
	if name == "" {
		name = string(s.Type)
	}
	return fmt.Sprintf("%s  %s", icon, name)
}

// ---------- 中间：步骤编辑器 ----------

// ---------- 中间：步骤编辑器 ----------
func (a *App) editor(c *ui.Context, t *ui.Theme) {
	// cURL / API 定义导入模式：覆盖编辑器区域
	if a.showImport {
		a.importPanel(c, t)
		return
	}
	// 请求历史模式
	if a.showHistory {
		a.historyPanel(c, t)
		return
	}
	ui.Column(c).Fill().Children(func() {
		if a.selectedStep < 0 || a.selectedStep >= len(a.scenario.Steps) {
			a.editorEmpty(c, t)
			return
		}
		step := &a.scenario.Steps[a.selectedStep]

		// 顶部固定区（Postman 风格）：
		// ① 元信息行：步骤名（双击编辑）+ 类型徽标 + 运行开关；
		// ② 请求行（仅 HTTP 步骤）：Method 下拉 + URL + 变量插入 + 发送按钮，常驻、不随子标签切换。
		isReq := step.Type == model.StepRequest
		// 步骤内联字段即请求真相源：直接编辑、直接发送。
		ui.Column(c).Gap(8).Padding(10, 14, 8, 14).Children(func() {
			// ① 元信息行
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				// 编辑态按 Escape 取消，不改步骤名（Enter 提交由 TextInput.Submitted 处理）。
				if a.stepNameEditing && c.Shortcut(0, ui.KeyEscape) {
					a.cancelStepNameEdit()
				}
				if a.stepNameEditing {
					// 编辑态：短输入框 + 确认/取消。
					ti := ui.TextInput(c, &a.stepNameBuf).Width(180).FontSize(fs(13)).Bold()
					if ti.Submitted() {
						a.commitStepName(step)
					}
				} else {
					// 显示态：名称文本（双击进入编辑），留空时给占位提示。
					name := step.Name
					if name == "" {
						name = "未命名步骤"
					}
					nt := ui.Text(c, name).FontSize(fs(13)).Bold().SingleLine()
					if step.Name == "" {
						nt.TextColor(t.TextMuted)
					}
					nt.Tooltip("双击重命名步骤")
					if nt.DoubleClicked() {
						a.beginStepNameEdit(step)
					}
				}
				// 类型徽标放在名称之后。
				ui.Box(c).Width(46).Height(19).Radius(5).Background(t.Accent.Mix(t.Surface, 0.86)).Center().Children(func() {
					ui.Text(c, string(step.Type)).FontSize(fs(9)).Bold().TextColor(t.Accent).SingleLine()
				})
				if a.stepNameEditing {
					if treeIconButton(c, t, "namecommit", iconCheck, "保存名称", t.Success, 26).Clicked() {
						a.commitStepName(step)
					}
					if treeIconButton(c, t, "namecancel", iconClose, "取消 (Esc)", t.TextMuted, 26).Clicked() {
						a.cancelStepNameEdit()
					}
				}
				ui.Spacer(c)
				ui.Checkbox(c, &step.Enabled, "启用")
				ui.Checkbox(c, &step.ContinueOnFail, "失败后继续")
			})

			// ② 请求行：统一直接编辑 Method + URL + 变量 + 发送（Postman 风格）。
			//    请求字段内联在步骤中，直接维护、直接发送。
			if isReq {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE"}
					method := step.Method
					if method == "" {
						method = "GET"
					}
					if ui.Select(c, &method, methods).Width(100).Changed() {
						step.Method = method
					}
					urlInput := ui.TextInput(c, &step.URL).Placeholder("{{baseUrl}}/path 或完整 URL").Grow(1)
					anchor, caret := urlInput.TextAnchorCaret()
					a.captureCaret("req.url", anchor, caret)
					a.varInsertButton(c, t, &step.URL, collectVarNames(a.scenario))
					a.funcInsertButton(c, t, "req.url", &step.URL, false, nil)
					_, _, _, sendKey, _ := shortcutHints()
					if iconTextButton(c, t, "stepsend", iconPlay, "发送", "用当前步骤配置发送请求，响应显示在下方（"+sendKey+"）", true, a.debugSending).Clicked() {
						a.debugStep(step)
					}
				})
			}
		})

		// 配置子标签：请求步骤在此直接编辑全部字段（含 Params/Headers/Body/Auth）。
		tabs := stepTabNames(step)
		tab := a.clampTabTo(tabs)
		hideHints, tightTabs := a.editorCompactFlags()
		ui.Row(c).Padding(0, 14).AlignItems(ui.Center).Children(func() {
			dirtyCount := a.tabBarWithNames(c, t, step, tabs, tightTabs)
			if hideHints {
				return
			}
			ui.Spacer(c)
			if dirtyCount > 0 {
				ui.Text(c, "调试区已修改").FontSize(fs(10)).TextColor(t.Success).
					Tooltip("当前步骤相对上次保存/确认有改动，绿色圆点标出对应标签")
				if ui.Button(c, "确认修改").FontSize(fs(10)).Padding(2, 6).Radius(4).
					Tooltip("确认当前步骤的改动并清除绿色圆点标记（不影响其它步骤）").Clicked() {
					a.confirmStepDirty(step)
				}
			}
			if isReq {
				if dirtyCount > 0 {
					// 两段提示之间留间距，避免连成「已修改支持 {{变量}}」病句。
					ui.Box(c).Width(12).Height(1)
				}
				// 用过 ${__CSVRead}/${__Counter} 后提供重置入口：调试发送每次重新生成报文，CSV 依次取下一行、序号递增。
				if a.debugCSV != nil && a.debugCSV.Used() {
					if ui.Button(c, "重置动态游标").FontSize(fs(10)).Padding(2, 6).Radius(4).
						Tooltip("调试时每次发送都会重新生成报文内容：${__CSVRead} 依次取下一行、${__Counter} 递增；点击后下次发送回到首行/起始值（场景运行不受影响）").Clicked() {
						a.resetDebugCSV()
					}
					ui.Box(c).Width(12).Height(1)
				}
				ui.Text(c, "支持 {{变量}} 与 ${__函数} · 下方为调试响应").FontSize(fs(10)).TextColor(t.TextMuted)
			}
		})
		ui.Divider(c)

		// 内容区：request 步骤用「配置 / 响应」上下分屏，编排中即可直接调试；
		// 其余步骤保持单一滚动配置区。底部加大留白，避免末行被状态栏截断。
		if isReq {
			ui.SplitVerticalPercent(c, &a.splitEditorResp, func() {
				ui.Scroll(c).Grow(1).Padding(12, 14, 24, 14).Gap(10).Children(func() {
					a.stepTabView(c, t, step, tabs[tab])
				})
			}, func() {
				a.editorResponseArea(c, t)
			}).Fill()
		} else {
			ui.Scroll(c).Grow(1).Padding(12, 14, 40, 14).Gap(10).Children(func() {
				a.stepTabView(c, t, step, tabs[tab])
			})
		}
	})
}

// beginStepNameEdit 进入步骤名内联编辑（双击或右键「重命名步骤」）。
func (a *App) beginStepNameEdit(step *model.Step) {
	if step == nil {
		return
	}
	a.stepNameEditing = true
	a.stepNameBuf = step.Name
}

// cancelStepNameEdit 取消步骤名内联编辑（Escape 或点✕），丢弃缓冲改动。
func (a *App) cancelStepNameEdit() {
	a.stepNameEditing = false
	a.stepNameBuf = ""
}

// commitStepName 提交中央顶部的步骤名内联编辑（回车或点✓）。
func (a *App) commitStepName(step *model.Step) {
	if n := strings.TrimSpace(a.stepNameBuf); n != "" {
		step.Name = n
	}
	a.stepNameEditing = false
	a.stepNameBuf = ""
}

// debugPanel 接口调试面板：上半请求配置，下半响应展示。
