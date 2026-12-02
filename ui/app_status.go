package ui

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"requestflow/logger"
	"requestflow/model"
)

func (a *App) statusBar(c *ui.Context, t *ui.Theme) {
	// 固定高度 + 不透明背景 + 分隔线：确保状态栏占据明确的一行，
	// 主工作区（尤其接口调试响应/结果表这类滚动区）不会延伸进这一行，
	// 避免返回内容的最后几行被状态栏遮挡。
	ui.Divider(c)
	ui.Row(c).Height(24).Padding(0, 12).Gap(12).AlignItems(ui.Center).Background(t.Surface).Children(func() {
		// ── 流程运行进度 ──
		status := "就绪"
		failDetail := ""
		if a.dataRunning {
			status = fmt.Sprintf("数据驱动运行中… %d/%d", len(a.dataResults), len(a.dataResults))
		} else if a.running {
			status = "流程运行中…"
		} else if a.lastResult != nil {
			if a.lastResult.OK {
				status = fmt.Sprintf("✓ 完成 · %d 变量", len(a.lastResult.Vars))
			} else {
				failDetail = resultErrText(a.lastResult)
				status = "✗ 失败：" + failDetail
			}
		}
		if failDetail != "" {
			if ui.Button(c, truncateRunes(status, 80)).FontSize(fs(10)).TextColor(t.Danger).
				Tooltip("点击查看完整错误").Clicked() {
				a.showErrorDetail(failDetail)
			}
		} else {
			ui.Text(c, status).FontSize(fs(10)).TextColor(t.TextMuted)
		}
		ui.Box(c).Width(1).Height(12).Background(t.Border.Mix(t.Surface, 0.2))
		// ── 当前环境 ──
		env := a.scenario.ActiveEnv
		if env == "" {
			env = "无环境"
		}
		ui.Text(c, "环境: "+truncateRunes(env, 16)).FontSize(fs(10)).TextColor(t.Accent)
		// ── 代理状态 ──
		ui.Text(c, "代理: 未启用").FontSize(fs(10)).TextColor(t.TextMuted)
		ui.Spacer(c)
		// ── 保存状态 ──
		if a.filePath != "" {
			ui.Text(c, "● 已保存").FontSize(fs(10)).TextColor(t.Success)
			ui.Text(c, truncateRunes(a.filePath, 40)).FontSize(fs(10)).TextColor(t.TextMuted)
		} else {
			ui.Text(c, "○ 未保存").FontSize(fs(10)).TextColor(t.TextMuted)
		}
	})
}

// ---------- 动作 ----------

func (a *App) log(s string) {
	a.logs = append(a.logs, fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), s))
	if len(a.logs) > 500 {
		a.logs = a.logs[len(a.logs)-500:]
	}
	// 同步落盘，日常运行的关键事件（打开/保存/执行/调试等）均可在日志文件中回看。
	logger.Printf("%s", s)
	win := a.win
	if win != nil {
		win.Invalidate()
	}
}

func (a *App) selectStep(i int) {
	a.selectStepNoSync(i)
	if win := a.win; win != nil {
		win.Invalidate()
	}
}

func (a *App) selectStepNoSync(i int) {
	a.selectedStep = i
	a.stepNameEditing = false // 切换步骤时退出名称内联编辑，避免串到别的步骤
}

// openStepDebug 双击步骤：HTTP 请求步骤同步配置为调试快照（编排区下方即可发送看响应）；
// 其它类型保持选中并在右侧显示配置详情。接口调试已合并进编排，不再跳转主标签。

func (a *App) openStepDebug(i int) {
	if i < 0 || i >= len(a.scenario.Steps) {
		return
	}
	step := &a.scenario.Steps[i]
	if step.Type == model.StepRequest {
		a.loadStepToDebug(step)
		a.mainTab = 0
		a.log("已选中 " + a.stepLabel(*step) + "，可在下方直接【发送】调试")
	} else {
		a.mainTab = 0
		a.log("已选中 " + a.stepLabel(*step) + "，配置详情显示在右侧编辑区")
	}
}

func (a *App) appendStep(typ model.StepType) {
	s := model.Step{ID: newID(), Name: defaultStepName(typ), Type: typ, Enabled: true}
	switch typ {
	case model.StepRequest:
		s.Method = "GET"
		s.Extract = []model.Extract{}
		s.Assert = []model.Assert{}
	case model.StepTCP:
		s.TCPPort = "8080"
		s.TCPSendMode = "line"
		s.TCPReadMode = "line"
		s.TCPTimeout = "5000"
		s.Extract = []model.Extract{}
		s.Assert = []model.Assert{}
	case model.StepLoop:
		s.Loop = &model.Loop{Mode: "until", Max: 20, PageVar: "page", PageStart: 1, PageStep: 1}
	case model.StepBranch:
		s.Branch = &model.Branch{Logic: "and", Conditions: []model.Condition{{Op: "大于"}}}
	case model.StepSwitch:
		s.Switch = &model.Switch{
			Cases: []model.SwitchCase{{Name: "case 1", Logic: "and", Conditions: []model.Condition{{Op: "等于"}}}},
		}
	case model.StepParallel:
		s.Parallel = &model.Parallel{
			Mode: "table", Var: "merged",
			Tasks: []model.ParallelTask{{Name: "task 1"}},
		}
	case model.StepMerge:
		s.Merge = &model.Merge{When: "task.allSuccess"}
	case model.StepExport:
		s.Format = "xlsx"
		s.Path = "result.xlsx"
	}
	a.scenario.Steps = append(a.scenario.Steps, s)
	a.selectedStep = len(a.scenario.Steps) - 1
}

func (a *App) moveStep(i, dir int) {
	// 边界防御：源索引与目录都必须有效。
	if i < 0 || i >= len(a.scenario.Steps) {
		return
	}
	j := i + dir
	if j < 0 || j >= len(a.scenario.Steps) {
		return
	}
	a.scenario.Steps[i], a.scenario.Steps[j] = a.scenario.Steps[j], a.scenario.Steps[i]
	if a.selectedStep == i {
		a.selectedStep = j
	} else if a.selectedStep == j {
		a.selectedStep = i
	}
}

// reorderStep 把 from 位置的步骤整体搬到 to 位置（拖拽排序用，支持跨越多行）。
// 与 moveStep 的相邻交换不同：这里先把源元素摘出，再插入到目标位置，
// 因此 from/to 都能是任意合法索引。selectedStep 随之定位到被搬动的步骤。
func (a *App) reorderStep(from, to int) {
	steps := a.scenario.Steps
	if from < 0 || from >= len(steps) || to < 0 || to >= len(steps) || from == to {
		return
	}
	moved := steps[from]
	// 先摘出源元素。
	rest := make([]model.Step, 0, len(steps)-1)
	rest = append(rest, steps[:from]...)
	rest = append(rest, steps[from+1:]...)
	// 插到 rest[to]：源在目标前时，摘出后目标左移一位，插到 to 正好落在目标之后；
	// 源在目标后时，目标位置不变，插到 to 落在目标之前。两种情况都让源占据 to 位。
	if to < 0 || to > len(rest) {
		return
	}
	// 插入到目标位置。
	final := make([]model.Step, 0, len(steps))
	final = append(final, rest[:to]...)
	final = append(final, moved)
	final = append(final, rest[to:]...)
	a.scenario.Steps = final
	// 被搬动的步骤始终跟随选中；其它步骤若 selectedStep 指向被搬动者，也定位到新位置。
	a.selectedStep = to
	if a.filePath != "" {
		a.saveTo(a.filePath)
	}
}

func (a *App) deleteStep(i int) {
	// 边界防御：无效索引直接忽略，避免切片越界 panic。
	if i < 0 || i >= len(a.scenario.Steps) {
		return
	}
	a.scenario.Steps = append(a.scenario.Steps[:i], a.scenario.Steps[i+1:]...)
	if len(a.scenario.Steps) == 0 {
		a.selectedStep = -1
	} else if a.selectedStep >= len(a.scenario.Steps) {
		a.selectedStep = len(a.scenario.Steps) - 1
	}
}

// newScenario 打开模板向导，让用户从模板或空白场景开始，降低手写 JSON 门槛。
