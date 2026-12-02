package main

// 验证内置技能在 agent 侧的真实可见性：
//  1. registry 里加载到多少技能
//  2. Skill 工具的 prompt（清单）里出现多少个技能名、多少条带描述
//  3. SkillSearch 能否按中文/英文关键词命中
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
	list := reg.List()
	fmt.Printf("loaded skills: %d\n", len(list))

	// Skill 工具的 prompt = "Available skills:" + listing
	prompt := reg.Listing()
	withDesc := 0
	nameOnly := 0
	for _, s := range list {
		if strings.Contains(prompt, "\n- "+s.Name+": ") {
			withDesc++
		} else if strings.Contains(prompt, "\n- "+s.Name) {
			nameOnly++
		}
	}
	fmt.Printf("listing chars: %d\n", len(prompt))
	fmt.Printf("name+description: %d\n", withDesc)
	fmt.Printf("name only (truncated): %d\n", nameOnly)
	fmt.Printf("missing from listing: %d\n", len(list)-withDesc-nameOnly)

	// 检索能力抽查
	for _, q := range []string{"sql 注入", "apk 脱壳", "wifi 破解", "逆向", "kerberos", "报告"} {
		hits := reg.Search(q, 5)
		names := make([]string, 0, len(hits))
		for _, h := range hits {
			names = append(names, fmt.Sprintf("%s(%d)", h.Name, h.Score))
		}
		fmt.Printf("search %-12q -> %s\n", q, strings.Join(names, " "))
	}
}