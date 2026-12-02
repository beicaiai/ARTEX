package skill

// 技能检索：431 个内置技能全量写进每轮提示词会吃掉大量预算，所以除了清单，
// 再给模型一个按关键词检索技能的工具。模型可以先搜再调，不必背下全部目录。
//
// 检索是纯内存打分（技能数在千级，无需索引）：命中 name / description /
// whenToUse / MCPs 任一处即计数，name 命中权重更高；返回 name + description
// + dir，够模型决定是否 Skill 调用。

import (
	"context"
	"encoding/json"
	"sort"
	"strings"

	"local/artex/norma/permission"
	"local/artex/norma/tool"
)

// SearchResult is one skill-search hit.
type SearchResult struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Score       int      `json:"score"`
	Matched     []string `json:"matched,omitempty"`
}


// 中英同义：操作员用中文下任务，而大部分技能的 description 是英文，
// 直接按词比对会大面积落空。这里把常见中文术语映射到英文关键词，
// 检索时两边都试，命中率从「一半」提到「基本全覆盖」。
var zhEnSynonym = map[string][]string{
	"注入":   {"injection", "sqli", "sql"},
	"盲注":   {"blind"},
	"脱壳":   {"unpack", "packer"},
	"加固":   {"hardening", "protect"},
	"逆向":   {"reverse", "reversing"},
	"反编译":  {"decompile"},
	"抓包":   {"capture", "sniff", "intercept"},
	"证书固定": {"pinning", "ssl", "certificate"},
	"绕过":   {"bypass"},
	"提权":   {"privilege", "privesc", "escalation"},
	"域渗透":  {"active directory", "kerberos", "domain"},
	"横向":   {"lateral", "pivot"},
	"免杀":   {"evasion", "av", "edr"},
	"外挂":   {"cheat", "trainer", "esp", "aimbot"},
	"木马":   {"trojan", "rat", "malware"},
	"勒索":   {"ransomware"},
	"钓鱼":   {"phishing"},
	"内存":   {"memory"},
	"调试":   {"debug", "debugger"},
	"壳":    {"packer", "pack"},
	"报告":   {"report", "reporting", "writeup"},
	"指纹":   {"fingerprint"},
	"子域名":  {"subdomain"},
	"端口":   {"port", "scan"},
	"目录":   {"directory", "brute"},
	"越权":   {"idor", "authorization", "access control"},
	"未授权":  {"unauth", "unauthenticated"},
	"反序列化": {"deserialization", "deserialize"},
	"文件上传": {"upload", "file"},
	"命令执行": {"command injection", "rce"},
	"模板注入": {"ssti", "template"},
	"逻辑漏洞": {"business logic", "logic"},
	"支付":   {"payment", "checkout"},
	"验证码":  {"captcha"},
	"爆破":   {"brute force", "spray"},
	"撞库":   {"credential stuffing"},
	"密钥":   {"secret", "key", "credential"},
	"签名":   {"signature", "sign"},
	"算法":   {"algorithm"},
	"安卓":   {"android", "apk"},
	"苹果":   {"ios", "ipa"},
	"固件":   {"firmware"},
	"路由":   {"router", "route"},
	"无线":   {"wifi", "wireless"},
	"蓝牙":   {"bluetooth", "ble"},
	"云":    {"cloud", "aws", "azure", "gcp"},
	"容器":   {"container", "docker", "k8s", "kubernetes"},
	"内核":   {"kernel"},
	"驱动":   {"driver"},
	"样本":   {"sample", "malware"},
	"流量":   {"traffic", "pcap"},
	"取证":   {"forensics", "forensic"},
	"隐写":   {"stego", "steganography"},
	"密码":   {"crypto", "cipher", "rsa", "aes"},
	"数据库":  {"database", "sql", "nosql", "redis", "mongo"},
	"微信":   {"wechat", "miniprogram"},
	"小程序":  {"miniprogram", "mini program"},
	"供应链":  {"supply chain"},
	"投毒":   {"poison", "poisoning"},
	"中间人":  {"mitm", "man in the middle"},
	"代理":   {"proxy"},
	"隧道":   {"tunnel"},
	"持久化":  {"persistence"},
	"日志":   {"log"},
	"溯源":   {"trace", "timeline"},
	"混淆":   {"obfuscat", "deobfuscat", "jsvmp", "vmp"},
	"js":    {"javascript", "js-reverse", "jsc", "vmp"},
	"javascript": {"js", "js-reverse"},
	"前端":   {"frontend", "javascript", "js", "browser"},
	"浏览器":  {"browser", "cdp", "playwright"},
	"补环境":  {"environment", "jsdom", "hook"},
	"二进制":  {"binary", "elf", "pe", "ida"},
	"汇编":   {"assembly", "disassembly", "asm"},
	"反汇编":  {"disassembly", "decompile"},
	"静态分析": {"static", "analysis"},
	"动态分析": {"dynamic", "debug"},
	"对比":   {"diff", "bindiff"},
	"漏洞":   {"vulnerability", "vuln", "cve"},
	"利用":   {"exploit", "poc"},
	"权限":   {"privilege", "permission", "acl"},
	"账号":   {"account", "credential"},
	"登录":   {"login", "auth", "authentication"},
	"会话":   {"session", "cookie", "token"},
	"接口":   {"api", "endpoint"},
	"网站":   {"website", "web"},
	"服务器":  {"server", "host"},
	"内网":   {"internal", "intranet", "lateral"},
}
// searchLimit bounds how many hits one call returns.
const searchLimit = 20

// Search 按空白分隔的关键词检索技能，返回按分数降序的前 limit 条。
// 全小写匹配；中文按子串直接比，不做分词（技能描述本身就是中文短句）。
func (r *Registry) Search(query string, limit int) []SearchResult {
	terms := strings.Fields(strings.ToLower(strings.TrimSpace(query)))
	if len(terms) == 0 {
		return nil
	}
	// 中文术语展开为英文同义词，扩大命中面（技能描述多为英文）。
	expanded := make([]string, 0, len(terms)*2)
	seen := map[string]bool{}
	addTerm := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			return
		}
		seen[s] = true
		expanded = append(expanded, s)
	}
	for _, t0 := range terms {
		addTerm(t0)
		// 整词命中同义表
		if syns, ok := zhEnSynonym[t0]; ok {
			for _, s := range syns {
				addTerm(s)
			}
			continue
		}
		// 子串命中（"sql注入" → "注入"）：把中文片段也展开
		for zh, syns := range zhEnSynonym {
			if strings.Contains(t0, zh) {
				for _, s := range syns {
					addTerm(s)
				}
			}
		}
	}
	// 原始词（操作员自己写的）权重高于展开出来的同义词，
	// 否则「脱壳」会被 "packet" 之类的近形词带偏。
	origSet := map[string]bool{}
	for _, t0 := range terms {
		origSet[t0] = true
	}
	terms = expanded
	if limit <= 0 || limit > searchLimit*4 {
		limit = searchLimit
	}
	var out []SearchResult
	for _, s := range r.List() {
		name := strings.ToLower(s.Name)
		desc := strings.ToLower(s.Description + " " + s.WhenToUse)
		mcps := strings.ToLower(strings.Join(s.MCPs, " "))
		score := 0
		var matched []string
		for _, t := range terms {
			wName, wDesc := 10, 3
			if origSet[t] {
				// 原词命中权重 ×3：让直接匹配压过同义展开的噪声。
				wName, wDesc = 30, 9
			}
			hit := false
			if strings.Contains(name, t) {
				score += wName
				hit = true
				score += wName * nameTokenBonus(name, t)
			}
			if strings.Contains(desc, t) {
				score += wDesc
				hit = true
			}
			if mcps != "" && strings.Contains(mcps, t) {
				score += 1
				hit = true
			}
			if hit {
				matched = append(matched, t)
			}
		}
		if score == 0 {
			continue
		}
		// 命中词越多越靠前；同分按名字稳定排序。
		score += len(matched) * 2
		out = append(out, SearchResult{
			Name:        s.Name,
			Description: clip(s.Description, maxSkillDescChars),
			Score:       score,
			Matched:     matched,
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Name < out[j].Name
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// Listing 导出内部 listtext，供宿主/自检统计清单覆盖度。
func (r *Registry) Listing() string { return r.listing() }

// clip 按 rune 截断，避免把多字节字符切坏。
func clip(s string, n int) string {
	if n <= 0 {
		return s
	}
	rs := []rune(s)
	if len(rs) <= n {
		return s
	}
	return string(rs[:n]) + "…"
}

// SearchTool exposes registry search to the agent. Read-only, no permission prompt.
func (r *Registry) SearchTool() tool.CoreTool {
	return tool.Build(tool.Spec{
		Name:        "SkillSearch",
		Description: "Searches the built-in skill library by keyword and returns the best-matching skills with their descriptions. Use it when the task may have a dedicated procedure and you are not sure which skill applies; then load the winner with the Skill tool.",
		Prompt: "Search the available skills. Pass keywords that describe the task (Chinese or English, space-separated). " +
			"Returns name + description + match count, best first. Follow up with the Skill tool to load the one you picked.",
		Schema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{"type": "string", "description": "Keywords describing the task, e.g. 'sql 注入 盲注' or 'apk 脱壳 frida'."},
				"limit": map[string]any{"type": "integer", "description": "Max results (default 20, max 80)."},
			},
			"required": []any{"query"},
		},
		ReadOnly: func(json.RawMessage) bool { return true },
		Permissions: func(context.Context, json.RawMessage, permission.Context) permission.Decision {
			return permission.Allowed()
		},
		Run: func(_ context.Context, input json.RawMessage, _ *tool.ToolContext) (tool.Result, error) {
			var in struct {
				Query string `json:"query"`
				Limit int    `json:"limit"`
			}
			if err := json.Unmarshal(input, &in); err != nil {
				return tool.Result{}, err
			}
			hits := r.Search(in.Query, in.Limit)
			if len(hits) == 0 {
				return tool.Text("no skill matched those keywords; rephrase or just proceed without a skill"), nil
			}
			b, err := json.MarshalIndent(map[string]any{"query": in.Query, "hits": hits, "total": len(hits)}, "", "  ")
			if err != nil {
				return tool.Result{}, err
			}
			return tool.Text(string(b)), nil
		},
	})
}