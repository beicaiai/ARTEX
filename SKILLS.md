# 内置技能包说明（本压缩包自带）

本 ARTEX 包**已内置 431 个技能**，安装后无需再上传任何 skill.zip。

## 数量与来源

| 项 | 值 |
| --- | --- |
| 技能目录 | 431 个（`skills\`，每个含 SKILL.md） |
| 技能文件 | 534 个 SKILL.md（含子技能） |
| 体积 | 38.0 MB |
| 格式 | agentskills.io 标准（YAML frontmatter + Markdown） |
| 来源 | 技能合集包（与本机 `.dsh/skills` 同源，去重后 431 个独立技能） |

## 覆盖领域

- **Web / API 渗透**：sqli、xss、ssrf、idor、csrf、jwt、oauth、saml、race-condition、file-upload、deserialization、prototype-pollution、cache-poison、http-smuggling、graphql、grpc、websocket 等
- **侦察与资产测绘**：subdomain-enumeration、web2-recon、asn-infrastructure-mapping、origin-ip-discovery、vhost-enumeration、visual-recon、osint-methodology
- **红队 / 内网**：offensive-active-directory、offensive-lateral-movement、offensive-privesc（windows/linux）、offensive-persistence、offensive-c2-frameworks、offensive-edr-evasion、offensive-phishing、offensive-data-exfiltration
- **逆向 / 破解**：ida-reverse、radare2、reverse-engineering、asm-analysis、apk-reverse、js-reverse、firmware-pentest、binary-diff、patch-diff-exploit、pwn-chain、linker-fake-load-unwrapper、xigong-funk-hikari、yingan-tuoxiu
- **游戏安全**：game-hacking（内存读写/Hook/自瞄/ESP 全链路）
- **CTF**：ctf-web/pwn/reverse/crypto/forensics/misc/malware/osint/ai-ml + 63 个 competition-* 子技能
- **云 / 容器 / K8s**：offensive-cloud、offensive-k8s-attacks、offensive-container-escape、cloud-iam-deep
- **无线 / 硬件**：offensive-wifi、offensive-wpa2-psk、offensive-bluetooth-ble、offensive-zigbee-thread-matter、offensive-iot
- **AI / LLM 安全**：llm-prompt-injection、hunt-llm-ai、hunt-rag-vector、hunt-mcp-security
- **报告 / 文档**：report-writing、redteam-report-template、triage-validation、evidence-hygiene、office-*

## 上传技能包（本版已优化）

原来「直接安装不成功」的两个原因都修了：

1. **尺寸上限太小**：旧限制是 zip≤20MB / 解压后≤100MB / 单文件≤20MB / ≤4000 文件。
   技能合集动辄 40–80MB、3000+ 文件，直接被判超限。现放宽到
   **zip≤256MB / 解压后≤1GB / 单文件≤64MB / ≤30000 文件**（压缩炸弹仍被总量与压缩比挡住）。
2. **只认一个 SKILL.md**：旧逻辑只装「最浅的那一个」技能，包里其余技能静默丢弃。
   现在**遍历压缩包内每一个 SKILL.md，逐个安装**；同名自动加 `-2`/`-3`，
   内层技能的文件不会被外层重复拷贝，外层 README 也不会漏进技能目录。
   `?overwrite=true` 时覆盖首个同名目标。

上传方式：Web「系统 → Skill」→ 上传压缩包（POST `/api/skills/upload`）。

## 本机运行验证

- `skill.LoadDir` 实测加载 **431** 个技能，0 个缺 instructions
- `go test ./server -run TestSkillZipPack`：3/3 通过（多技能安装 / 同名改名 / 嵌套不重复）

---

## 技能自动装配（2026-12 更新）

### 目标
操作员给一个任务（"渗透网站""给我打这个站""接口有越权"），系统**自己判断**该用哪些
技能、**自己把方法论正文注入**模型上下文。不需要手动点、不需要一个个加载。

### 两层路由

**第一层：作战域识别**（`app/agent/taskdomain.go`）

按任务语义判定作战域，命中即按该域编排装配：

| 域 | 触发示例 |
| --- | --- |
| Web / API 渗透 | 渗透、打站、挖洞、网站、后台、注入、XSS、越权、接口、支付、上传 |
| 内网 / 域渗透 | 内网、域控、横向、提权、Kerberos、票据、SMB |
| 信息收集 | 信息收集、子域、指纹、测绘、端口、OSINT |
| 移动端 | APK、安卓、iOS、小程序、Frida、抓包 |
| 云 / 容器 | S3、桶、K8s、Docker、IAM、AK/SK |
| 免杀 / C2 | 免杀、EDR、Shellcode、Loader、持久化 |
| 无线 | WiFi、握手包、蓝牙、RFID |
| 报告 | 写报告、CVSS、复盘、定级 |
| 逆向 | 逆向、脱壳、反编译（保留但不作为重点） |
| CTF | CTF、靶场、解题 |

一个任务可同时命中多个域（"内网渗透"同时命中 Web + 内网），两边方法论都给。

**第二层：Web 域 15 阶段编目**（`app/agent/webcatalog.go`）

Web 域技能太多（230+），全部塞正文会吃爆上下文。做法：

1. **阶段间轮转** — 保证泛任务前几篇横跨所有阶段，不会全是"流程总纲"
2. **阶段内按关键词分数排序** — 保证具体任务精准落点（"WordPress 插件"→ WP 技能排第一）
3. **热项门槛 20** — 只认技能名或描述整词命中，避免"渗透"这类泛词把几十个技能全拉成热项
4. **完整编目随注入下发** — 模型看到 15 个阶段的全部技能名，按需用 Skill 工具取

### 预算

| 项 | 值 |
| --- | --- |
| 单轮最多技能 | 8 篇 |
| 总预算 | 22,000 字 |
| 单篇上限 | 5,500 字 |
| 大纲触发阈值 | 4,000 字 |

超过阈值的技能**不硬截断**，改走**大纲模式**（`app/agent/skilloutline.go`）：
保留全部 Markdown 标题层级 + 每节首行摘要，上限 1,800 字。模型拿到完整方法论地图，
知道有哪些阶段、每步干什么，需要细节时用 Skill 工具取全文。同等预算下信息密度远高于截断。

### 实测（9 类任务，全部命中）

| 任务 | 装配结果 |
| --- | --- |
| 渗透网站 | wstg-web-pentest, ctf-web, competition-web-runtime, web-enumeration, recon-playbook, hunt-source-leak, hunt-auth-bypass, hunt-sqli |
| 给我打这个站 | wstg, recon-playbook, hunt-source-leak, hunt-auth-bypass, hunt-sqli, hunt-http-smuggling, hunt-business-logic, hunt-graphql |
| 这个站有 SQL 注入 | hunt-sqli, net-sqli, hunt-nosqli, hunt-html-injection, offensive-jwt, pentest-tools |
| 目标有个登录框，试试能不能进后台 | hunt-auth-bypass, hunt-broken-function-level-auth, wp-plugin-rest-auth-bypass, api-noauth-hunt, hunt-spa-api, hunt-oauth |
| 内网渗透 | offensive-lateral-movement, offensive-active-directory, wstg, offensive-windows-privesc, offensive-linux-privesc, password-spray-methodology |
| WordPress 站有插件漏洞拿 shell | wordpress-cors-xmlrpc-rce-chain, wordpress-plugin-hunt, hunt-wordpress, wordpress-full-compromise, cors-credential-wordpress, wp-plugin-cve-hunt, wp-plugin-automation |
| 接口有越权，能读别人数据 | offensive-idor, hunt-spa-api, hunt-api-misconfig, offensive-api-security, hunt-idor, api-noauth-hunt, unauth-api-flow-hijack, hunt-shadow-api |
| CTF 的 Web 题，给了个上传点 | ctf-web, competition-web-runtime, wstg, ctf-pwn, ctf-writeup, ctf-reverse, ctf-osint, ctf-crypto |
| 这个 APK 要脱壳 | apk-redteam-pipeline, apk-reverse |

### CTF 也算网络安全

CTF 的 Web 题就是真实 Web 攻击技术（注入、反序列化、JWT、SSTI），已并入 Web 域编目：
`ctf-web` 在流程总纲阶段，`ctf-osint/forensics/crypto/misc/reverse/pwn` 在交付阶段。
打 CTF Web 题会同时拿到 hunt-* 实战技能和 ctf-* 竞赛技能。

### 可见性绑定

`agent_skill_visibility` 表 8 个核心 agent（auto / pentest / worker / planner /
mainagent / goals / reporter / retester）各绑定 431 个技能，全部 `enabled=true`。
无可见性绑定的 agent 拿不到任何技能。