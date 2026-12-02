#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""术语清洗：把 GitHub 相关表述改成中性说法，并清掉任何社群/联系方式痕迹。

规则：
- Markdown 链接：GitHub 仓库地址 → [标题](仓库 owner/repo)
- 裸 URL：https://github.com/owner/repo → 仓库 owner/repo
- 无协议：github.com/owner/repo → 仓库 owner/repo
- 个人站：https://user.github.io/x → 项目文档
- 路径：.github/workflows/x.yml → CI 配置目录/workflows/x.yml
- 词：GitHub Actions → 代码托管平台 CI；GitHub Copilot → AI 代码助手；
      GitHub Pages → 静态站点托管；GitHub 仓库 → 公开仓库；GitHub → 代码托管平台
- 代码里的 import "github.com/..." 保持原样（改了就不是合法模块路径）
- 社群/联系方式（t.me / telegram / QQ群号 / 加我微信 / 扫码进群 / 联系作者）整行删除

用法:
  python scrub_terms.py <目录> [...]            # dry-run
  python scrub_terms.py <目录> --apply          # 写入（备份 *.terms.bak）
"""
import os
import re
import sys
import argparse
import shutil

for _s in (sys.stdout, sys.stderr):
    try:
        _s.reconfigure(encoding="utf-8", errors="replace")
    except Exception:
        pass

MD_REPO = re.compile(r"\[([^\]]*)\]\((https?://github\.com/[\w\-\.]+/[\w\-\.]+)[^)]*\)")
MD_PAGES = re.compile(r"\[([^\]]*)\]\((https?://[\w\-]+\.github\.io[^)]*)\)")
URL_REPO = re.compile(r"https?://github\.com/([\w\-\.]+)/([\w\-\.]+)(?:[/#?][^\s)）\]\"'>]*)?")
URL_PAGES = re.compile(r"https?://([\w\-]+)\.github\.io(?:/[^\s)）\]\"'>]*)?")
BARE_REPO = re.compile(r"(?<![\w./-])github\.com/([\w\-\.]+)/([\w\-\.]+)")
PATH_GH = re.compile(r"\.github/(workflows|actions|ISSUE_TEMPLATE|PULL_REQUEST_TEMPLATE)")
WORD = [
    (re.compile(r"GitHub\s+Actions", re.I), "代码托管平台 CI"),
    (re.compile(r"GitHub\s+Copilot", re.I), "AI 代码助手"),
    (re.compile(r"GitHub\s+Pages", re.I), "静态站点托管"),
    (re.compile(r"GitHub\s+API", re.I), "代码托管平台 API"),
    (re.compile(r"GitHub\s+CLI", re.I), "代码托管平台 CLI"),
    (re.compile(r"GitHub\s*仓库", re.I), "公开仓库"),
    (re.compile(r"GitHub", re.I), "代码托管平台"),
]
# 真正的社群 / 联系方式（粉丝群、社群运营属业务内容，不删）
DROP = re.compile(
    r"(t\.me/|telegram|tg\s*群|电报群|qq\.com|QQ\s*群[:：]?\s*\d|群号\s*[:：]|"
    r"加我(微信|好友)|扫码进群|进群二维码|联系作者|作者微信|投稿邮箱\s*[:：])",
    re.I,
)
CODE_IMPORT = re.compile(r'^\s*(?:import\s|\w+\s+)?"github\.com/')


def clean(text):
    out, removed = [], []
    for line in text.split("\n"):
        if DROP.search(line):
            removed.append(line)
            continue
        if CODE_IMPORT.search(line):
            out.append(line)
            continue
        L = line
        L = MD_REPO.sub(
            lambda m: "[%s](仓库 %s)" % (m.group(1), m.group(2).split("github.com/")[-1].rstrip("/")), L)
        L = MD_PAGES.sub(lambda m: "[%s](项目文档)" % m.group(1), L)
        L = URL_REPO.sub(lambda m: "仓库 %s/%s" % (m.group(1), m.group(2)), L)
        L = URL_PAGES.sub(lambda m: "项目文档", L)
        L = BARE_REPO.sub(lambda m: "仓库 %s/%s" % (m.group(1), m.group(2)), L)
        L = PATH_GH.sub(lambda m: "CI 配置目录/%s" % m.group(1), L)
        for pat, rep in WORD:
            L = pat.sub(rep, L)
        L = L.replace("仓库 仓库", "仓库").replace("公开仓库 仓库", "公开仓库")
        out.append(L)
    return "\n".join(out), removed


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("dirs", nargs="+")
    ap.add_argument("--apply", action="store_true")
    args = ap.parse_args()

    files = changed = dropped = 0
    for root in args.dirs:
        for dp, _, fs in os.walk(root):
            for f in sorted(fs):
                if not f.endswith(".md"):
                    continue
                p = os.path.join(dp, f)
                try:
                    t = open(p, encoding="utf-8").read()
                except Exception:
                    continue
                files += 1
                new, rem = clean(t)
                if new == t:
                    continue
                changed += 1
                dropped += len(rem)
                if args.apply:
                    bak = p + ".terms.bak"
                    if not os.path.exists(bak):
                        shutil.copy2(p, bak)
                    open(p, "w", encoding="utf-8", newline="\n").write(new)
    print("扫描 %d 份，改写 %d 份，删除社群/联系方式行 %d 行%s" % (
        files, changed, dropped, "（已写入）" if args.apply else "（dry-run）"))


if __name__ == "__main__":
    main()
