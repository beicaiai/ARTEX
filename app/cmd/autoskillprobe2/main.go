package main

// 直接验证 agent.autoSkillBlock 的真实输出（含预算截断），而不是自己算一遍。
import (
	"fmt"
	"os"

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
	tasks := []string{
		"sql 注入 盲注",
		"apk 脱壳 frida hook",
		"wifi 握手包 破解",
		"kerberos 域渗透 提权",
		"前端 js 加密参数 逆向",
	}
	for _, task := range tasks {
		block := agent.AutoSkillBlockForTest(reg, task, nil)
		fmt.Printf("task=%-24q block_rune=%-6d\n", task, len([]rune(block)))
		if len(block) > 0 {
			head := block
			if len([]rune(head)) > 220 {
				head = string([]rune(head)[:220])
			}
			fmt.Printf("   head: %q\n", head)
		}
	}
}