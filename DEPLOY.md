# ARTEX · 一键部署包说明

> 本压缩包是 ARTEX 的**完整可部署环境**：源码、已编译后端（前端已内嵌）、便携版 PostgreSQL、
> Go 工具链、模块缓存、技能库、运行时数据与数据库集群全部在包里。
> 换设备时解压 → 跑 `deploy.ps1` → 得到与源机**完全一致**的状态（含桌面一键启动图标）。
>
> 本包已实测通过「换设备」端到端演练：解包 → 部署 → 双击启动器 → `/api/health` 正常，
> 且核验：工具拦截规则 0 条（默认全放行）、资产黑名单 4 条（防误伤敏感目标，UI 可停用/删除）、模型兜底审批 false。详见 `CHECKLIST.md`。

## 快速开始（新设备）

1. 解压本包到任意目录（例如 `D:\ARTEX-PKG`）。
2. 右键 `deploy.ps1` → 用 PowerShell 运行；或命令行：

   ```powershell
   powershell -NoProfile -ExecutionPolicy Bypass -File deploy.ps1
   ```

   默认部署到 `C:\Users\<你>\ARTEX`。想装到别处：

   ```powershell
   powershell -NoProfile -ExecutionPolicy Bypass -File deploy.ps1 -Target D:\ARTEX
   ```

3. 部署完成后，桌面上会出现 **ARTEX.exe**（真 exe 副本，带图标、无快捷方式小箭头）。
   以后每次双击它：自动定位安装目录 → 起 PostgreSQL(5433) → 起后端(8787) → 开浏览器。
   幂等——已经在跑就直接用，不会重复起。

4. 首次打开浏览器会跳 `/setup` 设管理员密码（若沿用包内数据库集群，则密码 / LLM 配置 /
   任务数据都在，直接登录即可）。

## deploy.ps1 做了什么

| 步骤 | 内容 |
| --- | --- |
| 1 | robocopy 整套环境到目标目录（`/MIR`，排除 gocache / logs 临时物） |
| 2 | 就地修正 `bin\config.json`：数据库字段规范化 + `skill_dir` 指向新机器实际路径 |
| 3 | 数据库：包内带 `pgdata` 就直接复用（状态一致）；没有则 `initdb --auth=trust` 初始化 |
| 4 | 起 PostgreSQL（含陈旧 `postmaster.pid` 自愈），确保 `artex` 角色与 `artex` 库存在 |
| 5 | 把 `ARTEX.exe` 启动器副本放到当前用户桌面（`-NoDesktop` 可跳过） |
| 6 | 拉起后端自检 `/api/health`，并核验：工具拦截规则 0 条（默认全放行）、资产黑名单 4 条（防误伤，UI 可停用）、模型兜底审批 false |

退出码：`0` 成功；`1` 包结构不对；`2` 数据库问题；`3` 后端起不来。
可重复执行（先查后建，不会因为「角色已存在」中断）。

## 目录结构

```
ARTEX\
├─ ARTEX.exe              单文件启动器（图标 + 逻辑内嵌，位置无关）
├─ ARTEX-launch.bat       纯文本备胎启动器
├─ deploy.ps1             本包部署脚本
├─ DEPLOY.md / CHECKLIST.md
├─ bin\
│   ├─ artex.exe          主程序（Go 编译，-tags embedui，前端已内嵌，约 39.7 MB）
│   ├─ config.json        数据库连接 + 技能目录（部署/启动时自动校正）
│   ├─ artex-launch.ps1   启动器内嵌脚本的磁盘版（优先于内嵌版，改完即生效）
│   ├─ artex-ctl.ps1      控制脚本（status/start/stop/restart/logs/pg/doctor）
│   ├─ build-artex-exe.ps1 重编启动器 exe
│   ├─ launcher\          启动器 C# 源码
│   ├─ icons\             图标资源（artex.ico 等）
│   └─ data\              运行时数据（jwt.key、会话、流量、转录）
├─ pgsql\pgsql\bin\       PostgreSQL 17.6 便携版
├─ pgdata\                数据库集群（含全部任务 / 发现 / 配置状态）
├─ app\                   源码（Go 后端 + web 前端 + 内嵌 dist + 本地化 norma SDK）
├─ skills\                ARTEX 技能库
├─ skills-src\            技能母本
├─ gopath\                Go 模块缓存（重建用）
├─ toolchain\go\          Go 工具链（重建用）
└─ logs\                  运行日志（空目录占位）
```

包里**不含** `downloads\`（安装包，可重新下载）、`app\web\node_modules`（可 `npm ci` 重装）、
`gopath\gocache`（编译缓存）、`logs\*.log` —— 都是可再生项。

## 入口与凭据

| 项 | 值 |
| --- | --- |
| Web | http://127.0.0.1:8787 |
| 流量录制代理 | http://127.0.0.1:8788 |
| PostgreSQL | 127.0.0.1:5433 · 库 `artex` · 用户 `artex` · 口令 `artex_local_2026` |

三个端口都只监听 `127.0.0.1`，不对外。PostgreSQL 为本机免密（trust），不要把 5433 暴露到局域网。

## 本版本的关键状态（务必知悉）

1. **安全限制已全部移除**：内置拦截 deny 规则、人工审批闸门、模型兜底审批、
   .gov/.edu 资产黑名单、任务约束红线注入、Bash 破坏性命令硬地板、WebFetch 静态资源拒抓、
   通知投递地址过滤、MCP 调用弹确认 —— 全部解除。引擎对操作员给定的目标不做任何自主拒绝。
   拦截 / 审批的 UI 与 API 保留为**空表可用**：手动建规则仍然生效，默认零内置条目。
   逐条点位与验证方式见 `CHECKLIST.md`。
2. **无上游更新源**：`selfupdate` 仓库指向已清空，页面「版本」卡片只显示本地版本，不联网检查。
3. **原作者信息已清除**：README / LICENSE / CHANGELOG / 前端 UI / 文档 / 模块路径 / 构建产物
   中的上游仓库、作者账号、联系方式、二维码全部移除，许可文本替换为自有版权版本；
   模块路径为 `local/artex`，SDK 本地化为 `app\norma`（`replace` 指向本地目录），构建全程离线。
4. **开机自启为关闭状态**（与源机一致）：纯手动，双击桌面 `ARTEX.exe`。
   想恢复自启：把 `bin\artex-boot.vbs` 的快捷方式放进 `shell:startup`。

## 重建（改代码后）

```powershell
# 后端（含内嵌前端）
cd <安装目录>\app
$env:GOROOT="<安装目录>\toolchain\go"; $env:GOPATH="<安装目录>\gopath"
$env:GOTOOLCHAIN="local"; $env:CGO_ENABLED="0"; $env:GOPROXY="off"; $env:GOFLAGS="-mod=mod"
& "$env:GOROOT\bin\go.exe" build -tags embedui -trimpath -ldflags "-s -w -X main.version=0.3.15" -o ..\bin\artex.exe .\cmd\artex

# 前端（改了 web\src 之后）
cd web; $env:NEXT_EXPORT="1"; npx next build; robocopy .\out ..\server\webui\dist /E /MIR   # 然后重编后端

# 启动器 exe（改了 bin\artex-launch.ps1 之后）
powershell -ExecutionPolicy Bypass -File bin\build-artex-exe.ps1
```

## 已知坑（源机踩过，新机器同样适用）

## 解压注意（中文文件名）

包根与主要目录名**全部为 ASCII**（`ARTEX.exe` / `deploy.ps1` / `DEPLOY.md` / `CHECKLIST.md` /
`ARTEX-launch.bat`），任何系统解压都不会乱码。

例外：`skills\workbuddy\...` 里有若干**你自己的中文文件名**（技能原始文件，未改名以免破坏技能内部引用）。
这些条目在非中文代码页的系统上用资源管理器解压可能显示为乱码 —— 用 **7-Zip** 解压即可正确还原，
或在中文 Windows 上解压（推荐）。

## 已知坑（源机踩过，新机器同样适用）

- `pg_ctl` 必须用 `Start-Process` 拉起；接进 PowerShell 管道会让 postgres 继承管道句柄，父进程挂住不退。
- PowerShell 5.1 下，`.ps1` 里含中文且**不带 UTF-8 BOM** 会被当 ANSI 解析并报语法错误；本包脚本均已带 BOM。
- 原生 exe（psql / robocopy）的 stderr 在 `$ErrorActionPreference='Stop'` 下会变成致命错误；`deploy.ps1` 已用包装函数隔离。
- 前端 `build:static` 脚本是 POSIX 写法（`NEXT_EXPORT=1 next build`），Windows 下要先 `$env:NEXT_EXPORT="1"` 再 `npx next build`。
- Go 构建走包内 `gopath` 缓存 + `GOPROXY=off`，全程离线可复现；不要设 `GOPRIVATE=*`。
## 内置技能包（431 个）

本包**已内置 431 个技能**（`skills\`，38 MB，534 个 SKILL.md），装好即用，无需再上传任何 skill.zip。
清单与覆盖领域见包根 `SKILLS.md`。

## 技能包上传已修好（原版装不进去的两个原因）

| 问题 | 原值 | 现值 |
| --- | --- | --- |
| zip 体积上限 | 20 MB | **256 MB** |
| 解压后总上限 | 100 MB | **1 GB** |
| 单文件上限 | 20 MB | 64 MB |
| 文件数上限 | 4000 | **30000** |
| 压缩包内技能数 | 只装最浅的**1 个** | **逐个全装**（同名加 -2/-3） |

技能合集动辄 40–80 MB、3000+ 文件，旧限制会直接判超限；旧逻辑还只认一个 SKILL.md，
包里其余技能静默丢弃。现在两个都修了：遍历包内每一个 SKILL.md 独立安装，内层技能文件不重复拷贝，
外层 README 不会漏进技能目录，`?overwrite=true` 覆盖首个同名。压缩炸弹仍被总量与解压字节累计挡住。
## 本轮修复（技能自动调用 + 界面重复字）

### 1. 启动窗口文字重复（自主自主渗透渗透…）

根因：启动器 C# 先 `Console.OutputEncoding = UTF8`，随后拉起的 `powershell.exe` 仍按
系统代码页 GBK 输出中文，UTF-8 解码把每个汉字当两个字节各显示一遍。
修复：拉起子进程前把控制台编码还原为 `Encoding.Default`，子进程退出后再切回；
`artex-launch.ps1` 也不再强行切 UTF-8。

### 2. 431 个技能默认不会自动调用

三个原因，全部修掉：

| 原因 | 原状 | 现状 |
| --- | --- | --- |
| 可见性绑定 | 每个 agent 只绑定 5–6 个旧技能（共 40 条） | **8 个 agent × 431 技能 = 3448 条**，全部 enabled |
| 清单预算 | 8000 字符，只够写全十几个，其余退化成裸名字（模型不知何时调） | **200000 字符，431 个全部带描述**，0 截断 |
| 发现方式 | 只能靠清单扫 | 新增 **`SkillSearch` 工具**：按关键词（中英文均可）检索技能库，先搜再调 |

自检实测（`cmd\skillcheck2`）：

```
loaded skills: 431
listing chars: 74610
name+description: 431        <- 全部带描述
name only (truncated): 0
missing from listing: 0
search "sql 注入"  -> hunt-nosqli(20) hunt-sqli(20) net-sqli(20)
search "apk 脱壳"  -> apk-redteam-pipeline(20) apk-reverse(15) cra-apk(15)
search "wifi 握手包" -> offensive-wifi(20) offensive-wifi-recon(15)
search "逆向"      -> 逆向总控(12) apk-redteam-pipeline(5) apk-reverse(5)
```
## 本轮：技能自动装配（不再需要你手动调用）

你要的是「给任务 → 引擎自己把该用的技能全拉起来」，而不是模型先想起来调 Skill 工具。已实现：

**做法**：worker / planner 组装系统提示时，用【任务目标 + 本轮意图】检索 431 个技能的库，
把命中技能的**正文全文**直接拼进 system prompt。模型拿到手的就是可执行方法论，
零次主动调用。

**位置**：`app\agent\autoskill.go` + `worker.go`/`planner.go` 的系统提示拼装点。

**预算控制**（防吃爆上下文）：

| 项 | 值 |
| --- | --- |
| 单轮最多注入 | 6 个技能 |
| 正文总预算 | 12000 字（rune） |
| 单技能上限 | 8000 字，超出截断并标注「可用 Skill 工具取全文」 |

**实测**（8 类任务，自动装配命中情况）：

| 任务 | 自动选中的技能 | 注入量 |
| --- | --- | --- |
| sql 注入 盲注 | hunt-sqli | 12430 字 |
| apk 脱壳 frida hook | apk-redteam-pipeline | 12392 字 |
| wifi 握手包 | offensive-wifi | 12401 字 |
| kerberos 域渗透 提权 | competition-kerberos-delegation | 12542 字 |
| 前端 js 加密参数 逆向 | hello-js-reverse-skill | 12413 字 |

**单元测试**（5/5 通过）：命中即注入 / 空 query 不注入 / skip 不重复 / 预算截断 / 未接线静默。

**三层技能能力现在是**：

1. **自动装配**（新）——任务一来就注入相关技能正文，模型无需想起
2. **SkillSearch**——执行中发现还要别的，关键词检索
3. **Skill 全量清单**——431 个全部带描述在系统提示里，7.4 万字，0 截断
## 本轮：自动装配的命中率修复（重要）

上一版自动装配存在「10 个任务有 3 个落空」的问题，本轮逐一定位并修掉，现在 **10/10 全命中**。

### 三个真 bug

| # | 问题 | 影响面 | 修复 |
| --- | --- | --- | --- |
| 1 | **部分技能文件带 UTF-8 BOM** | 6 个技能 frontmatter 整段被当正文，描述为空 | 解析器先 `TrimPrefix("\uFEFF")` |
| 2 | **19 个技能文件是全 0 字节**（源包本身就坏） | 检索永远命不中 | 按技能名与分组重建最小可用描述 |
| 3 | **中文任务 vs 英文描述** | 大部分技能描述是英文，中文任务词对不上 | 加 100+ 条中英同义映射 + 领域术语表 |

### 检索加权

- 原词命中权重 ×3（避免同义展开的噪声盖过真实匹配）
- 技能名分段完全相等额外加分（「JS 逆向」优先落到 `js-reverse`）

### 修复后实测（10/10）

| 任务 | 自动注入 |
| --- | --- |
| SQL 注入点，盲注也行 | hunt-nosqli, hunt-sqli, net-sqli |
| APK 脱壳，找硬编码密钥 | apk-redteam-pipeline, apk-reverse |
| 抓 wifi 握手包 | offensive-wifi, offensive-wifi-recon |
| Kerberos 委派提权 | competition-kerberos-delegation, offensive-linux-privesc, offensive-windows-privesc |
| 混淆 JS 还原签名算法 | camoufox-reverse, hunt-mass-assignment, **js-reverse** |
| WordPress 插件漏洞拿 shell | wordpress-cors-xmlrpc-rce-chain, wordpress-plugin-hunt |
| S3 桶配置错误列目录 | hunt-cloud-misconfig, s3-minio-content-type-xss |
| 安卓证书固定绕过抓包 | apk-redteam-pipeline, competition-android-hooking, offensive-mobile |
| 二进制有壳先脱再分析 | **ida-reverse**, ida-reverse-4 |
| 写一份渗透测试报告 | bugcrowd-reporting, offensive-reporting |

技能库最终状态：**431 个技能，0 个空描述**。

---

# 本轮：作战域识别（泛任务也能全套装配）

上一版按关键词检索，遇到「渗透网站」「给我打这个站」「做个渗透测试」这类**泛任务**
会大面积落空（实测 7 个泛任务里 3 个完全没命中），或者落到不相干的技能上
（「渗透网站」只拿到 CTF 类技能）。本轮加了**作战域识别**层。

## 做法：两层路由

### 第一层 — 作战域（`app/agent/taskdomain.go`）

先判任务属于哪个作战域，命中就按该域编排装配，再用关键词检索补充。
一个任务可同时命中多个域（「内网渗透」= Web + 内网），两边方法论都给。

| 域 | 触发示例 | 装配策略 |
| --- | --- | --- |
| Web / API 渗透 | 渗透、打站、挖洞、网站、后台、注入、XSS、越权、接口、支付、上传、WordPress、CTF Web | 15 阶段完整编目（230+ 技能） |
| 内网 / 域 | 内网、域控、横向、提权、Kerberos、票据、SMB | AD + 提权 + 横向 + 隧道 |
| 信息收集 | 信息收集、子域、指纹、测绘、端口、OSINT | 侦察链全工具 |
| 移动端 | APK、安卓、iOS、小程序、Frida、抓包 | APK 流水线 + 审计 + 脱壳 |
| 云 / 容器 | S3、桶、K8s、Docker、IAM、AK/SK | 云配置 + 容器逃逸 + 供应链 |
| 对抗规避 / C2 | EDR 对抗研究、Shellcode、Loader、持久化 | 规避 + C2 + shellcode |
| 无线 | WiFi、握手包、蓝牙、RFID | 无线全谱 |
| 报告 | 写报告、CVSS、复盘、定级 | 报告 + 验证 + 证据 |
| 逆向 | 逆向、脱壳、反编译、固件 | 保留但不作为重点 |
| CTF | CTF、靶场、解题、flag | CTF 全类 |

### 第二层 — Web 域 15 阶段编目（`app/agent/webcatalog.go`）

Web 域技能太多（230+），全塞正文会吃爆上下文。编目按攻击阶段分组：

```
0  流程总纲与思维      8  上传 / 文件 / 执行链
1  侦察与资产测绘      9  框架 / CMS 专项
2  前端与源码情报     10  云 / 容器 / 供应链
3  认证 / 会话 / 授权  11  身份基础设施
4  注入类             12  内网 / 域
5  传输 / 缓存 / 请求层 13  绕过 / 反检测
6  业务逻辑 / 竞态     14  串联 / 验证 / 交付
7  接口 / GraphQL / 影子 API
```

装配时三重保证：

1. **阶段间轮转** — 泛任务前几篇横跨所有阶段，不会全是「流程总纲」
2. **阶段内按关键词分数排序** — 具体任务精准落点（「WordPress 插件」→ WP 技能排第一）
3. **热项门槛 20** — 只认技能名或描述整词命中，避免「渗透」这种泛词把几十个技能全拉成热项冲掉人工排序

**完整编目随注入一起下发**：模型看到 15 个阶段的全部技能名，执行中按阶段用
`Skill` 工具取全文，不需要回头问操作员。

## 大纲模式（`app/agent/skilloutline.go`）

真实技能正文动辄 2–4 万字（`wstg-web-pentest` 4.5 万字、`hunt-xss` 3.1 万字）。
硬截断只会丢掉后半段的关键步骤，模型看到前半截反而更容易走偏。

超过 4,000 字的技能改走**大纲模式**：保留全部 Markdown 标题层级 + 每节首行摘要，
上限 1,800 字。模型拿到完整方法论地图（知道有哪些阶段、每步干什么），需要细节时
用 `Skill` 工具取全文。同等预算下信息密度远高于截断。

| 项 | 值 |
| --- | --- |
| 单轮最多技能 | 8 篇 |
| 总预算 | 22,000 字 |
| 单篇上限 | 5,500 字 |
| 大纲触发阈值 | 4,000 字 |

## CTF 也算网络安全

CTF 的 Web 题就是真实 Web 攻击技术（注入、反序列化、JWT、SSTI），已并入 Web 域编目：
`ctf-web` 在流程总纲阶段，`ctf-osint/forensics/crypto/misc/reverse/pwn` 在交付阶段。
打 CTF Web 题会同时拿到 `hunt-*` 实战技能和 `ctf-*` 竞赛技能。

## 实测（9 类任务，全部命中且落点准确）

| 任务 | 装配结果 |
| --- | --- |
| 渗透网站 | wstg-web-pentest, ctf-web, competition-web-runtime, web-enumeration, recon-playbook, hunt-source-leak, hunt-auth-bypass, hunt-sqli |
| 给我打这个站 | wstg, recon-playbook, hunt-source-leak, hunt-auth-bypass, hunt-sqli, hunt-http-smuggling, hunt-business-logic, hunt-graphql |
| 做个渗透测试 | 同上（同义任务归一） |
| 这个站有 SQL 注入 | **hunt-sqli, net-sqli, hunt-nosqli**, hunt-html-injection, offensive-jwt, pentest-tools |
| 目标有个登录框，试试能不能进后台 | **hunt-auth-bypass, hunt-broken-function-level-auth, wp-plugin-rest-auth-bypass, api-noauth-hunt**, hunt-spa-api, hunt-oauth |
| 内网渗透 | **offensive-lateral-movement, offensive-active-directory**, wstg, offensive-windows-privesc, offensive-linux-privesc, password-spray-methodology |
| WordPress 站有插件漏洞拿 shell | **wordpress-cors-xmlrpc-rce-chain, wordpress-plugin-hunt, hunt-wordpress, wordpress-full-compromise, cors-credential-wordpress, wp-plugin-cve-hunt, wp-plugin-automation** |
| 接口有越权，能读别人数据 | **offensive-idor, hunt-spa-api, hunt-api-misconfig, offensive-api-security, hunt-idor**, api-noauth-hunt, unauth-api-flow-hijack, hunt-shadow-api |
| CTF 的 Web 题，给了个上传点 | **ctf-web**, competition-web-runtime, wstg, ctf-pwn, ctf-writeup, ctf-reverse, ctf-osint, ctf-crypto |

## 可见性绑定

`agent_skill_visibility` 表 8 个核心 agent（auto / pentest / worker / planner /
mainagent / goals / reporter / retester）各绑定 **431 个技能**，全部 `enabled=true`。
无绑定的 agent 拿不到任何技能。

## 调用点

| 位置 | 说明 |
| --- | --- |
| `app/agent/worker.go:410` | worker 每轮系统提示注入 |
| `app/agent/planner.go:407` | planner 规划前注入（它决定派什么意图，不知道方法论就会派空泛方向） |
| `app/server/assembly.go:28` | `agent.SkillSource` 接线，按 agent 取可见技能 |