// 临时校验程序：用服务端同一套 skill.LoadDir 加载技能目录，输出统计。
package main

import (
	"fmt"
	"os"
	"sort"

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
	noDesc := 0
	noInstr := 0
	names := make([]string, 0, len(list))
	for _, s := range list {
		if s.Description == "" {
			noDesc++
		}
		if s.Instructions == "" && s.WhenToUse == "" {
			noInstr++
		}
		names = append(names, s.Name)
	}
	sort.Strings(names)
	fmt.Printf("loaded skills: %d\n", len(list))
	fmt.Printf("without description: %d\n", noDesc)
	fmt.Printf("without instructions: %d\n", noInstr)
	show := 25
	if len(names) < show {
		show = len(names)
	}
	fmt.Println("first 25:", names[:show])
	fmt.Println("last 5:", names[len(names)-5:])
}