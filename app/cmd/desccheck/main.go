package main

import (
	"fmt"
	"os"
	"path/filepath"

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
	empty := 0
	literal := 0
	for _, s := range reg.List() {
		d := s.Description + s.WhenToUse
		if d == "" {
			empty++
			continue
		}
		if d == ">" || d == "|" || d == ">-" || d == "|-" {
			literal++
			fmt.Printf("BAD-DESC %-28s desc=%q\n", s.Name, d)
		}
	}
	fmt.Printf("\ntotal=%d emptyDesc=%d literalMarker=%d\n", len(reg.List()), empty, literal)
	// 抽查几个
	for _, n := range []string{"cld-jwt", "cha-bin-unlock", "js-reverse", "net-report", "cra-pe"} {
		if s, ok := reg.Get(n); ok {
			d := s.Description
			if len(d) > 90 {
				d = string([]rune(d)[:90])
			}
			fmt.Printf("  %-20s desc=%q\n", n, d)
		} else {
			fmt.Printf("  %-20s NOT FOUND by name\n", n)
		}
	}
	_ = filepath.Base
}