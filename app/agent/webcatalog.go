package agent

import "strings"

// Web / 渗透作战域的完整技能编目。
//
// 操作员的诉求：给「渗透网站」这种泛任务，引擎要把网站侧该用的技能全部拉起来，
// 而不是只命中一两个关键词。所以这里把技能库里的网站/渗透侧技能按【攻击阶段】
// 分组列全——装配时按阶段顺序取正文，同时把完整编目给到模型，让它知道这一域
// 还有哪些可以随时用 Skill 加载。
//
// 不含：逆向/脱壳/固件/APK/游戏外挂/无线/蓝牙/CTF/写作类（这些不是本域重点）。

// skillGroup 一个攻击阶段下的技能集合。
type skillGroup struct {
	Phase  string   // 阶段名
	Skills []string // 该阶段技能（按优先级）
}

// webSkillGroups Web 渗透全阶段编目。
// 顺序即作战顺序：先摸清资产，再打具体漏洞类，最后串联与交付。
var webSkillGroups = []skillGroup{
	{
		Phase: "0 · 流程总纲与思维",
		Skills: []string{
			"wstg-web-pentest", "pentest-playbook", "bb-methodology",
			"bug-bounty", "redteam-mindset", "pentest-thinking",
			"attack-patterns-reference", "security-arsenal", "pentest-tools",
			"ctf-web", "solve-challenge", "ctf-writeup", "pentest",
		},
	},
	{
		Phase: "1 · 侦察与资产测绘",
		Skills: []string{
			"recon-playbook", "offensive-osint", "osint-methodology",
			"web2-recon", "subdomain-enumeration", "net-sub",
			"asn-infrastructure-mapping", "port-mass-scan", "port-service-discovery",
			"net-port", "cms-detection", "net-fp", "web-enumeration", "net-dir",
			"vhost-enumeration", "visual-recon", "origin-ip-discovery",
			"staging-subdomain-hunt", "google-dorks-catalog", "github-secret-hunting",
			"gitlab-public-recon", "recon-scope-triage", "recon-sector",
			"recon-sector-expansion", "sector-recon-methodology",
			"cross-wave-delta-analysis", "net-asset", "scopesentry",
			"ops-proxyns", "tun-proxy", "tun-pipe",
		},
	},
	{
		Phase: "2 · 前端与源码情报",
		Skills: []string{
			"hunt-source-leak", "hunt-spa-api", "js-secrets-extraction",
			"source-leak-hunt", "hunt-information-disclosure",
			"hardcoded-credential-hunt", "error-log-mining",
			"competition-bundle-sourcemap-recovery", "camoufox-reverse",
			"stealth-browser-launch", "browser-automation", "playwright-cli",
			"humanize-automation", "http2-header-impersonation",
			"tls-fingerprint-impersonation",
		},
	},
	{
		Phase: "3 · 认证 / 会话 / 授权",
		Skills: []string{
			"hunt-auth-bypass", "hunt-ato", "hunt-idor", "offensive-idor",
			"hunt-broken-function-level-auth", "hunt-session", "hunt-jwt-crypto",
			"offensive-jwt", "jwt-attack", "hunt-oauth", "offensive-oauth",
			"hunt-saml", "saml-sso-attack", "hunt-mfa-bypass",
			"hunt-forgot-password", "hunt-brute-force", "password-spray-methodology",
			"hunt-captcha-bypass", "hunt-mass-assignment", "hunt-api-misconfig",
			"api-noauth-hunt", "unauth-api-flow-hijack", "hunt-write-gap",
			"401-403-bypass", "skill-401-403-bypass", "hunt-ldap",
		},
	},
	{
		Phase: "4 · 注入类",
		Skills: []string{
			"hunt-sqli", "net-sqli", "hunt-nosqli", "hunt-xss", "net-xss",
			"offensive-xss", "hunt-ssrf", "net-ssrf", "offensive-ssrf",
			"hunt-ssti", "offensive-ssti", "hunt-xxe", "offensive-xxe",
			"hunt-deserialization", "offensive-deserialization",
			"hunt-prototype-pollution", "hunt-lfi", "hunt-rce", "hunt-html-injection",
			"hunt-dom", "offensive-parameter-pollution",
		},
	},
	{
		Phase: "5 · 传输 / 缓存 / 请求层",
		Skills: []string{
			"hunt-http-smuggling", "offensive-request-smuggling",
			"competition-request-normalization-smuggling",
			"hunt-cache-poison", "cache-attack", "hunt-host-header",
			"hunt-cors", "cors-chain-automation", "hunt-csrf",
			"hunt-clickjacking", "hunt-open-redirect", "offensive-open-redirect",
			"hunt-websocket", "hunt-grpc", "hunt-tls-network", "offensive-tls-attacks",
			"email-security",
		},
	},
	{
		Phase: "6 · 业务逻辑 / 竞态",
		Skills: []string{
			"hunt-business-logic", "offensive-business-logic",
			"hunt-race-condition", "offensive-race-condition", "offensive-toctou",
			"competition-race-condition-state-drift", "hunt-fintech-graphql",
			"meme-coin-audit", "web3-audit",
		},
	},
	{
		Phase: "7 · 接口 / GraphQL / 影子 API",
		Skills: []string{
			"hunt-graphql", "offensive-graphql", "hunt-shadow-api",
			"hunt-schema-enumeration", "api-security", "api-recon",
			"offensive-api-security", "offensive-api-abuse",
			"competition-graphql-rpc-drift", "cld-api", "cld-gql", "cld-ws",
		},
	},
	{
		Phase: "8 · 上传 / 文件 / 执行链",
		Skills: []string{
			"hunt-file-upload", "offensive-file-upload", "phpinfo-to-rce",
			"flask-werkzeug-attack", "hunt-exceptional-conditions",
		},
	},
	{
		Phase: "9 · 框架 / CMS 专项",
		Skills: []string{
			"hunt-wordpress", "wordpress-plugin-hunt", "wordpress-cors-xmlrpc-rce-chain",
			"wordpress-full-compromise", "wp-plugin-cve-hunt", "wp-plugin-automation",
			"wp-plugin-rest-auth-bypass", "wp-mass-recon", "deep-invade",
			"cors-credential-wordpress", "hunt-springboot", "hunt-nextjs",
			"hunt-nodejs", "hunt-nestjs", "hunt-django", "hunt-fastapi",
			"hunt-laravel", "hunt-aspnet", "hunt-sharepoint",
			"competition-web-runtime", "competition-runtime-routing",
			"competition-websocket-runtime", "competition-template-render-path",
			"competition-queue-worker-drift",
		},
	},
	{
		Phase: "10 · 云 / 容器 / 供应链",
		Skills: []string{
			"hunt-cloud-misconfig", "offensive-cloud", "cloud-iam-deep",
			"hunt-k8s", "offensive-k8s-attacks", "offensive-container-escape",
			"docker-privesc", "hunt-cicd", "offensive-cicd-pipeline",
			"offensive-cicd-secrets", "offensive-supply-chain",
			"offensive-dependency-confusion", "supply-chain-attack-recon",
			"competition-cloud-metadata-path", "competition-ssrf-metadata-pivot",
			"competition-container-runtime", "competition-k8s-control-plane",
			"firebase-supabase-attack", "hunt-firebase", "hunt-supabase",
			"s3-minio-content-type-xss", "cld-audit", "cld-iam", "cld-deps",
			"cld-supply", "cld-docker", "cld-k8s", "cld-biz", "cld-oauth",
			"cld-jwt", "cld-fuzz",
		},
	},
	{
		Phase: "11 · 身份基础设施",
		Skills: []string{
			"m365-entra-attack", "okta-attack", "exchange-owa-attack",
			"hunt-ntlm-info", "zimbra-attack", "enterprise-vpn-attack",
			"vmware-vcenter-attack", "iot-camera-recon", "scada-hikvision-isapi",
			"competition-oauth-oidc-chain", "competition-jwt-claim-confusion",
			"competition-mailbox-abuse",
		},
	},
	{
		Phase: "12 · 内网 / 域（外网打进去之后）",
		Skills: []string{
			"offensive-active-directory", "offensive-windows-privesc",
			"offensive-linux-privesc", "offensive-lateral-movement",
			"offensive-netexec", "offensive-network-attacks",
			"offensive-persistence", "offensive-initial-access",
			"tun-fscan", "tun-gogo", "tun-lateral", "tun-relay", "tun-shell",
			"tun-webshell", "tun-chisel", "tun-frp", "tun-suo5",
			"competition-kerberos-delegation", "competition-lsass-ticket-material",
			"competition-relay-coercion-chain", "competition-windows-pivot",
			"competition-identity-windows", "competition-linux-credential-pivot",
			"competition-ad-certificate-abuse", "competition-dpapi-credential-chain",
		},
	},
	{
		Phase: "13 · 绕过 / 反检测",
		Skills: []string{
			"offensive-waf-bypass", "offensive-mitigations",
			"offensive-crypto-attacks", "hunt-metrics-exposure",
			"hunt-misc", "offensive-fast-checking", "offensive-bug-identification",
			"hunt-llm-ai", "llm-prompt-injection", "hunt-rag-vector",
			"hunt-mcp-security", "offensive-ai-security",
			"competition-prompt-injection",
		},
	},
	{
		Phase: "14 · 串联 / 验证 / 交付",
		Skills: []string{
			"cross-attack-chains", "attack-chain", "attack-chain-2",
			"triage-validation", "offensive-reporting", "redteam-report-template",
			"report-writing", "bugcrowd-reporting", "evidence-hygiene",
			"net-report", "lab-report", "mid-engagement-ir-detection",
			"src-hunter", "shiyi-pentest-gate", "shiyi-pentest-gate-2",
			"shiyi-executor", "shiyi-executor-2", "bb-local-toolkit",
			"hunt-dispatch", "agent-reach", "ctf-osint", "ctf-forensics",
			"ctf-crypto", "ctf-misc", "ctf-reverse", "ctf-pwn",
		},
	},
}

// specificTerms 具体技术名词表。
//
// 只有 query 里出现这些词，才认为这是一个「具体任务」，热项层才有意义
// （「WordPress 插件漏洞」→ WP 技能排第一）。
// 若 query 只有「渗透/打站/找漏洞/测试」这类泛动词，说明是泛任务，
// 此时不该有热项——否则「漏洞」这个泛词会把 wp-plugin-cve-hunt 顶到第一位，
// 把人工排好的「总纲→侦察→注入」顺序冲掉。
var specificTerms = []string{
	"sql", "nosql", "xss", "ssrf", "csrf", "xxe", "ssti", "rce", "idor",
	"jwt", "oauth", "saml", "graphql", "grpc", "websocket", "cors", "ldap",
	"wordpress", "wp", "drupal", "spring", "shiro", "fastjson", "log4j",
	"thinkphp", "laravel", "django", "fastapi", "nextjs", "nestjs",
	"nodejs", "aspnet", "sharepoint", "tomcat", "weblogic", "nginx",
	"apache", "firebase", "supabase", "s3", "oss", "bucket", "k8s",
	"kubernetes", "docker", "iam", "cicd", "saml", "okta", "entra", "m365",
	"exchange", "owa", "zimbra", "vcenter", "citrix", "fortinet",
	"上传", "越权", "注入", "反序列化", "文件包含", "目录穿越", "命令执行",
	"代码执行", "支付", "订单", "优惠券", "回调", "竞态", "并发", "爆破",
	"撞库", "验证码", "登录框", "后台", "接口", "子域", "端口", "指纹",
	"凭证", "密钥", "缓存", "走私", "重定向", "接管", "点击劫持",
	"域控", "横向", "提权", "kerberos", "票据", "ntlm", "smb", "ad",
	"apk", "安卓", "ios", "frida", "脱壳", "逆向",
	"ctf", "靶场",
}

// isSpecificTask 判断任务是否包含具体技术名词（而非只有泛动词）。
func isSpecificTask(q string) bool {
	q = strings.ToLower(q)
	for _, t := range specificTerms {
		if strings.Contains(q, t) {
			return true
		}
	}
	return false
}

// webPhaseSkillNames 按【阶段轮转】摊平 Web 域技能名（去重）。
//
// 两个约束同时要满足：
//  1. 泛任务（「渗透网站」）要横跨各阶段，不能前 8 篇全是流程总纲；
//  2. 具体任务（「接口越权」）要精准落到 hunt-idor，不能被轮转顺序挤掉。
//
// 做法：具体任务先排热项（关键词分数 ≥ 20），再按阶段轮转；
// 泛任务跳过热项层，直接走人工排好的阶段轮转顺序。
func webPhaseSkillNames(scored map[string]int, specific bool) []string {
	var hot []string
	seen := map[string]bool{}
	if specific && len(scored) > 0 {
		for _, g := range webSkillGroups {
			for _, n := range g.Skills {
				// 门槛 20：只认「技能名或描述整词命中」，纯子串擦边不算热。
				if seen[n] || scored[n] < 20 {
					continue
				}
				seen[n] = true
				hot = append(hot, n)
			}
		}
		hot = sortByScore(hot, scored)
	}

	maxLen := 0
	for _, g := range webSkillGroups {
		if len(g.Skills) > maxLen {
			maxLen = len(g.Skills)
		}
	}
	out := append([]string{}, hot...)
	for round := 0; round < maxLen; round++ {
		for _, g := range webSkillGroups {
			if round >= len(g.Skills) {
				continue
			}
			n := g.Skills[round]
			if seen[n] {
				continue
			}
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}
// sortByScore 按关键词分数稳定降序；分数相同保持原序。
func sortByScore(names []string, scored map[string]int) []string {
	out := make([]string, len(names))
	copy(out, names)
	// 插入排序：技能表只有几十项，且要稳定，不值得引 sort 包再包一层。
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && scored[out[j]] > scored[out[j-1]]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}
// webDomainCatalog 生成按阶段分组的完整编目文本（给模型看的清单）。
func webDomainCatalog() string {
	var b []byte
	b = append(b, "\n【Web / 渗透技能编目（全部已启用，按攻击阶段分组）】\n"...)
	b = append(b, "执行时按当前所处阶段，用 Skill 工具按名字加载对应技能即可，不需要问我。\n"...)
	for _, g := range webSkillGroups {
		b = append(b, "\n["+g.Phase+"]\n  "...)
		for i, n := range g.Skills {
			if i > 0 {
				b = append(b, ", "...)
			}
			b = append(b, n...)
		}
		b = append(b, "\n"...)
	}
	return string(b)
}