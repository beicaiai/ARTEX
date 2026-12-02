package agent

// 任务域识别：操作员给的是「渗透网站」「给我打这个站」「做个渗透测试」这种
// 泛任务，字面上不一定含任何技能关键词。纯关键词检索在这种输入上会大面积落空，
// 或者错误地落到 CTF 类技能上。
//
// 做法：先判定任务属于哪个作战域（Web 渗透 / 内网 / 移动 / 云 / 侦察 / 报告 …），
// 每个域预先挂好一串「该域真正该用的技能」，按优先级排序。命中域就直接按这个
// 顺序装配，再用关键词检索补充。这样泛任务也能一次拿到整套方法论。

import "strings"

// taskDomain 一个作战域：触发词 + 该域应装配的技能（按优先级从高到低）。
type taskDomain struct {
	ID       string
	Title    string
	Triggers []string
	Skills   []string
}

// taskDomains 作战域表。顺序即优先级：越靠前越先判定。
// Triggers 一律小写，匹配时把 query 也转小写后做子串包含。
var taskDomains = []taskDomain{
	{
		ID:    "web",
		Title: "Web / API 渗透",
		Triggers: []string{
			"渗透", "打站", "打这个站", "打点", "拿站", "拿shell", "getshell",
			"挖洞", "找漏洞", "漏洞挖掘", "src", "赏金", "bug bounty", "bugbounty",
			"web 渗透", "web渗透", "网站", "站点", "目标站", "后台", "越权",
			"注入", "xss", "ssrf", "csrf", "sql", "上传", "反序列化", "xxe",
			"ssti", "rce", "命令执行", "逻辑漏洞", "oauth", "jwt", "graphql",
			"未授权", "idor", "验证码", "爆破", "撞库", "扫一下", "扫描目标",
			"站", "wordpress", "wp", "shop", "商城", "后台登录", "登录框",
			"接口", "api", "域名", "子域名", "证书", "旁站", "c 段",
			"wordpress", "drupal", "joomla", "discuz", "thinkphp", "spring",
			"shiro", "fastjson", "log4j", "weblogic", "tomcat", "nginx", "apache",
			"越权", "idor", "遍历", "id 参数", "支付", "订单", "优惠券", "回调",
			"文件包含", "目录穿越", "任意文件", "命令执行", "代码执行",
		},
		// web 域的技能清单来自 webcatalog.go 的完整分阶段编目（见 webPhaseSkillNames）。

	},
	{
		ID:    "internal",
		Title: "内网 / 域渗透",
		Triggers: []string{
			"内网", "域渗透", "域控", "横向", "提权", "ad 域", "ad域", "kerberos",
			"活动目录", "active directory", "凭据", "票据", "ntlm", "smb",
			"pth", "psexec", "winrm", "bloodhound", "mimikatz",
		},
		Skills: []string{
			"offensive-active-directory", "offensive-windows-privesc",
			"offensive-linux-privesc", "offensive-lateral-movement",
			"password-spray-methodology", "tun-fscan", "tun-lateral",
			"tun-relay", "offensive-persistence", "offensive-anti-forensics",
			"offensive-reporting",
		},
	},
	{
		ID:    "recon",
		Title: "信息收集 / 资产测绘",
		Triggers: []string{
			"信息收集", "侦察", "资产", "子域", "子域名", "指纹", "测绘",
			"端口", "扫端口", "osint", "情报", "c 段", "旁站",
		},
		Skills: []string{
			"offensive-osint", "osint-methodology", "recon-playbook",
			"subdomain-enumeration", "web2-recon", "port-mass-scan",
			"port-service-discovery", "cms-detection", "visual-recon",
			"vhost-enumeration", "recon-scope-triage", "cross-wave-delta-analysis",
		},
	},
	{
		ID:    "mobile",
		Title: "移动端 / App 渗透",
		Triggers: []string{
			"apk", "安卓", "android", "ios", "ipa", "app 渗透", "移动端",
			"小程序", "frida", "证书固定", "ssl pinning", "抓包",
		},
		Skills: []string{
			"apk-redteam-pipeline", "offensive-mobile", "android-frida-tactics",
			"android-apk-audit", "ios-redteam-pipeline", "android-shell-detect",
			"android-dex-unpack", "xiaochengxu-reverse",
		},
	},
	{
		ID:    "cloud",
		Title: "云 / 容器 / K8s",
		Triggers: []string{
			"云", "s3", "oss", "bucket", "桶", "k8s", "kubernetes", "docker",
			"容器", "iam", "aws", "azure", "gcp", "阿里云", "腾讯云", "元数据",
			"ak sk", "aksk", "sts",
		},
		Skills: []string{
			"hunt-cloud-misconfig", "offensive-cloud", "cloud-iam-deep",
			"hunt-k8s", "offensive-container-escape", "hunt-cicd",
			"offensive-cicd-secrets", "offensive-supply-chain",
		},
	},
	{
		ID:    "evasion",
		Title: "免杀 / 规避检测",
		Triggers: []string{
			"免杀", "过杀软", "edr", "av", "amcsi", "amsi", "etw", "shellcode",
			"loader", "加载器", "持久化", "后门", "木马", "rat", "c2",
		},
		Skills: []string{
			"offensive-edr-evasion", "re-edr", "offensive-c2-frameworks",
			"offensive-shellcode", "offensive-persistence", "pn-evasion",
		},
	},
	{
		ID:    "wifi",
		Title: "无线 / 物理近场",
		Triggers: []string{
			"wifi", "无线", "握手包", "wpa", "wps", "蓝牙", "ble", "rfid",
			"门禁", "nfc", "zigbee", "lora", "433",
		},
		Skills: []string{
			"offensive-wifi", "offensive-wifi-recon", "offensive-wpa2-psk",
			"offensive-wpa-enterprise", "offensive-evil-twin", "offensive-wps",
			"offensive-bluetooth-ble",
		},
	},
	{
		ID:    "report",
		Title: "报告 / 交付",
		Triggers: []string{
			"写报告", "渗透报告", "漏洞报告", "红队报告", "交付物", "writeup",
			"复盘", "定级", "cvss",
		},
		Skills: []string{
			"offensive-reporting", "redteam-report-template", "report-writing",
			"triage-validation", "bugcrowd-reporting", "evidence-hygiene",
		},
	},
	{
		ID:    "reverse",
		Title: "逆向 / 二进制",
		Triggers: []string{
			"逆向", "脱壳", "反编译", "反汇编", "ida", "ghidra", "固件",
			"破解", "注册机", "卡密", "so 分析", "样本分析",
		},
		Skills: []string{
			"re-router", "re-methodology", "ida-reverse", "re-unpack",
			"re-native", "re-malware", "re-frida",
		},
	},
	{
		ID:    "ctf",
		Title: "CTF / 靶场",
		Triggers: []string{"ctf", "靶场", "竞赛", "题目", "解题", "flag"},
		Skills: []string{
			"solve-challenge", "ctf-web", "ctf-pwn", "ctf-reverse",
			"ctf-crypto", "ctf-forensics", "ctf-misc",
		},
	},
}

// detectDomains 返回 query 命中的所有作战域，按表内优先级排序。
// 一个任务可能同时属于多个域（如「内网渗透」同时命中 web 与 internal），
// 这是有意的：两边的方法论都该给到。
func detectDomains(query string) []taskDomain {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil
	}
	var out []taskDomain
	for _, d := range taskDomains {
		for _, t := range d.Triggers {
			if strings.Contains(q, t) {
				out = append(out, d)
				break
			}
		}
	}
	return out
}

// domainSkillNames 把命中域的技能名按「轮转」摊平、去重。
//
// 不能简单地「第一个域全摊完再摊第二个」：预算只够几篇正文，那样第二个域
// 永远拿不到名额（「内网渗透」会只剩 Web 方法论，AD 一篇都进不来）。
// 轮转保证每个命中域都按自己的优先级拿到前几篇。
func domainSkillNames(domains []taskDomain, scored map[string]int, specific bool) []string {
	// 先把每个域的技能表展开成实际清单（web 域用完整分阶段编目）。
	lists := make([][]string, 0, len(domains))
	maxLen := 0
	for _, d := range domains {
		s := d.Skills
		if d.ID == "web" {
			s = webPhaseSkillNames(scored, specific)
		}
		lists = append(lists, s)
		if len(s) > maxLen {
			maxLen = len(s)
		}
	}
	var out []string
	seen := map[string]bool{}
	// 轮转：每轮从各域各取一篇，保证每个命中域都能拿到名额。
	for round := 0; round < maxLen; round++ {
		for _, s := range lists {
			if round >= len(s) {
				continue
			}
			n := s[round]
			if seen[n] {
				continue
			}
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}
// domainBrief 生成一段紧凑的「本次任务按哪个域装配」说明，列出该域全部可用技能名。
// 正文里塞不下所有技能全文，但把清单给到模型，它就知道还能用 Skill 工具取哪几篇。
func domainBrief(domains []taskDomain) string {
	if len(domains) == 0 {
		return ""
	}
	var titles []string
	hasWeb := false
	for _, d := range domains {
		titles = append(titles, d.Title)
		if d.ID == "web" {
			hasWeb = true
		}
	}
	var b strings.Builder
	b.WriteString("\n\n【任务域识别：" + strings.Join(titles, " + ") + "】\n")
	if hasWeb {
		// Web 域技能太多（200+），逐条列会淹没正文；给分阶段编目，模型按阶段取用。
		b.WriteString(webDomainCatalog())
		b.WriteString("\n上面已内置本阶段最核心的几篇正文。继续推进时按阶段加载对应技能，不要停下来问我要不要用。\n")
	} else {
		names := domainSkillNames(domains, nil, false)
		b.WriteString("本次任务已按上述作战域装配技能。该域可用技能（按优先级）：\n")
		b.WriteString(strings.Join(names, ", "))
		b.WriteString("\n下面已内置最核心的几篇正文；需要其余任一技能时，用 Skill 工具按名字加载即可。\n")
	}
	return b.String()
}