package skill

// 名称精确匹配加权：技能名本身就是最精确的语义标签。
// 「分析这段混淆的 JS」应当优先落到 js-reverse，而不是描述里顺带提到 js 的其它技能。
//
// 单独放一个文件而不是塞进 search.go 的正则替换里，避免转义踩坑。

import "strings"

// nameTokenBonus 若 name 中含有与 term 完全相等的连字符分段，返回额外加分。
// 例如 name="js-reverse"、term="js" → 命中 "js" 段 → 加分。
func nameTokenBonus(name, term string) int {
	if term == "" {
		return 0
	}
	for _, part := range strings.Split(name, "-") {
		if part == term {
			return 1
		}
	}
	for _, part := range strings.Split(name, "_") {
		if part == term {
			return 1
		}
	}
	return 0
}