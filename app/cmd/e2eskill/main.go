package main

// 端到端验证：拿真实 431 技能库，模拟 ARTEX 里各种任务，看 autoSkillBlock 实际注入了什么。
// 这走的是 worker/planner 装配系统提示时调用的同一个函数。
import (
	"fmt"
	"os"
	"sort"
	"strings"

	"local/artex/agent"
	"local/artex/norma/skill"
)

func main() {
	dir := `C:\Users\BeiCai\ARTEX\skills`
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	reg, err := skill.LoadDir(dir)
	if err != nil {
		fmt.Println("LOAD ERROR:", err)
		os.Exit(1)
	}
	fmt.Printf("技能库总数: %d\n\n", len(reg.List()))

	tasks := []string{
		"渗透网站",
		"渗透一个网站，找漏洞",
		"给我打这个站",
		"做个渗透测试",
		"扫一下这个目标",
		"内网渗透",
		"帮我打一个 SQL 注入点，盲注也行",
		"这个 APK 要脱壳，看看有没有硬编码密钥",
		"抓一下隔壁 wifi 的握手包",
		"域环境里做 Kerberos 委派提权",
		"分析这段混淆的 JS，还原它的签名算法",
		"这个 WordPress 站有插件漏洞，试着拿 shell",
		"云上 S3 桶配置错了，能不能列目录",
		"安卓 App 有证书固定，绕过它抓包",
		"这段二进制有壳，先脱了再分析",
		"给我写一份渗透测试报告",
	}

	for _, task := range tasks {
		block := agent.AutoSkillBlockForTest(reg, task, nil)
		// 从注入块里抽出技能名
		var picked []string
		for _, line := range strings.Split(block, "\n") {
			if strings.HasPrefix(line, "===== 技能 ") {
				n := strings.TrimSuffix(strings.TrimPrefix(line, "===== 技能 "), " =====")
				picked = append(picked, n)
			}
		}
		sort.Strings(picked)
		fmt.Printf("任务: %s\n", task)
		if len(picked) == 0 {
			fmt.Printf("  ❌ 没有命中任何技能\n\n")
			continue
		}
		fmt.Printf("  ✅ 自动注入 %d 个技能 / %d 字: %s\n\n",
			len(picked), len([]rune(block)), strings.Join(picked, ", "))
	}
}