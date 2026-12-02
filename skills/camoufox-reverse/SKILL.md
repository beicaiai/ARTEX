---
name: camoufox-reverse
description: >
  反检测浏览器 JS 逆向一键工作流。当用户提到「逆向/分析某网站的 JS」「接口签名怎么生成的」
  「加密参数怎么算的」「抓包看请求参数」「JSVMP/混淆怎么破」「某数/某盾/AK 签名」
  「cookie 怎么生成的」「网站反爬怎么过」「爬虫签名还原」「补环境」等，或给出一个网址
  让你分析它的前端逻辑时，必须使用本技能。内置 39 个 MCP 工具 + 77 点引擎层指纹追踪，
  自动完成环境预检与浏览器切换，用户无需手动配置。
  Use when the user asks to reverse engineer a website's JavaScript, recover a request
  signature, deobfuscate JSVMP, or analyze anti-bot parameters.
---

# camoufox-reverse 一键 JS 逆向

> **用户只需说一句「逆向这个站：<网址>」。其余全部由你自动完成。**

本技能已把环境、浏览器、工具、路径全部预设好。**你不需要让用户配置任何东西。**

---

## 第 0 步（强制，不可跳过）：环境预检

在调用任何 `mcp__camoufox-reverse__*` 工具**之前**，先跑预检。

```powershell
& "C:\Users\BeiCai\.mcp\camoufox-reverse-mcp\.venv\Scripts\python.exe" `
  "C:\Users\BeiCai\.dsh\skills\camoufox-reverse\scripts\preflight.py" --json
```

- `ready: true` → 直接进第 1 步。
- `ready: false` → 看哪条 `ok: false`，按 `detail` 处理；`--json` 之外的默认模式会**自动修复**当前激活的浏览器版本，所以直接不带 `--check` 跑一次通常就修好了。
- 如果 `venv` 或 `reverse_browser` 报缺失 → 告诉用户需要重装，不要继续。

预检通过后，向用户简报一行即可，例如：
`环境就绪（引擎追踪 77 点，浏览器 152.0.4-reverse.5 已激活）`。

---

## 第 1 步：决策 —— 这是哪种反爬？

**这一步决定成败。选错路径会浪费大量时间。**

| 类型 | 特征 | ✅ 走这条 | ❌ 别用 |
|---|---|---|---|
| **签名型**<br>（环境即签名） | 参数由整个浏览器环境算出；典型：某数 5/6、AK `sensor_data`、有 `sdenv`/`_signature` | `instrumentation(action="install")`<br>+ `trace_property_access` | `pre_inject_hooks`、`hook_jsvmp_interpreter(mode="proxy")` |
| **行为型**<br>（参数签名） | 参数由某个 JS 函数算，能定位到函数；典型：TK JSVMP、JY gt4 | `hook_jsvmp_interpreter(mode="proxy")` | — |
| **纯混淆** | 只是代码混淆，无环境依赖 | 任意组合 | — |

判断方法：`hook_function(mode="trace")` 挂上疑似签名函数，看它是否大量读取
`navigator`/`screen`/`canvas`/`performance` 等环境属性。**读环境多 → 签名型。**

> 签名型不要用 proxy hook：proxy 会改写环境，反而让签名算错。

---

## 第 2 步：标准分析流程

### A. 定位签名参数（所有类型都先做）

```
launch_browser(enable_trace=True)                     # 预检已保证 reverse 版激活
network_capture(action="start")
navigate(URL)
# 触发目标行为：click / type_text / wait_for
list_network_requests(method="POST")                  # 找到带签名的请求
get_request_initiator(request_id=N)                   # 拿到发起请求的 JS 调用栈 ← 关键
search_code(keyword="sign")                           # 搜签名相关代码
scripts(action="get", script_url=...)                 # 拉源码细读
```

`get_request_initiator` 是最有价值的一步——它直接给出**是哪个 JS 函数发出的请求**，
省掉盲搜。

### B. 签名型：引擎层追踪（本技能独有）

```
trace_property_access(action="start")                 # 开追踪窗口
navigate(URL)                                         # 在窗口内触发
click(...) / evaluate_js(...)                         # 继续目标操作
trace_property_access(action="stop", mode="summary", collect_values=True)
```

返回里 **`by_site` 字段是引擎级证据**，直接给出 Gecko C++ 源文件位置，例如：

```json
"by_site": {
  "window.innerWidth@dom/base/nsGlobalWindowInner.cpp": 3
}
```

这证明属性确实被原生 DOM 层读取，**不是页面 JS patch 出来的假象**——
这是相对纯 JS hook 的核心优势。

其他视图：

| mode | 用途 |
|---|---|
| `summary` | 命中属性、频次、get/set/call、进程分布 |
| `timeline` | `bucket_ms=500` 看访问节奏 |
| `sequence` | 按 seq 看精确顺序 |
| `search` | `search_query="cookie"` 搜特定属性 |

可用 `filter_object="webgl"` / `"canvas"` / `"audio"` 按对象过滤。

### C. 行为型：JSVMP 源码插桩

```
network_capture(action="start")
navigate(URL)
list_network_requests(resource_type="script")         # 定位 VMP 脚本
instrumentation(action="install", url_pattern="**/vmp*.js", mode="ast")
inject_hook_preset(preset="cookie", persistent=True)
instrumentation(action="reload")                      # 让插桩生效
instrumentation(action="log", type_filter="tap_get")     # 看 VMP 读了什么环境
instrumentation(action="log", type_filter="tap_method")  # 看 VMP 调了什么 API
```

### D. 补环境 + 离线复现

```
compare_env()                                         # 采集浏览器环境基线
verify_signer_offline(                                # 离线逐样本验签
  signer_code="(s) => ({'X-Bogus': mySign(s.url)})",
  samples=[{"id":"r1","input":{...},"expected":{"X-Bogus":"..."}}]
)
```

`verify_signer_offline` 做**字符级比对**，直接告诉你第一个字符从哪开始不对——
补环境时这是最有效的收敛手段。

---

## 工具速查（39 个）

| 分组 | 工具 |
|---|---|
| 浏览器 | `launch_browser` `close_browser` `navigate` `reload` `take_screenshot` `take_snapshot` `click` `type_text` `wait_for` `get_page_info` `reset_browser_state` |
| 脚本 | `scripts` `search_code` |
| 执行/调试 | `evaluate_js` `hook_function` `get_trace_data` `inject_hook_preset` `remove_hooks` `get_console_logs` |
| 网络 | `network_capture` `list_network_requests` `get_network_request` `get_request_initiator` `intercept_request` `export_network_capture` `compare_network_requests` `save_response_body` |
| 存储 | `cookies` `get_storage` `export_state` `import_state` |
| JSVMP | `hook_jsvmp_interpreter` `compare_env` `instrumentation` |
| 验证/引擎 | `check_environment` `verify_signer_offline` `trace_property_access` `list_trace_files` `query_trace_file` |

工具全名前缀：`mcp__camoufox-reverse__`，例如
`mcp__camoufox-reverse__launch_browser`。

---

## 硬性规则

1. **先预检，再动手。** 跳过第 0 步直接调工具是违规。
2. **默认有头模式，让用户能看见浏览器。** `launch_browser` 不要传 `headless=True`
   （schema 默认就是 `False`，即有头可见）。用户在盯着屏幕看操作过程，
   有头模式是他唯一的可视反馈。**只有**用户明确说「后台跑」「别弹窗」「headless」时才设 `True`。
3. **每次操作前用一句话说明你在干什么**，例如
   `正在打开目标站并挂钩 XHR`、`现在抓 POST 请求定位签名函数`。
   用户看不到工具日志之外的细节，需要你主动播报进度。
4. **`launch_browser` 默认带 `enable_trace=True`。** 引擎追踪是本技能的核心价值，默认开。
5. **签名型禁用 proxy hook。** 见第 1 步决策表。
6. **不命中 ≠ 没读。** `trace_property_access` 只覆盖声明的 77 个点，
   `negative_result_is_conclusive: false`。范围外未命中不能当否定证据，要配合 `compare_env`。
7. **`collect_values=True` 是追踪后的安全快照**，不是事件发生时的值。
   Cookie/Canvas/WebGL/Audio 会进 `values_skipped`。
8. **`enable_trace=True` 会临时关闭 Firefox content sandbox**，只适合短时分析，用完 `close_browser`。
9. **任务结束调 `close_browser`**，释放 trace 资源。除非用户要求保留现场继续看。
10. 遇到 `Cross-major browser_version selection is unsafe` → 说明 active 浏览器不对，
   重跑预检（会自动修）。
11. **不要传 `browser_version` 参数。** active 已由预检保证是 reverse 版；
   手动传版本号容易触发跨大版本拒绝。

---

## 故障排查

| 症状 | 原因 | 处理 |
|---|---|---|
| `engine_trace_not_available` | 当前不是 reverse 版 | 跑 preflight（自动切） |
| `Cross-major ... unsafe` | active 是官方 156 | 跑 preflight（自动切） |
| `hook_count` 不是 77 | 装了旧 reverse 构建 | 重装 reverse.5 |
| 工具完全不在列表 | DSH 没重启 / 客户端没重启 | 重启对应客户端 |
| `NO RESPONSE` / 启动超时 | 上次残留进程 | `close_browser`，或等 30s 重试 |

浏览器切换（一般用不到，预检会处理）：

```powershell
$py = "C:\Users\BeiCai\.mcp\camoufox-reverse-mcp\.venv\Scripts\python.exe"
& $py "C:\Users\BeiCai\.mcp\camoufox-reverse-mcp\camoufox-switch.py" status
& $py "...\camoufox-switch.py" reverse     # 引擎追踪
& $py "...\camoufox-switch.py" official    # 普通浏览
```

---

## 交付格式

分析完成后向用户交付：

1. **签名参数是什么**（名称 + 示例值）
2. **算法位置**（函数路径 / 源码片段）
3. **依赖的环境变量清单**（从 `by_property` / `compare_env` 提取）
4. **可运行的复现代码**（Node.js 或 Python，已过 `verify_signer_offline`）
5. **验收证据**（`verify_signer_offline` 的逐样本比对结果）

不要把中间调试过程倾倒给用户；给结论 + 可运行代码 + 验证证据。
