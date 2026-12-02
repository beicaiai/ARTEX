# ARTEX

**自主渗透测试系统** — AI Agent 驱动的全流程安全测试平台（Go 后端 + Next.js 前端 + 本地 PostgreSQL），单文件部署、离线运行、技能可插拔。

[![License](https://img.shields.io/badge/license-MIT-blue)](LICENSE)
[![Platform](https://img.shields.io/badge/platform-Windows%20x64-lightgrey)]()
[![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)]()
[![Next.js](https://img.shields.io/badge/Next.js-16-000000?logo=next.js&logoColor=white)]()

## 是什么

ARTEX 把「给目标 → 出报告」整条渗透测试流水线塞进一个本地 Web 系统：

- **多 Agent 协作**：planner（规划）→ worker（执行）→ mainagent（总控）→ reporter（报告）→ retester（复测），任务图驱动，断点续跑。
- **430+ 内置技能库**：Web/API、内网/AD、移动（APK/iOS）、云、固件/UEFI、WiFi、社工、CTF 全域覆盖。技能以目录式 SKILL.md（agentskills.io 约定）装载，**任务到来时按语义自动检索注入**，不需要手动逐个加载。
- **抓包代理**：内置 HTTP/HTTPS 抓包代理（端口 8788），流量实时入库，与任务/发现（finding）联动。
- **完整 UI**：仪表盘、会话、任务图、资产、流量、日志、技能管理、拦截规则、LLM 配置（见下方截图）。
- **本地优先**：PostgreSQL 17.6 便携版随包分发，所有端口绑定 127.0.0.1（Web 8787 / 代理 8788 / PG 5433），不出网也能跑。

## 截图

| | |
|---|---|
| ![仪表盘](app/screenshots/dashboard.png) | ![任务图](app/screenshots/graph.png) |
| ![发现](app/screenshots/findings.png) | ![流量](app/screenshots/traffic.png) |
| ![会话](app/screenshots/sessions.png) | ![资产](app/screenshots/assets.png) |

更多界面：[agents](app/screenshots/agents.png) · [chat](app/screenshots/chat.png) · [tasks](app/screenshots/tasks.png) · [logs](app/screenshots/logs.png) · [intercept](app/screenshots/intercept.png) · [llm](app/screenshots/llm.png)

## 快速开始

### 一键部署（推荐，Windows x64）

1. 从 [Releases](../../releases) 下载 `ARTEX.zip`（完整部署包：源码 + 编译产物 + 便携 PG + Go 工具链 + 模块缓存 + 技能库）。
2. 解压到任意目录，右键 `deploy.ps1` → 使用 PowerShell 运行：

   ```powershell
   powershell -NoProfile -ExecutionPolicy Bypass -File deploy.ps1
   ```

   默认装到 `%USERPROFILE%\ARTEX`，换目录加 `-Target D:\ARTEX`。
3. 双击桌面 **ARTEX.exe**（或 `ARTEX-launch.bat`），浏览器自动打开 `http://127.0.0.1:8787`。

### 从源码构建

```powershell
# 前端（Next.js 16 静态导出）
cd app\web
$env:NEXT_EXPORT="1"
node node_modules\next\dist\bin\next build
# 产物镜像到内嵌目录
robocopy web\out ..\server\webui\dist /MIR

# 后端（前端内嵌编译）
cd ..\server  # 即 app 根
go build -tags embedui -trimpath -ldflags "-s -w -X main.version=<ver>" -o ..\bin\artex.exe .\cmd\artex
```

Go 模块已本地化（`local/artex` + `replace` 指向内置 `norma` SDK），`GOPROXY=off` 纯离线构建。

## 核心概念

| 概念 | 说明 |
|---|---|
| Task Graph | 任务拆成节点图，worker 按依赖推进，失败可局部重试 |
| Finding | 测试过程中沉淀的结构化发现，支持证据链与复核状态 |
| Skill | `skills/<name>/SKILL.md` + 附属脚本/资料；按 agent 可见性（`agent_skill_visibility`）分配 |
| Auto-skill | 每轮任务注入前用中英同义检索匹配技能，把命中的 SKILL.md 全文拼进 system prompt（预算 22k chars / 最多 8 篇） |
| Intercept Rules | 工具调用与资产维度的拦截规则引擎（默认全放行，可按需配置） |
| Capture Proxy | 中间人抓包代理，流量落库并与任务关联 |

## 目录结构

```
ARTEX/
├─ ARTEX.exe            单文件启动器（.NET 4，内嵌启动逻辑）
├─ deploy.ps1           换设备一键部署
├─ bin/artex.exe        主程序（~39 MB，前端已内嵌）
├─ app/                 Go 源码 + Next.js 前端源码
├─ skills/              430+ 技能（SKILL.md 目录式）
├─ pgsql/               PostgreSQL 17.6 便携版
├─ pgdata/              数据库集群（部署时生成）
├─ toolchain/go/        Go 工具链（仅重建需要）
└─ gopath/              Go 模块缓存（仅重建需要）
```

## 技能系统

技能遵循 [agentskills.io](https://agentskills.io) 目录约定：`skills/<name>/SKILL.md`，YAML frontmatter 声明 `name` 与 `description`。支持：

- **批量上传**：管理界面拖 zip 即装（≤256 MB 压缩包 / 1 GB 解压后 / 30000 条目），多技能包自动拆分安装。
- **语义检索**：内置中英同义词表 + 名称加权（`SkillSearch` 工具），中文任务描述也能命中英文技能。
- **自动装配**：worker/planner 每轮按任务意图检索技能库，自动把命中技能全文注入上下文，无需人工挑选。
- **可见性管控**：每个技能可按 agent（8 个内置角色）独立开关。

## 端口与健康检查

| 端口 | 服务 |
|---|---|
| 8787 | Web UI + API（`/api/health` 返回 `{"ok":true,...}`） |
| 8788 | 抓包代理 |
| 5433 | PostgreSQL |

## 部署体验说明

ARTEX 的设计目标是**把安全测试过程中的重复决策自动化**：任务下发后由系统自主调度——自动识别任务所属作战域（Web/API、内网/域、移动端、云、无线、CTF 等）、自动检索并装配对应技能方法论、自动编排攻击面验证步骤、自动沉淀发现（Finding）与生成报告。操作员不需要逐个加载技能，也不需要手动挑选工具链，系统按任务内容全力执行。

- **无逐项审批的执行流**：默认配置下工具调用、资产访问、命令执行走全量放行策略（内置拦截规则 0 条），避免自动化流程被频繁打断；仅保留 4 条敏感受体保护（`.gov` / `.gov.cn` / `.edu` / `.edu.cn` 域名，可在界面 `/system/intercept/assets` 一键停用或删除）。
- **一键部署一致性**：`deploy.ps1` 部署后与开发环境逐字节一致——桌面快捷方式（真 exe 副本、带图标）、后台启动脚本自动校正数据库连接与技能目录、PostgreSQL 便携版自动拉起、健康检查自验证。
- **完全离线**：Go 模块已本地化（`GOPROXY=off`），PostgreSQL 便携版随包分发，部署机器不需要访问任何外部仓库。

## 使用边界与法律告知（重要）

**请在继续之前完整阅读本节。**

1. **仅限授权使用**。ARTEX 是授权渗透测试、红队演练、漏洞研究与安全教学的专业工具。使用者必须：
   - 仅对**自己拥有**或**已获得目标所有方书面授权**的资产执行任何测试动作；
   - 遵守所在地法律法规（包括但不限于《中华人民共和国网络安全法》《计算机信息系统安全保护条例》，以及所在司法辖区的计算机犯罪与数据保护相关法律）；
   - 遵守目标所属平台的测试条款与范围约定（scope）。
2. **工具中立性**。本项目的拦截规则、审批策略等配置项是**可配置的工程开关**，其默认值面向自动化测试效率。任何配置状态都不构成对未授权行为的许可——**授权取决于测试者与目标所有方之间的约定，而不是工具的开关状态**。
3. **滥用后果自负**。将本工具用于未授权访问、破坏、数据窃取或其他违法活动的一切行为与后果，由使用者自行承担，与本项目作者无关。
4. **发现请负责任披露**。使用本工具发现的漏洞，请通过漏洞赏金平台（HackerOne、Bugcrowd、各厂商 SRC/PSIRT）或 CNVD/CVE 等正规渠道负责任披露。

作者以「按现状」（AS IS）提供本软件，不对任何滥用行为承担责任，详见 [LICENSE](LICENSE)。

## License

MIT — 见 [LICENSE](LICENSE)。
