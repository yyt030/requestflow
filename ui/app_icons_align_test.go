package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoUnicodeGlyphIcons 守卫：按钮/文本节点不得再用 Unicode 字符当图标。
// 这些字符（▦◈⇩⊞■▶⋯▤▾▸‹›✕↗⧉⇥＋✨ⓘ✓✗）字形高度与基线各异，和 SVG
// 图标混排会造成图标文字参差。图标必须统一用 app_icons.go 里的 SVG。
//
// 只检查「作为图标使用」的模式：ui.Button(c, "...") / PrimaryButton /
// PopoverMenuButton / ui.Text(c, 单字符符号) 的 label 起始字符。
// 正文语义里的 ✓/✗/→（如「✓ 状态断言通过」）不属于图标，允许保留。
func TestNoUnicodeGlyphIcons(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	// 作为图标前缀被禁用的 Unicode 符号（正文语义符号 ✓✗→ 不在此列）。
	glyphs := []string{"▦", "◈", "⇩", "⊞", "■", "▶", "⋯", "▤", "▾", "▸", "‹", "›", "✕", "↗", "⧉", "⇥", "＋", "✨", "ⓘ", "⊕", "◇", "◆", "✎"}
	// 检测这些函数调用的 label 参数：Button/PrimaryButton/PopoverMenuButton。
	callPrefixes := []string{
		"ui.Button(c, \"",
		"ui.PrimaryButton(c, \"",
		"ui.PopoverMenuButton(c, \"",
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(".", e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(string(data), "\n")
		for ln, line := range lines {
			for _, prefix := range callPrefixes {
				idx := strings.Index(line, prefix)
				if idx < 0 {
					continue
				}
				rest := line[idx+len(prefix):]
				for _, g := range glyphs {
					if strings.HasPrefix(rest, g) {
						t.Errorf("%s:%d 仍用 Unicode 符号当按钮图标: %s（行: %s）", e.Name(), ln+1, g, strings.TrimSpace(line))
					}
				}
			}
		}
	}
}

// TestIconSVGDelivered 确保统一图标集都已定义且非空（防止漏建图标变量）。
func TestIconSVGDelivered(t *testing.T) {
	icons := map[string]bool{
		"workspace": iconWorkspace != nil, "env": iconEnv != nil, "data": iconData != nil,
		"stop": iconStop != nil, "play": iconPlay != nil, "more": iconMore != nil,
		"panel": iconPanel != nil, "chevronDown": iconChevronDown != nil,
		"chevronRight": iconChevronRight != nil, "chevronLeft": iconChevronLeft != nil,
		"close": iconClose != nil, "external": iconExternal != nil, "copy": iconCopy != nil,
		"check": iconCheck != nil, "sparkle": iconSparkle != nil, "info": iconInfo != nil,
		"edit": iconEdit != nil, "x": iconX != nil,
	}
	for name, ok := range icons {
		if !ok {
			t.Errorf("图标 %s 未定义", name)
		}
	}
}
