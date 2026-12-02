#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""重建 INDEX.md 与 roster.json（专家档案增删后跑一次）

用法:
  python rebuild.py            # 扫描 experts/ 重建索引
  python rebuild.py --check    # 只校验，不写文件
"""
import os, sys, json, re, argparse

for _s in (sys.stdout, sys.stderr):
    try:
        _s.reconfigure(encoding="utf-8", errors="replace")
    except Exception:
        pass

HERE = os.path.dirname(os.path.abspath(__file__))
EXPERTS = os.path.join(HERE, "experts")

ZH_DIVISION = {
    "academic": "学术", "company": "公司经营", "design": "设计", "engineering": "工程",
    "finance": "金融", "game-development": "游戏开发", "gis": "地理信息",
    "healthcare": "医疗健康", "hr": "人力资源", "legal": "法务", "marketing": "市场营销",
    "paid-media": "付费媒体", "product": "产品", "project-management": "项目管理",
    "research": "研究", "sales": "销售", "security": "安全", "spatial-computing": "空间计算",
    "specialized": "专业", "support": "支持", "supply-chain": "供应链", "testing": "测试",
}
ORDER = list(ZH_DIVISION.keys())
FM = re.compile(r"^---\s*\n(.*?)\n---\s*\n", re.S)


def parse(path):
    with open(path, encoding="utf-8") as f:
        text = f.read()
    name, desc = None, ""
    m = FM.match(text)
    if m:
        for line in m.group(1).splitlines():
            if ":" not in line:
                continue
            k, v = line.split(":", 1)
            k, v = k.strip(), v.strip().strip('"').strip("'")
            if k == "name":
                name = v
            elif k == "description":
                desc = v
    if not name:
        for line in text.splitlines():
            if line.startswith("# "):
                name = line[2:].strip().replace(" Agent", "")
                break
    return name or os.path.splitext(os.path.basename(path))[0], re.sub(r"\s+", " ", desc).strip()


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--check", action="store_true")
    args = ap.parse_args()

    roster = []
    for div in ORDER:
        d = os.path.join(EXPERTS, div)
        if not os.path.isdir(d):
            continue
        for fn in sorted(os.listdir(d)):
            if not fn.endswith(".md"):
                continue
            name, desc = parse(os.path.join(d, fn))
            roster.append({
                "division": div, "division_zh": ZH_DIVISION[div], "file": fn,
                "rel": "experts/%s/%s" % (div, fn), "name": name, "emoji": "",
                "desc": desc,
            })

    by_div = {}
    for r in roster:
        by_div.setdefault(r["division"], []).append(r)

    lines = ["# 专家总索引（%d 位 / %d 个部门）" % (len(roster), len(by_div)), "",
             "格式：`专家名 — 概述（文件路径）`。用 `python find_expert.py <关键词>` 或直接 grep 本文件定位。", ""]
    for div in ORDER:
        rows = by_div.get(div, [])
        if not rows:
            continue
        lines.append("## %s · %s（%d）" % (ZH_DIVISION[div], div, len(rows)))
        lines.append("")
        for r in rows:
            d = r["desc"][:130] + "…" if len(r["desc"]) > 130 else r["desc"]
            lines.append("- **%s** — %s  \n  `%s`" % (r["name"], d, r["rel"]))
        lines.append("")

    print("扫描到 %d 位专家 / %d 个部门" % (len(roster), len(by_div)))
    if args.check:
        return
    with open(os.path.join(HERE, "INDEX.md"), "w", encoding="utf-8") as f:
        f.write("\n".join(lines))
    with open(os.path.join(HERE, "roster.json"), "w", encoding="utf-8") as f:
        json.dump(roster, f, ensure_ascii=False, indent=1)
    print("已重建 INDEX.md 与 roster.json")


if __name__ == "__main__":
    main()
