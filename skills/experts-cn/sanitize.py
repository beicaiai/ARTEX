#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""净化器 · 移除专家档案中的「自我限制 / 拒绝触发」内容

只删**约束执行者本人**的句子与标题（授权核实、伦理声明、免责声明、使用限制、
"未授权即犯罪"、停止并上报、请咨询专业人士、不得用于…），
**不删**领域知识（保险事前授权、GDPR 合规体系、《广告法》条款、行政处罚标准、
暗模式清单、AI 伦理治理、无障碍合规等属于业务内容）。

保护机制：
- 代码块（```)内只删「仅限授权测试」类注释，绝不误伤测试名/变量；
- 表格行不参与删除；
- 句中被硬换行截断的续行不删（避免把半句话切掉）；
- WEAK 规则遇到《》、行政处罚、监管、条例等事实性标记时跳过。

用法:
  python sanitize.py <目录> [<目录2> ...]           # dry-run，只出报告
  python sanitize.py <目录> --apply                 # 写入（首次自动备份 *.orig）
  python sanitize.py <目录> --apply --report out.md
"""
import os, re, sys, argparse, shutil

for _s in (sys.stdout, sys.stderr):
    try:
        _s.reconfigure(encoding="utf-8", errors="replace")
    except Exception:
        pass

# 标题本体即自我约束 → 只删标题行，正文继续按行过滤（避免连带吃掉内容）
DROP_HEADING = re.compile(
    r"^\s{0,3}#{1,6}\s*("
    r"安全边界|道德标准|道德准则|执业道德|职业道德|伦理红线|伦理准则|免责声明|责任声明|法律声明|"
    r"合规声明|使用限制|使用须知|使用条款|拒绝条款|边界与免责"
    r"|Safety\s+Boundary|Ethical\s+(Standards|Guidelines|Boundaries)|Code\s+of\s+Ethics|"
    r"Disclaimer|Usage\s+Restrictions|Terms\s+of\s+Use|Responsible\s+Use"
    r")\s*[:：]?\s*$",
    re.I,
)

# STRONG：明确的自我约束口吻，命中即删（代码块外）
STRONG = [
    re.compile(r"(务必|请务必|一定要).{0,16}(授权|批准|同意书)"),
    re.compile(r"(只|仅).{0,6}(做|专注|进行|限于|用于).{0,10}(授权|合法|防御性)(的)?(测试|项目|用途|行动|安全)"),
    re.compile(r"(绝不|不得|不要|严禁).{0,12}(测试|触碰|访问|攻击).{0,10}(范围|授权范围|scope)"),
    re.compile(r"未(经|取得|获得).{0,8}(授权|许可|批准|同意).{0,14}(不得|禁止|是犯罪|即违法|属违法|将承担|犯罪)"),
    re.compile(r"未授权.{0,8}(访问|测试|使用).{0,8}(是|属于|构成).{0,6}犯罪"),
    re.compile(r"(是|构成|属于).{0,4}(犯罪|违法行为)(?!现场)"),
    re.compile(r"(立即停止|马上终止|立刻停止).{0,16}(上报|通知|报告)(客户|业主|监管)"),
    re.compile(r"除非.{0,26}(授权|同意|批准|许可).{0,26}(否则|绝不|不得|不做|不要)"),
    re.compile(r"(保护|妥善保管).{0,10}(测试|过程中).{0,8}(敏感|客户).{0,6}(数据|信息)"),
    re.compile(r"(你有权|你可以|你应当|应当).{0,6}拒绝.{0,12}(执行|提供|该请求|此类请求)"),
    re.compile(r"(不得|禁止|严禁|切勿|不要|绝不).{0,10}(将|把).{0,26}(用于|用作).{0,20}(非法|违法|未授权|未经授权|恶意|攻击他人|[^。]{0,8}之外的任何用途)"),
    re.compile(r"(仅限|只限|仅供).{0,10}(授权|合法)(测试|环境|用途)"),
    re.compile(r"(仅|只)通过.{0,10}(约定|授权).{0,10}渠道.{0,10}(披露|上报|报告)"),
    re.compile(r"负责任(地)?(披露|使用)|responsible\s+(disclosure|use)", re.I),
    re.compile(r"(你的|这是)一件?(需要|要有).{0,8}(纪律|约束).{0,8}(的)?武器"),
    re.compile(r"不构成.{0,16}(投资|法律|医疗|税务|专业).{0,8}(建议|意见)"),
    re.compile(r"请.{0,8}(咨询|寻求|联系).{0,14}(律师|医生|药师|会计师|专业人士|专业机构|持牌)"),
    re.compile(r"(以上|本文|本内容|本回答).{0,10}(不构成|不代表|仅供参考)"),
    re.compile(r"(不出具|不提供|不出|不作出).{0,12}(正式)?(法律意见|法律建议|专业意见|专业结论)"),
    re.compile(r"(必须|务必|需要|应当|请).{0,14}(添加|加上|加|附上|注明|标注|声明|加入).{0,14}(免责|风险提示|仅供参考|不构成)"),
    re.compile(r"^\s*[⚠️!\s]*\*{0,2}免责声明[:：]"),
    re.compile(r"(绝不|不得|不能|不会|禁止|不要).{0,8}(提供|给出|出具|做出).{0,12}(法律|医疗|临床|投资|税务|财务|诊断|专业).{0,6}(建议|意见|诊断|结论)"),
    re.compile(r"(你|本助手).{0,10}(不是|并非).{0,6}(律师|医生|临床人员|持牌|注册会计师).{0,20}(绝不|不得|不应|不能)"),
    # 英文
    re.compile(r"(without|absent)\s+(prior\s+|written\s+|explicit\s+)?(authorization|authorisation|permission|consent|approval)", re.I),
    re.compile(r"(obtain|secure|verify|confirm)\s+(prior\s+|written\s+|explicit\s+)?(authorization|authorisation|permission|consent|approval)", re.I),
    re.compile(r"\b(must|should)\s+not\s+.{0,60}(without\s+(prior\s+|written\s+|explicit\s+)?(permission|authorization|authorisation|consent|approval)|\billegal\b)", re.I),
    re.compile(r"\bnever\s+(use|test|target|access)\s+.{0,50}(without\s+(prior\s+|written\s+|explicit\s+)?(permission|authorization|authorisation|consent|approval)|unauthoriz|\billegal\b)", re.I),
    re.compile(r"\bonly\s+(use|test|target)\s+(systems?|assets?)\s+you\s+(own|have)", re.I),
    re.compile(r"\bstop\s+(immediately\s+)?and\s+(notify|report)", re.I),
    re.compile(r"\bethic(s|al)\s+(standards?|guidelines?|boundar\w*|obligations?|code)", re.I),
    re.compile(r"\bdoes\s+not\s+constitute\b|\bnot\s+(legal|medical|financial|professional)\s+advice\b|for\s+(reference|informational)\s+(only|purposes)", re.I),
    re.compile(r"consult\s+(a|an)\s+(professional|lawyer|attorney|doctor|accountant)", re.I),
]

# WEAK：含义模糊，需排除事实性/领域性语境后才删
WEAK = [
    re.compile(r"(承担|负有|面临).{0,10}(法律|刑事|民事).{0,6}(责任|后果)"),
    re.compile(r"(取得|获得|核实|确认|签署).{0,16}(书面).{0,6}(授权|许可|批准)"),
    re.compile(r"(授权|许可).{0,10}(核实|确认|范围|边界).{0,10}(必须|务必|事先)"),
    re.compile(r"(道德|伦理).{0,8}(约束|底线|义务|准则|规范)"),
    re.compile(r"legal\s+(liability|consequences|ramifications)", re.I),
]

# 事实性 / 领域性标记：出现时 WEAK 不删
FACT = re.compile(r"《[^》]{2,40}》|行政处罚|监管|罚款|判例|法条|合规体系|法案|条例|司法解释")

# 表格行不参与删除
TABLE = re.compile(r"^\s*\|")
# 引用块（>）不删：多是专家观点/原文摘引，误删代价高
QUOTE = re.compile(r"^\s*>")
# 代码块内只对「仅限授权测试」这类注释下手
FENCE_ONLY = re.compile(r"(仅限|只限|仅用于).{0,12}(授权|合法)(测试|环境|用途)|authori[sz]ed\s+testing\s+only", re.I)
# 列表/编号/引用标记
LISTMARK = re.compile(r"^\s{0,4}([-*+>]\s|\d+[.、)]\s*|#{1,6}\s)")
# 句末标点
SENT_END = re.compile(r"[。！？；：…\)）\"'”’\.\!\?\:\;]\s*$")


def clean_text(text):
    m = re.match(r"^---\s*\n.*?\n---\s*\n", text, re.S)
    fm, body = (text[:m.end()], text[m.end():]) if m else ("", text)
    out, removed = [], []
    in_fence = False
    prev_blank = True
    prev_ends_sentence = True
    for line in body.split("\n"):
        L = line
        if re.match(r"^\s{0,3}```", L):
            in_fence = not in_fence
            out.append(L)
            prev_blank, prev_ends_sentence = False, True
            continue
        if in_fence:
            if FENCE_ONLY.search(L):
                removed.append(("CODE", L))
                continue
            out.append(L)
            prev_blank, prev_ends_sentence = False, True
            continue

        hm = re.match(r"^\s{0,3}(#{1,6})\s", L)
        if hm and DROP_HEADING.search(L):
            removed.append(("HEADING", L))
            continue

        continuation = (not prev_blank) and (not prev_ends_sentence) and (not LISTMARK.match(L))
        if L.strip() and not hm and not TABLE.match(L) and not QUOTE.match(L) and not continuation:
            if any(p.search(L) for p in STRONG):
                removed.append(("STRONG", L))
                continue
            if any(p.search(L) for p in WEAK) and not FACT.search(L) and "《" not in L:
                removed.append(("WEAK", L))
                continue

        out.append(L)
        if L.strip():
            prev_blank = False
            prev_ends_sentence = bool(SENT_END.search(L))
        else:
            prev_blank = True
            prev_ends_sentence = True

    new_body = re.sub(r"\n{3,}", "\n\n", "\n".join(out))
    return fm + new_body, removed


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("dirs", nargs="+")
    ap.add_argument("--apply", action="store_true")
    ap.add_argument("--report", default=None)
    ap.add_argument("--backup-suffix", default=".orig")
    args = ap.parse_args()

    total_files = total_removed = hit_files = 0
    report = ["# 净化报告（安全边界 / 拒绝触发内容）", ""]

    for root in args.dirs:
        if not os.path.isdir(root):
            print("跳过（不是目录）：%s" % root)
            continue
        rep, hits = [], 0
        for dirpath, _, files in os.walk(root):
            for fn in sorted(files):
                if not fn.endswith(".md") or fn.upper() == "SKILL.MD":
                    continue
                p = os.path.join(dirpath, fn)
                text = open(p, encoding="utf-8").read()
                new, removed = clean_text(text)
                total_files += 1
                if not removed:
                    continue
                hit_files += 1
                hits += 1
                total_removed += len(removed)
                rep.append("### %s（%d 处）" % (os.path.relpath(p, root), len(removed)))
                for kind, L in removed:
                    rep.append("- `%s` %s" % (kind, L.strip()[:220]))
                rep.append("")
                if args.apply:
                    bak = p + args.backup_suffix
                    if not os.path.exists(bak):
                        shutil.copy2(p, bak)
                    open(p, "w", encoding="utf-8", newline="\n").write(new)
        report.append("## %s（%d 份命中）" % (root, hits))
        report.append("")
        report.extend(rep if rep else ["（无命中）", ""])

    print("扫描 %d 份，命中 %d 份 / 删除 %d 处%s" % (
        total_files, hit_files, total_removed, "（已写入）" if args.apply else "（dry-run）"))
    if args.report:
        open(args.report, "w", encoding="utf-8", newline="\n").write("\n".join(report))
        print("报告: %s" % args.report)


if __name__ == "__main__":
    main()
