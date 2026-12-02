package agent

// 技能正文的大纲化。
//
// 真实技能正文动辄 2–4 万字（wstg-web-pentest 4.5 万字、hunt-xss 3.1 万字），
// 按字数硬截断只会丢掉后半段的关键步骤——模型看到前半截反而更容易走偏。
//
// 更好的做法：超过阈值就抽「大纲」——保留全部标题层级 + 每节首行摘要。
// 模型拿到完整的方法论地图（知道有哪些阶段、每步干什么），需要细节时再用
// Skill 工具取全文。同等预算下信息密度高得多。

import "strings"

const (
	// 正文超过这个 rune 数就走大纲模式。
	outlineThreshold = 4000
	// 大纲里每节保留的正文行数。
	outlineLinesPerSection = 1
	// 大纲总长上限，超出后只保留标题不再带摘要。
	outlineMaxRunes = 1800
)

// skillOutline 把一篇长技能正文压成大纲：所有 Markdown 标题 + 每节前几行。
// 返回的文本带明确标记，让模型知道这是大纲而非全文。
func skillOutline(body string) string {
	lines := strings.Split(body, "\n")
	var b strings.Builder
	b.WriteString("（以下为大纲：全部章节标题 + 每节要点。需要完整步骤时用 Skill 工具加载全文。）\n")

	kept := 0          // 当前节已保留的正文行数
	inSection := false // 是否已进入某节
	runes := 0
	for _, raw := range lines {
		line := strings.TrimRight(raw, " \t\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		isHeading := strings.HasPrefix(trimmed, "#")
		if isHeading {
			if runes > outlineMaxRunes {
				// 超上限后只保留一二级标题，保证骨架完整。
				if strings.HasPrefix(trimmed, "###") {
					continue
				}
			}
			b.WriteString("\n")
			b.WriteString(line)
			b.WriteString("\n")
			runes += len([]rune(line)) + 1
			kept = 0
			inSection = true
			continue
		}
		if !inSection {
			// 第一个标题之前的内容（通常是导语）：留两行。
			if kept >= outlineLinesPerSection {
				continue
			}
		} else if kept >= outlineLinesPerSection {
			continue
		}
		if runes > outlineMaxRunes {
			continue
		}
		// 列表项保留，正文长句压到 120 字。
		if len([]rune(trimmed)) > 120 && !strings.HasPrefix(trimmed, "-") && !strings.HasPrefix(trimmed, "*") {
			trimmed = clipRunes(trimmed, 120) + "…"
		}
		b.WriteString("  ")
		b.WriteString(trimmed)
		b.WriteString("\n")
		runes += len([]rune(trimmed)) + 3
		kept++
	}
	out := strings.TrimSpace(b.String())
	// 硬上限：标题多到超预算时截断，保证单篇不会吃光整轮预算。
	if len([]rune(out)) > outlineMaxRunes {
		out = clipRunes(out, outlineMaxRunes) + "\n…（大纲已截断）"
	}
	return out
}

// compactSkillBody 按预算决定注入全文还是大纲。
// 返回注入文本与「是否为大纲」标志。
func compactSkillBody(body string, perSkillBudget int) (string, bool) {
	n := len([]rune(body))
	if n <= perSkillBudget && n <= outlineThreshold {
		return body, false
	}
	if n > outlineThreshold {
		out := skillOutline(body)
		if len([]rune(out)) > 0 {
			return out, true
		}
	}
	// 中等长度（介于单篇预算与大纲阈值之间）：按预算截断。
	return clipRunes(body, perSkillBudget), true
}