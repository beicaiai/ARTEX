package main

// 端到端验证：模拟真实任务，看 planner / worker 实际会拿到的技能注入内容。
// 不走数据库，直接调 agent 包的测试入口，验证「任务 → 装配」这条链路。
import (
	"fmt"
	"os"
	"strings"

	"local/artex/agent"
	"local/artex/norma/skill"
)

func main() {
	reg, err := skill.LoadDir(`C:\Users\BeiCai\ARTEX\skills`)
	if err != nil {
		fmt.Println("ERR:", err)
		os.Exit(1)
	}

	tasks := []string{
		"渗透网站",
		"给我打这个站",
		"做个渗透测试",
		"这个站有 SQL 注入",
		"目标有个登录框，试试能不能进后台",
		"内网渗透",
		"这个 WordPress 站有插件漏洞，试着拿 shell",
		"接口有越权，能读别人数据",
		"CTF 的 Web 题，给了个上传点",
	}

	fmt.Printf("%-42s %-6s %-8s %s\n", "任务", "篇数", "字数", "命中技能")
	fmt.Println(strings.Repeat("-", 130))
	for _, task := range tasks {
		block := agent.AutoSkillBlockForTest(reg, task, nil)
		rs := []rune(block)
		names := extractNames(block)
		n := len(names)
		if n > 8 {
			n = 8
		}
		fmt.Printf("%-42s %-6d %-8d %s\n", task, len(names), len(rs), strings.Join(names[:n], ", "))
	}

	fmt.Println("\n=== 抽查：渗透网站 的注入结构 ===")
	block := agent.AutoSkillBlockForTest(reg, "渗透网站", nil)
	for _, line := range strings.Split(block, "\n") {
		if strings.HasPrefix(line, "===== 技能") || strings.HasPrefix(line, "[") && strings.Contains(line, "·") {
			fmt.Println(line)
		}
	}
}

// extractNames 从注入块里抽出实际注入的技能名。
func extractNames(block string) []string {
	var out []string
	for _, line := range strings.Split(block, "\n") {
		const p = "===== 技能 "
		if strings.HasPrefix(line, p) {
			name := strings.TrimSuffix(strings.TrimPrefix(line, p), " =====")
			out = append(out, strings.TrimSpace(name))
		}
	}
	return out
}