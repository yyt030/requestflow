package ui

import (
	"strings"

	"requestflow/model"
)

// searchQuery 返回归一化的搜索词（小写、去首尾空白）。
func (a *App) searchQuery() string {
	return strings.ToLower(strings.TrimSpace(a.stepSearch))
}

// sceneMatchesSearch 判断场景名是否命中搜索词。
func sceneMatchesSearch(name, q string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	return q == "" || strings.Contains(strings.ToLower(name), q)
}

// sceneHasMatchingStep 判断场景内是否有步骤命中搜索词。
func (a *App) sceneHasMatchingStep(path, q string) bool {
	steps := a.sceneSteps(path)
	for i := range steps {
		if stepMatchesSearch(&steps[i], q) {
			return true
		}
	}
	return false
}

// stepMatchesSearch 判断步骤是否命中搜索词（名称、类型或 URL，忽略大小写与前后空白）。
func stepMatchesSearch(step *model.Step, q string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return true
	}
	return strings.Contains(strings.ToLower(step.Name), q) ||
		strings.Contains(strings.ToLower(string(step.Type)), q) ||
		strings.Contains(strings.ToLower(step.URL), q)
}
