package main

// 列出空描述技能的准确名单（以 Go 侧解析结果为准）
import (
	"fmt"
	"os"

	"local/artex/norma/skill"
)

func main() {
	dir := `C:\Users\BeiCai\ARTEX\skills`
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	reg, err := skill.LoadDir(dir)
	if err != nil {
		fmt.Println("ERR:", err)
		os.Exit(1)
	}
	names := []string{}
	for _, s := range reg.List() {
		if s.Description == "" && s.WhenToUse == "" {
			names = append(names, s.Name)
		}
	}
	fmt.Printf("empty=%d\n", len(names))
	for _, n := range names {
		fmt.Printf("EMPTY %s\n", n)
	}
}