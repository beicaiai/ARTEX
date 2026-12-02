"""camoufox-reverse 环境预检 + 自动修复。

这是 skill 的唯一入口。AI 在开始任何 JS 逆向任务前必须先跑它，
用户不需要手动配置任何东西。

用法:
    python preflight.py            # 检查并在必要时自动修复
    python preflight.py --check    # 只检查，不改动
    python preflight.py --json     # 输出 JSON（给 AI 解析）

退出码:
    0 = 一切就绪
    1 = 需要人工介入（会说明具体原因）
"""

from __future__ import annotations

import argparse
import json
import os
import subprocess
import sys
from pathlib import Path

HOME = Path(os.path.expanduser("~"))
MCP_ROOT = HOME / ".mcp" / "camoufox-reverse-mcp"
VENV_PY = MCP_ROOT / ".venv" / "Scripts" / "python.exe"
SWITCH = MCP_ROOT / "camoufox-switch.py"
REVERSE_SELECTOR = "whitenightshadow/152.0.4-beta.30-reverse.5"

# 客户端配置文件 -> (格式, 检查用的键)
CLIENTS = {
    "DSH": (HOME / ".dsh" / "profiles" / "desktop" / "cordis.patch.yml", "yaml"),
    "Codex": (HOME / ".codex" / "config.toml", "toml"),
    "Claude(.claude/.mcp.json)": (HOME / ".claude" / ".mcp.json", "json"),
    "Claude(.claude/mcp.json)": (HOME / ".claude" / "mcp.json", "json"),
    "Cursor": (HOME / ".cursor" / "mcp.json", "json"),
    "Gemini": (HOME / ".gemini" / "settings.json", "json"),
}

# DSH 本地的桥接插件：绕开 profile 作用域解析不到内置 MCP 客户端的问题。
BRIDGE_PLUGIN = HOME / ".dsh" / "plugins" / "dsh-camoufox-mcp"
BRIDGE_LINK = HOME / ".dsh" / "profiles" / "desktop" / "node_modules" / "dsh-camoufox-mcp"


def result(name: str, ok: bool, detail: str, fixed: bool = False) -> dict:
    return {"check": name, "ok": ok, "fixed": fixed, "detail": detail}


def check_venv() -> dict:
    if not VENV_PY.exists():
        return result("venv", False, f"缺失: {VENV_PY}（需重装 camoufox-reverse-mcp）")
    try:
        out = subprocess.run(
            [str(VENV_PY), "-c", "import camoufox, camoufox_reverse_mcp; print('ok')"],
            capture_output=True, text=True, timeout=120,
        )
        if out.returncode != 0:
            return result("venv", False, f"导入失败: {out.stderr.strip()[:300]}")
    except Exception as e:
        return result("venv", False, f"执行失败: {e}")
    return result("venv", True, str(VENV_PY))


def check_browsers(auto_fix: bool) -> list[dict]:
    """确认 reverse 版已安装且是 active。必要时自动切换。"""
    out: list[dict] = []
    try:
        from camoufox.pkgman import INSTALL_DIR
    except Exception as e:
        return [result("browser", False, f"无法导入 camoufox.pkgman: {e}")]

    cache = Path(INSTALL_DIR)
    browsers = cache / "browsers"
    cfg_file = cache / "config.json"

    # --- reverse 版是否已安装 ---
    reverse_dir = browsers / "whitenightshadow" / "152.0.4-beta.30-reverse.5"
    caps = reverse_dir / "camoufox-reverse-capabilities.json"
    if not reverse_dir.exists():
        out.append(result("reverse_browser", False,
                          f"未安装: {reverse_dir}（需运行 camoufox-reverse 安装脚本）"))
        return out

    hooks = None
    if caps.exists():
        try:
            hooks = json.loads(caps.read_text(encoding="utf-8")).get("property_trace_hooks")
        except Exception:
            pass
    out.append(result("reverse_browser", True,
                      f"已安装，引擎追踪 {hooks} 个注入点" if hooks else "已安装"))

    # --- 是否 active ---
    try:
        cfg = json.loads(cfg_file.read_text(encoding="utf-8"))
    except Exception:
        cfg = {}
    active = cfg.get("active_version", "")
    is_active = active.endswith("152.0.4-beta.30-reverse.5")

    if is_active:
        out.append(result("active_browser", True, "reverse 版已激活"))
    elif auto_fix and SWITCH.exists():
        # 自动切换（同时覆盖 browser-pin.json 的锁定）
        r = subprocess.run([str(VENV_PY), str(SWITCH), "reverse"],
                           capture_output=True, text=True, timeout=120)
        if r.returncode == 0:
            out.append(result("active_browser", True, f"已自动切换: {r.stdout.strip().splitlines()[0]}", fixed=True))
        else:
            out.append(result("active_browser", False, f"自动切换失败: {r.stderr.strip()[:200]}"))
    else:
        out.append(result("active_browser", False,
                          f"当前 active={active or '(空)'}，需切到 reverse 版才能用引擎追踪"))
    return out


def check_clients() -> list[dict]:
    out = []
    for name, (path, fmt) in CLIENTS.items():
        if not path.exists():
            out.append(result(f"client:{name}", False, f"配置文件不存在: {path}"))
            continue
        try:
            if fmt == "toml":
                import tomllib
                d = tomllib.load(open(path, "rb"))
                found = "camoufox_reverse" in d.get("mcp_servers", {})
            elif fmt == "json":
                d = json.load(open(path, encoding="utf-8-sig"))
                found = "camoufox-reverse" in d.get("mcpServers", {})
            else:  # yaml
                import yaml
                d = yaml.safe_load(path.read_text(encoding="utf-8")) or []
                if name == "DSH":
                    # DSH 的 entry 由插件自己的 cordis.patch.yml 声明，
                    # 不是 profile 层，所以这里查插件那份。
                    pc = BRIDGE_PLUGIN / "cordis.patch.yml"
                    found = False
                    if pc.exists():
                        pd = yaml.safe_load(pc.read_text(encoding="utf-8")) or []
                        for e in pd:
                            if isinstance(e, dict):
                                for ins in (e.get("insert") or []):
                                    if isinstance(ins, dict) and ins.get("id") == "mcp-camoufox-reverse":
                                        found = True
                else:
                    found = any(
                        isinstance(e, dict) and e.get("id") == "mcp-camoufox-reverse"
                        for e in (d or [])
                    )
            out.append(result(f"client:{name}", bool(found),
                              "已注册" if found else "未注册 camoufox-reverse"))
        except Exception as e:
            out.append(result(f"client:{name}", False, f"解析失败: {str(e)[:150]}"))
    return out


def check_dsh_bridge(auto_fix: bool) -> list[dict]:
    """DSH 的 MCP 走本地桥接插件；确认插件在、链接在、配置指向它。

    DSH 的 profile 模块解析拦不到 app 的内置包，所以不能直接在
    cordis.patch.yml 里写 '@deepseek-ai/dsh-mcp-client'。必须经由
    ~/.dsh/plugins/dsh-camoufox-mcp + profile node_modules 里的 junction。
    """
    out: list[dict] = []

    if not (BRIDGE_PLUGIN / "index.js").exists():
        return [result("dsh_bridge", False,
                       f"桥接插件缺失: {BRIDGE_PLUGIN}\\index.js")]

    out.append(result("dsh_bridge", True, str(BRIDGE_PLUGIN)))

    # junction 是否存在（决定 DSH 能否解析插件名）
    if BRIDGE_LINK.exists():
        out.append(result("dsh_bridge_link", True, "Junction 已建立"))
    elif auto_fix:
        try:
            subprocess.run(
                ["cmd", "/c", "mklink", "/J", str(BRIDGE_LINK), str(BRIDGE_PLUGIN)],
                capture_output=True, timeout=30,
            )
            ok = BRIDGE_LINK.exists()
            out.append(result("dsh_bridge_link", ok,
                              "已自动建立 Junction" if ok else "自动建立失败", fixed=ok))
        except Exception as e:
            out.append(result("dsh_bridge_link", False, f"建立失败: {e}"))
    else:
        out.append(result("dsh_bridge_link", False,
                          f"缺失，需: mklink /J \"{BRIDGE_LINK}\" \"{BRIDGE_PLUGIN}\""))

    # pnpm 是否正式登记（.modules.yaml + pnpm-lock.yaml）
    # 只建 junction 不够：DSH 按 pnpm 的安装记录构建解析表，漏登记则 bundle 不会被加载。
    profile_dir = HOME / ".dsh" / "profiles" / "desktop"
    mods_yaml = profile_dir / "node_modules" / ".modules.yaml"
    lock_yaml = profile_dir / "pnpm-lock.yaml"

    def _mentions(path: Path) -> bool:
        try:
            return "dsh-camoufox-mcp" in path.read_text(encoding="utf-8", errors="replace")
        except Exception:
            return False

    registered = _mentions(mods_yaml) and _mentions(lock_yaml)
    if registered:
        out.append(result("dsh_pnpm_registered", True, "pnpm 已登记"))
    else:
        out.append(result("dsh_pnpm_registered", False,
                          "pnpm 未登记该插件；DSH 将不会加载它。"
                          "需在 profile 目录运行 pnpm install"))

    # patch 行必须用 `insert:` 包裹，且指向桥接插件。
    # 该 entry 的正确位置是【插件自己的 cordis.patch.yml】——profile 的 patch 层
    # 不该重复声明（重复且缺 insert: 会导致 "patch: entry not found" 并被丢弃）。
    def _find_entry(path: Path):
        """返回 (good_entries, bad_entries)；good 为 insert: 包裹的。"""
        if not path.exists():
            return [], []
        try:
            import yaml
            d = yaml.safe_load(path.read_text(encoding="utf-8")) or []
        except Exception:
            return [], []
        good, bad = [], []
        for e in d:
            if not isinstance(e, dict):
                continue
            if e.get("id") == "mcp-camoufox-reverse" and "insert" not in e:
                bad.append(e)                      # 顶层写法：会被 DSH 丢弃
            for ins in (e.get("insert") or []):
                if isinstance(ins, dict) and ins.get("id") == "mcp-camoufox-reverse":
                    good.append(ins)
        return good, bad

    profile_cfg = HOME / ".dsh" / "profiles" / "desktop" / "cordis.patch.yml"
    plugin_cfg = BRIDGE_PLUGIN / "cordis.patch.yml"

    p_good, p_bad = _find_entry(profile_cfg)
    g_good, g_bad = _find_entry(plugin_cfg)

    if p_bad or g_bad:
        out.append(result("dsh_patch_entry", False,
                          "存在未包在 insert: 里的 mcp-camoufox-reverse 行；"
                          "DSH 会报 'patch: entry not found' 并丢弃"))
    elif p_good:
        out.append(result("dsh_patch_entry", False,
                          "profile 的 cordis.patch.yml 重复声明了该 entry；"
                          "应只保留在插件自己的 cordis.patch.yml 里"))
    elif not g_good:
        out.append(result("dsh_patch_entry", False,
                          "插件 cordis.patch.yml 缺 insert: mcp-camoufox-reverse"))
    elif g_good[0].get("name") != "dsh-camoufox-mcp":
        out.append(result("dsh_patch_entry", False,
                          f"name 应为 dsh-camoufox-mcp，实际 {g_good[0].get('name')!r}"))
    else:
        out.append(result("dsh_patch_entry", True, "insert 语法正确（位于插件 patch）"))

    # 插件源目录 与 profile 副本 是否一致
    # pnpm 的硬链接会被「替换式写入」断开，导致改了源文件但 DSH 读旧内容。
    drift = []
    for fn in ("index.js", "cordis.patch.yml", "package.json"):
        a = BRIDGE_PLUGIN / fn
        b = BRIDGE_LINK / fn
        try:
            if a.exists() and (not b.exists() or a.read_bytes() != b.read_bytes()):
                drift.append(fn)
        except Exception:
            drift.append(fn)
    if drift:
        out.append(result("dsh_plugin_sync", False,
                          f"源与副本不一致: {', '.join(drift)}；运行 sync_plugin.py 或在插件目录执行 pnpm install"))
    else:
        out.append(result("dsh_plugin_sync", True, "插件源与 profile 副本一致"))
    return out


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--check", action="store_true", help="只检查，不自动修复")
    ap.add_argument("--json", action="store_true", help="输出 JSON")
    args = ap.parse_args()

    auto = not args.check
    checks: list[dict] = []
    checks.append(check_venv())
    checks.extend(check_browsers(auto))
    checks.extend(check_dsh_bridge(auto))
    checks.extend(check_clients())

    ready = all(c["ok"] for c in checks)

    if args.json:
        print(json.dumps({
            "ready": ready,
            "reverse_selector": REVERSE_SELECTOR,
            "checks": checks,
        }, ensure_ascii=False, indent=2))
    else:
        print("=" * 62)
        print("camoufox-reverse 环境预检")
        print("=" * 62)
        for c in checks:
            mark = "OK  " if c["ok"] else "FAIL"
            tag = " (已自动修复)" if c["fixed"] else ""
            print(f"[{mark}] {c['check']:28s} {c['detail']}{tag}")
        print()
        if ready:
            print("全部就绪 -> 可以开始逆向任务")
            print(f"启动: launch_browser(enable_trace=True)   # active={REVERSE_SELECTOR}")
        else:
            print("存在未就绪项，见上方 FAIL 行")

    return 0 if ready else 1


if __name__ == "__main__":
    sys.exit(main())
