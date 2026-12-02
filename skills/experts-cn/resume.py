#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""旧会话接续器：把历史会话导出成「交接单」，让专家能接着干。

用途
  1) 列出本机会话（按工作区/时间）
  2) 把某个旧会话压成一份 handoff.md：用户原话 + 助手可见回复 + 工具动作摘要 + 交付物
  3) 把 handoff.md 粘给任意 Agent（或在本会话直接读），专家即可从断点接续

依赖：Python 3.9+ 与 zstandard（pip install zstandard）；无 zstandard 时只能读未压缩的 .jsonl

用法
  python resume.py --list
  python resume.py --list --cwd "D:\\project"
  python resume.py --session latest --out handoff.md
  python resume.py --session <session-id> --print --max-chars 30000
"""
import argparse
import glob
import json
import os
import sys
import time

for _s in (sys.stdout, sys.stderr):
    try:
        _s.reconfigure(encoding="utf-8", errors="replace")
    except Exception:
        pass

DEFAULT_ROOT = os.path.join(os.path.expanduser("~"), ".dsh", "sessions")


def load_events(path):
    """读取单个会话文件（.zstd 或 .jsonl），返回事件列表。"""
    raw = None
    if path.endswith(".zstd"):
        try:
            import zstandard as zstd
        except Exception:
            raise SystemExit("缺少 zstandard：pip install zstandard")
        with open(path, "rb") as fh:
            raw = zstd.ZstdDecompressor().stream_reader(fh).read()
    else:
        raw = open(path, "rb").read()
    events = []
    for line in raw.decode("utf-8", "replace").splitlines():
        line = line.strip()
        if not line:
            continue
        try:
            events.append(json.loads(line))
        except Exception:
            continue
    return events


def pick_file(session_dir):
    """同一会话可能有多个版本文件，取最新的那个。"""
    cands = glob.glob(os.path.join(session_dir, "session*.zstd")) + glob.glob(
        os.path.join(session_dir, "session*.jsonl"))
    if not cands:
        return None
    return max(cands, key=os.path.getmtime)


def iter_sessions(root):
    for d in sorted(glob.glob(os.path.join(root, "*", "session-*"))):
        f = pick_file(d)
        if not f:
            continue
        yield d, f


def summarize(path):
    """轻量摘要：只读头部与标题事件，避免整包解压。"""
    events = load_events(path)
    info = {"cwd": "", "preset": "", "title": "", "users": 0, "assistants": 0, "created": 0}
    for e in events:
        t = e.get("type")
        if t == "session":
            info["cwd"] = e.get("cwd", "")
            info["created"] = int(e.get("createdAt") or 0)
        elif t == "agent-preset/selected":
            info["preset"] = (e.get("data") or {}).get("preset", "")
        elif t == "session/title":
            info["title"] = (e.get("data") or {}).get("title", "")
        elif t == "user/message":
            info["users"] += 1
        elif t == "assistant/message":
            info["assistants"] += 1
    return info


def text_of(content):
    if isinstance(content, str):
        return content
    out = []
    if isinstance(content, list):
        for c in content:
            if isinstance(c, dict) and c.get("type") == "text":
                out.append(c.get("text", ""))
            elif isinstance(c, dict) and c.get("type") == "image":
                out.append("[图片]")
    return "\n".join(out).strip()


def build_handoff(path, max_chars=40000):
    events = load_events(path)
    info = summarize(path)
    head = ["# 会话交接单", ""]
    head.append("- 会话：%s" % os.path.basename(os.path.dirname(path)))
    head.append("- 工作区：%s" % info["cwd"])
    head.append("- 预设：%s" % (info["preset"] or "（无）"))
    head.append("- 标题：%s" % (info["title"] or "（无）"))
    if info["created"]:
        head.append("- 时间：%s" % time.strftime("%Y-%m-%d %H:%M", time.localtime(info["created"] / 1000)))
    head.append("- 轮次：用户 %d 条 / 助手 %d 步" % (info["users"], info["assistants"]))
    head.append("")
    body = []
    tool_count = 0
    for e in events:
        t = e.get("type")
        d = e.get("data") or {}
        if t == "user/message":
            txt = text_of(d.get("content"))
            if txt:
                body.append("## 用户")
                body.append(txt)
                body.append("")
        elif t == "assistant/message":
            msg = d.get("message") or {}
            txt = text_of(msg.get("content"))
            if txt:
                body.append("## 助手")
                body.append(txt)
                body.append("")
        elif t == "tool/call":
            tool_count += 1
            args = d.get("arguments") or ""
            if isinstance(args, str):
                args = args.replace("\n", " ")
            body.append("- 动作 `%s`：%s" % (d.get("name", "?"), str(args)[:160]))
        elif t == "deliverables/presented":
            for f in (d.get("files") or []):
                p = f.get("path") if isinstance(f, dict) else str(f)
                body.append("- 交付物：%s" % p)
    out = "\n".join(head) + "\n" + "\n".join(body)
    out = out.replace("\n\n\n", "\n\n")
    if len(out) > max_chars:
        out = out[-max_chars:]
        out = "（已截断，仅保留最近部分）\n\n" + out
    out += "\n\n---\n\n接续提示：读完后先做任务画像（交付物/职能域/阶段），判断此任务停在哪一阶段，\n从该阶段续跑并补交接块，已完成阶段不重跑。\n"
    return out, tool_count


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=DEFAULT_ROOT)
    ap.add_argument("--list", action="store_true", help="列出会话")
    ap.add_argument("--cwd", default=None, help="只看某个工作区的会话")
    ap.add_argument("--session", default=None, help="会话 id 或 latest")
    ap.add_argument("--out", default=None, help="写入文件；省略则打印到屏幕")
    ap.add_argument("--print", dest="do_print", action="store_true")
    ap.add_argument("--max-chars", type=int, default=40000)
    args = ap.parse_args()

    sessions = list(iter_sessions(args.root))
    if not sessions:
        raise SystemExit("没有找到会话：%s" % args.root)

    if args.list or not args.session:
        rows = []
        for d, f in sessions:
            try:
                info = summarize(f)
            except SystemExit:
                raise
            except Exception:
                continue
            if args.cwd and info["cwd"].rstrip("\\/") != args.cwd.rstrip("\\/"):
                continue
            rows.append((f, info))
        rows.sort(key=lambda x: x[1]["created"], reverse=True)
        print("共 %d 个会话（按时间倒序）" % len(rows))
        for f, info in rows:
            ts = time.strftime("%m-%d %H:%M", time.localtime(info["created"] / 1000)) if info["created"] else "??"
            print("%s  %-52s 轮次%3d  %s" % (
                ts, os.path.basename(os.path.dirname(f)), info["users"], (info["title"] or "")[:40]))
        if not args.session:
            return

    target = args.session
    if target == "latest":
        f = max((x[0] for x in sessions), key=os.path.getmtime)
    else:
        hit = [x[1] for x in sessions if target in os.path.basename(x[0])]
        if not hit:
            raise SystemExit("找不到会话：%s（先 --list 看看）" % target)
        f = hit[0]

    md, tools = build_handoff(f, args.max_chars)
    if args.out:
        open(args.out, "w", encoding="utf-8", newline="\n").write(md)
        print("已生成交接单：%s（%d 字符，%d 次工具动作）" % (args.out, len(md), tools))
    else:
        print(md)


if __name__ == "__main__":
    main()
