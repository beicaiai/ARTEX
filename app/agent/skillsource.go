package agent

// SkillSource 由宿主（server 包）注入：给定 agent key，返回该 agent 可见的技能库。
// 与 ToolAugment 同样用包级变量挂载，避免 agent 包反向依赖 server。
//
// 为什么单独开一个钩子而不复用 ToolAugment：ToolAugment 返回的是「工具清单」，
// 而自动装配技能需要的是「技能正文」，两者握手时机与用途都不同，
// 混在一起会让 worker 每轮都多跑一次工具装配。

import (
	"context"

	"local/artex/norma/skill"
)

// SkillSource returns the skill registry visible to agentKey, or nil.
var SkillSource func(ctx context.Context, agentKey string) *skill.Registry

// skillsForAgent 取该 agent 可见的技能库；未接线时返回 nil（自动装配静默关闭）。
func skillsForAgent(ctx context.Context, agentKey string) *skill.Registry {
	if SkillSource == nil {
		return nil
	}
	return SkillSource(ctx, agentKey)
}