package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"local/artex/norma/skill"
)

// 造一个最小技能库：两个技能，一个命中 query，一个不命中。
func makeTestRegistry(t *testing.T) *skill.Registry {
	t.Helper()
	dir := t.TempDir()
	write := func(name, desc, body string) {
		d := filepath.Join(dir, name)
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		md := "---\nname: " + name + "\ndescription: " + desc + "\n---\n\n" + body
		if err := os.WriteFile(filepath.Join(d, "SKILL.md"), []byte(md), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("sql-hunter", "SQL 注入 盲注 报错注入 打点", "# SQL 注入方法论\n\n用 sqlmap 先跑一遍。")
	write("wifi-crack", "wifi 握手包 破解 PMKID", "# WiFi 破解\n\n抓握手包。")
	reg, err := skill.LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

// 命中即注入：任务提到 sql，system prompt 里必须出现该技能正文。
func TestAutoSkillBlockInjectsMatchedSkill(t *testing.T) {
	reg := makeTestRegistry(t)
	block := autoSkillBlock(reg, "sql 注入 盲注", nil)
	if block == "" {
		t.Fatal("命中的技能没有被注入")
	}
	if !strings.Contains(block, "sql-hunter") {
		t.Fatalf("注入内容缺少技能名: %q", block)
	}
	if !strings.Contains(block, "用 sqlmap 先跑一遍") {
		t.Fatal("注入内容缺少技能正文")
	}
	if strings.Contains(block, "wifi-crack") {
		t.Fatal("不相关的技能也被注入了")
	}
}

// 空 query 不注入：避免无意义开销。
func TestAutoSkillBlockEmptyQuery(t *testing.T) {
	reg := makeTestRegistry(t)
	if got := autoSkillBlock(reg, "   ", nil); got != "" {
		t.Fatalf("空 query 不应注入，实际 %d 字", len(got))
	}
}

// skip 里的技能不重复注入。
func TestAutoSkillBlockRespectsSkip(t *testing.T) {
	reg := makeTestRegistry(t)
	block := autoSkillBlock(reg, "sql 注入", map[string]bool{"sql-hunter": true})
	if strings.Contains(block, "sql-hunter") {
		t.Fatal("skip 列表里的技能被重复注入了")
	}
}

// 预算上限：正文超长时被截断，总量不超过预算太多。
func TestAutoSkillBlockBudget(t *testing.T) {
	dir := t.TempDir()
	d := filepath.Join(dir, "huge")
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	body := strings.Repeat("填充内容 ", 20000) // 远超预算
	md := "---\nname: huge\ndescription: 压力测试 预算\n---\n\n" + body
	if err := os.WriteFile(filepath.Join(d, "SKILL.md"), []byte(md), 0o644); err != nil {
		t.Fatal(err)
	}
	reg, err := skill.LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	block := autoSkillBlock(reg, "压力测试", nil)
	if block == "" {
		t.Fatal("应当注入")
	}
	if n := len([]rune(block)); n > autoSkillBudget+2000 {
		t.Fatalf("注入超出预算太多: %d rune", n)
	}
	// 超长正文现在走大纲模式（保留章节骨架），标注文案随之改为「需要完整步骤」。
	if !strings.Contains(block, "需要完整步骤") && !strings.Contains(block, "因预算截断") {
		t.Fatal("长正文压缩后应标注如何取全文")
	}
}

// SkillSource 未接线时静默返回 nil，不 panic。
func TestSkillsForAgentNilWhenUnwired(t *testing.T) {
	old := SkillSource
	SkillSource = nil
	defer func() { SkillSource = old }()
	if got := skillsForAgent(nil, "worker"); got != nil {
		t.Fatal("未接线时应返回 nil")
	}
}