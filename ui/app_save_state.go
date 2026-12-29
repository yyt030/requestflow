package ui

import (
	"github.com/egoist/mygo/ui"

	"requestflow/model"
)

// scenarioFingerprint 计算场景内容的语义指纹（空容器归一），
// 用于状态栏判断「已关联文件」的场景是否存在未落盘改动。
func scenarioFingerprint(sc *model.Scenario) string {
	if sc == nil {
		return ""
	}
	return canonicalFingerprint(sc)
}

// markScenarioSaved 把当前场景内容记为已保存基线。
// 在场景载入、另存为、覆盖保存时调用。
func (a *App) markScenarioSaved() {
	a.savedFingerprint = scenarioFingerprint(a.scenario)
}

// hasUnsavedChanges 比较当前场景内容与最近一次保存/载入的指纹。
// 未关联文件时（savedFingerprint 为空）不误报「未保存修改」。
func (a *App) hasUnsavedChanges() bool {
	if a.scenario == nil || a.savedFingerprint == "" {
		return false
	}
	return scenarioFingerprint(a.scenario) != a.savedFingerprint
}

// saveStatus 返回状态栏保存状态文案、tooltip 与颜色，
// 明确区分「尚未关联文件」与「已关联文件但有未保存改动」。
func (a *App) saveStatus(t *ui.Theme) (string, string, ui.Color) {
	if a.filePath == "" {
		return "○ 未关联文件", "当前场景尚未关联文件，点【保存】或 Ctrl+S 另存为", t.TextMuted
	}
	if a.hasUnsavedChanges() {
		return "● 未保存修改", "场景内容已改动，点【保存】或 Ctrl+S 落盘", t.Danger
	}
	return "● 已保存", "已与文件 " + a.filePath + " 同步", t.Success
}
