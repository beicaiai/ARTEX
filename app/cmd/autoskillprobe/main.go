package main

// 验证技能自动装配：给定一个任务描述，看系统提示里实际注入了哪些技能正文。
// 走的是 agent.autoSkillBlock 同一条路径（通过导出的 autoskill_probe 钩子）。
import (
	"fmt"
	"os"
	"strings"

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
		"sql 注入 盲注 打点",
		"apk 脱壳 frida hook",
		"wifi 握手包 破解",
		"kerberos 域渗透 提权",
		"java 反序列化 构造 gadget 链",
		"前端 js 加密参数 逆向",
		"aws s3 桶 配置错误",
		"安卓 app 抓包 证书固定",
	}

	for _, task := range tasks {
		hits := reg.Search(task, 6)
		fmt.Printf("\n== 任务: %s\n", task)
		if len(hits) == 0 {
			fmt.Println("   (无命中)")
			continue
		}
		var names []string
		total := 0
		for _, h := range hits {
			s, ok := reg.Get(h.Name)
			if !ok {
				continue
			}
			body := strings.TrimSpace(s.Instructions)
			total += len(body)
			names = append(names, fmt.Sprintf("%s(%d, %d字)", h.Name, h.Score, len(body)))
		}
		fmt.Printf("   自动装配 %d 个技能，正文合计 %d 字:\n   %s\n", len(names), total, strings.Join(names, "\n   "))
	}
}