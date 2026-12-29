package ui

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"

	"requestflow/engine"
)

// dataPreviewMaxRows 预览展示的最大数据行数，避免大数据集卡住界面。
const dataPreviewMaxRows = 5

// dataPreviewState 数据驱动选中文件后的预览与确认状态。
type dataPreviewState struct {
	open bool
	path string
	rows []engine.DataRow
	cols []string
	err  string
}

// datasetColumns 按「行序 + 行内列名排序」稳定返回列名列表。
func datasetColumns(rows []engine.DataRow) []string {
	seen := map[string]bool{}
	cols := []string{}
	for _, row := range rows {
		keys := make([]string, 0, len(row))
		for k := range row {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if !seen[k] {
				seen[k] = true
				cols = append(cols, k)
			}
		}
	}
	return cols
}

// prepareDataPreview 在后台读取并解析数据集，生成预览状态（不触发运行）。
func prepareDataPreview(path string) dataPreviewState {
	p := dataPreviewState{open: true, path: path}
	rows, err := engine.LoadDataset(path)
	if err != nil {
		p.err = err.Error()
		return p
	}
	p.rows = rows
	p.cols = datasetColumns(rows)
	return p
}

// dataPreviewModal 数据驱动预览确认弹窗：展示列名、前 5 行与总行数，
// 由用户确认后再逐行运行，避免误选大数据集直接执行。
func (a *App) dataPreviewModal(c *ui.Context, t *ui.Theme) {
	p := a.dataPreview
	ui.Column(c).Width(640).Padding(20).Gap(10).Background(t.Surface).Radius(12).Children(func() {
		ui.Text(c, "数据驱动预览").FontSize(fs(16)).Bold()
		ui.Text(c, filepath.Base(p.path)).FontSize(fs(10)).TextColor(t.TextMuted)
		if p.err != "" {
			ui.Text(c, "读取失败："+p.err).FontSize(fs(11)).TextColor(t.Danger)
		} else {
			ui.Text(c, fmt.Sprintf("共 %d 行 · %d 列；确认后逐行运行整个场景。", len(p.rows), len(p.cols))).
				FontSize(fs(11)).Bold()
			ui.Text(c, "每行会注入为同名变量，优先级：行数据 > 环境变量 > 全局变量 > 流程变量。").
				FontSize(fs(10)).TextColor(t.TextMuted)
			a.dataPreviewTable(c, t, p)
		}
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Spacer(c)
			if ui.Button(c, "取消").Clicked() {
				a.dataPreview.open = false
			}
			if p.err == "" {
				if ui.PrimaryButton(c, fmt.Sprintf("确认运行（%d 行）", len(p.rows))).Clicked() {
					a.dataFile = p.path
					a.dataPreview.open = false
					a.runDataDriven()
				}
			}
		})
	})
}

// dataPreviewTable 渲染列名与最多 5 行数据预览。
func (a *App) dataPreviewTable(c *ui.Context, t *ui.Theme, p dataPreviewState) {
	ui.Scroll(c).Height(220).Children(func() {
		ui.Row(c).Gap(4).Padding(4, 6).Children(func() {
			for _, col := range p.cols {
				ui.Text(c, truncateRunes(col, 18)).FontSize(fs(10)).Bold().Width(110).TextColor(t.Accent)
			}
		})
		ui.Divider(c)
		limit := len(p.rows)
		if limit > dataPreviewMaxRows {
			limit = dataPreviewMaxRows
		}
		for i := 0; i < limit; i++ {
			row := p.rows[i]
			ui.Row(c).Gap(4).Padding(4, 6).Children(func() {
				for _, col := range p.cols {
					ui.Text(c, truncateRunes(strings.TrimSpace(row[col]), 24)).FontSize(fs(10)).Width(110)
				}
			})
		}
		if len(p.rows) > dataPreviewMaxRows {
			ui.Text(c, fmt.Sprintf("… 其余 %d 行未展示（运行将处理全部）", len(p.rows)-dataPreviewMaxRows)).
				FontSize(fs(10)).TextColor(t.TextMuted).Padding(4, 6)
		}
		if len(p.rows) == 0 {
			ui.Text(c, "（数据集为空）").FontSize(fs(10)).TextColor(t.TextMuted).Padding(4, 6)
		}
	})
}
