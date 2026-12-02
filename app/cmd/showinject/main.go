package main

// 检查泛任务实际注入的内容质量：看大纲是否可读、章节骨架是否完整。
import (
	"fmt"
	"os"

	"local/artex/agent"
	"local/artex/norma/skill"
)

func main() {
	dir := `C:\Users\BeiCai\ARTEX\skills`
	reg, err := skill.LoadDir(dir)
	if err != nil {
		fmt.Println("ERR:", err)
		os.Exit(1)
	}
	task := "渗透网站，找漏洞"
	if len(os.Args) > 1 {
		task = os.Args[1]
	}
	block := agent.AutoSkillBlockForTest(reg, task, nil)
	rs := []rune(block)
	fmt.Printf("任务: %s\n总注入: %d 字\n", task, len(rs))
	// 全量落盘，方便逐段核对（控制台只打摘要）。
	out := `D:\ARTEX\_work\inject_full.txt`
	os.WriteFile(out, []byte(block), 0o644)
	fmt.Println("全文已写入: " + out)
}