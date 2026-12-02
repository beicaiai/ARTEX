package agent

// 技能自动注入：操作员要的是「给出任务 → 引擎自己把该用的技能全部拉起来」，
// 而不是模型先想起来调 Skill 工具。
//
// 做法：worker/planner 组装系统提示时，用当前任务文本（意图摘要 + 目标 + 任务描述）
// 去技能库检索，命中的技能把【完整正文】直接拼进 system prompt。模型拿到手的
// 就是已经装好的方法论，不需要任何一次主动调用。
//
// 预算控制（关键）：技能正文动辄几千字，无节制注入会把上下文吃光。
//   - 最多注入 maxAutoSkills 个技能
//   - 正文总预算 autoSkillBudget 字符，超了按分数顺序截断/丢弃
//   - 已经在本次会话里显式加载过的技能不重复注入（由调用方传 skip 集合）

import (
	"encoding/json"
	"fmt"
	"strings"

	"local/artex/db"
	"local/artex/norma/skill"
)

const (
	// 单轮自动注入的技能个数上限。
	maxAutoSkills = 8
	// 自动注入正文的总 rune 预算。技能正文普遍 5k–30k 字，12k 能装 1–2 篇完整正文，
	// 其余按分数顺序截断（并提示可用 Skill 工具取全文），既给到方法论又不吃爆上下文。
	autoSkillBudget = 22000
	// 单个技能正文的 rune 上限：超过就截断并标注，避免一个巨型技能独吞预算。
	autoSkillPerSkill = 5500
)

// autoSkillBlock 按任务装配技能正文，拼成一段可直接嵌进 system prompt 的文本。
//
// 两条路径：
//  1. 命中作战域（「渗透网站」「打这个站」「内网渗透」这类泛任务）→ 先按该域的
//     技能优先级装配，再附一份该域完整技能清单，最后用关键词检索补充。
//     泛任务字面上往往不含任何技能关键词，纯检索会落空或落到不相干的技能上。
//  2. 未命中域 → 退回纯关键词检索（针对「SQL 注入盲注」这类具体任务）。
func autoSkillBlock(reg *skill.Registry, query string, skip map[string]bool) string {
	if reg == nil {
		return ""
	}
	query = strings.TrimSpace(query)
	if query == "" {
		return ""
	}

	domains := detectDomains(query)

	var b strings.Builder
	used := 0
	count := 0

	// emit 注入一篇技能正文；返回是否成功注入。
	emit := func(name string) bool {
		if count >= maxAutoSkills || used >= autoSkillBudget {
			return false
		}
		if skip != nil && skip[name] {
			return false
		}
		s, ok := reg.Get(name)
		if !ok {
			return false
		}
		body := strings.TrimSpace(s.Instructions)
		if body == "" {
			return false
		}
		// ${SKILL_DIR} 是技能包里引用自身资源目录的占位符，注入时必须替换成真实路径，
		// 否则模型照着字面量去执行会找不到文件。
		if s.Dir != "" {
			body = strings.ReplaceAll(body, "${SKILL_DIR}", s.Dir)
		}
		remain := autoSkillBudget - used
		if remain <= 0 {
			return false
		}
		limit := autoSkillPerSkill
		if remain < limit {
			limit = remain
		}
		// 长正文走大纲（保留全部章节骨架），短正文原样注入。
		body, condensed := compactSkillBody(body, limit)
		if count == 0 {
			b.WriteString("\n\n【已自动装配的技能（系统按本次任务选中，正文即操作规范，直接照它做，不需要再调用 Skill 加载）】")
		}
		fmt.Fprintf(&b, "\n\n===== 技能 %s =====", s.Name)
		if s.Dir != "" {
			fmt.Fprintf(&b, "\n（资源目录：%s）", s.Dir)
		}
		b.WriteString("\n")
		b.WriteString(body)
		if condensed {
			b.WriteString("\n…（需要完整步骤时用 Skill 工具加载 " + s.Name + "）")
		}
		used += len([]rune(body))
		count++
		return true
	}

	// 命中域时，把「关键词检索结果 ∩ 该域技能集」提到最前：
	// 泛任务（渗透网站）靠域广度铺开，具体任务（接口越权）靠关键词精准落点。
	// 两者都走，但具体命中优先——否则「越权」会被域列表的轮转顺序挤到后面。
	hits := reg.Search(query, maxAutoSkills*3)
	// 关键词分数表：给域内排序用，让具体任务精准落到对应技能，
	// 泛任务（分数全 0）则保持编目里人工排好的优先级。
	scored := make(map[string]int, len(hits))
	for _, h := range hits {
		scored[h.Name] = h.Score
	}

	// 第一段：作战域装配（阶段间轮转保证广度，阶段内按分数保证精准）。
	specific := isSpecificTask(query)
	for _, name := range domainSkillNames(domains, scored, specific) {
		if count >= maxAutoSkills || used >= autoSkillBudget {
			break
		}
		emit(name)
	}

	// 第二段：域外但关键词强相关的技能补充。
	// 门槛抬高（分数 ≥ 15，即至少命中一次描述词或技能名），避免「渗透」这种
	// 泛词把 competition-* / ctf-* 这类域外技能塞进来。
	if len(domains) > 0 {
		inDomain := map[string]bool{}
		for _, n := range domainSkillNames(domains, scored, specific) {
			inDomain[n] = true
		}
		for _, h := range hits {
			if count >= maxAutoSkills || used >= autoSkillBudget {
				break
			}
			if inDomain[h.Name] || h.Score < 15 {
				continue
			}
			emit(h.Name)
		}
	} else {
		// 未命中任何域：纯关键词检索是主路径。
		for _, h := range hits {
			if count >= maxAutoSkills || used >= autoSkillBudget {
				break
			}
			emit(h.Name)
		}
	}
	if count == 0 && len(domains) == 0 {
		return ""
	}

	// 第三段：把该域的完整技能清单给到模型——正文塞不下全部，但清单让它知道还能取哪几篇。
	b.WriteString(domainBrief(domains))

	if count > 0 {
		b.WriteString("\n【技能装配说明】以上技能由系统按任务自动选中并已注入正文，无需再调用 Skill 加载；" +
			"清单中其余技能在需要时用 Skill 工具按名字加载，或用 SkillSearch 按关键词检索。\n")
	}
	return b.String()
}
// clipRunes 按 rune 截断，避免把多字节字符切坏。
func clipRunes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	rs := []rune(s)
	if len(rs) <= n {
		return s
	}
	return string(rs[:n])
}
// intentAutoSkillQuery 把一条意图拼成检索词：意图摘要 + 任务目标摘要。
// 拼出来是空串时自动装配直接跳过（不浪费预算）。
func intentAutoSkillQuery(intent *db.Node, goal string) string {
	var parts []string
	if intent != nil {
		if s := payloadSummary(intent.Payload); s != "" {
			parts = append(parts, s)
		}
	}
	if g := strings.TrimSpace(goal); g != "" {
		parts = append(parts, g)
	}
	return strings.Join(parts, " ")
}

// payloadSummary 从意图 payload JSON 里取 summary 字段。
func payloadSummary(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	var p struct {
		Summary string `json:"summary"`
	}
	if json.Unmarshal(raw, &p) != nil {
		return ""
	}
	return strings.TrimSpace(p.Summary)
}
// workerGoalBrief 从任务态势 map 里取目标文本用于技能检索。
// graphOverviewData 返回 map[string]any，goal 键可能是字符串或字符串切片，
// 两种都兜住；取不到就返回空串，自动装配随即跳过。
func workerGoalBrief(tsx *ToolSet) string {
	if tsx == nil {
		return ""
	}
	data := tsx.graphOverviewData()
	if data == nil {
		return ""
	}
	switch v := data["goals"].(type) {
	case string:
		return strings.TrimSpace(v)
	case []string:
		return strings.TrimSpace(strings.Join(v, " "))
	case []any:
		var parts []string
		for _, it := range v {
			if s, ok := it.(string); ok && strings.TrimSpace(s) != "" {
				parts = append(parts, s)
			}
		}
		return strings.TrimSpace(strings.Join(parts, " "))
	}
	if v, ok := data["goal"].(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}

// workerScenario 占位接口，保留以便未来替换目标来源。
type workerScenario interface{ goalBrief() string }
// plannerSkillQuery 规划者的检索词：任务目标原文。
func plannerSkillQuery(goal string) string {
	return strings.TrimSpace(goal)
}
// AutoSkillBlockForTest 暴露给自检程序，验证预算与截断行为。
// 生产路径用的是 autoSkillBlock，两者同一实现。
func AutoSkillBlockForTest(reg *skill.Registry, query string, skip map[string]bool) string {
	return autoSkillBlock(reg, query, skip)
}