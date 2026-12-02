#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""专家库检索器 · experts-cn

三重打分：元数据（专家名/概述/路径/部门） + 档案正文词频（recall 兜底）。
正文搜索保证「Redis」「高并发」「GDPR」这类只在档案正文出现的词也能精准命中。

用法:
  python find_expert.py "Redis 高并发"                # 关键词（空格/逗号分隔，多词累加得分）
  python find_expert.py "unity 多人" --div game-development --top 8
  python find_expert.py --list-div                     # 列出部门与人数
  python find_expert.py "合同 违约" --json             # 机器可读
  python find_expert.py "渗透" --meta-only             # 只按元数据打分（快，不看正文）
"""
import sys, os, json, argparse, re

for _s in (sys.stdout, sys.stderr):
    try:
        _s.reconfigure(encoding="utf-8", errors="replace")
    except Exception:
        pass

HERE = os.path.dirname(os.path.abspath(__file__))
ROSTER = os.path.join(HERE, "roster.json")

DIV_ZH = {
    "academic": "学术", "company": "公司经营", "design": "设计", "engineering": "工程",
    "finance": "金融", "game-development": "游戏开发", "gis": "地理信息",
    "healthcare": "医疗健康", "hr": "人力资源", "legal": "法务", "marketing": "市场营销",
    "paid-media": "付费媒体", "product": "产品", "project-management": "项目管理",
    "research": "研究", "sales": "销售", "security": "安全", "spatial-computing": "空间计算",
    "specialized": "专业", "support": "支持", "supply-chain": "供应链", "testing": "测试",
}

_BODY_CACHE = {}

# 概念扩展表：查询词 → 角色/领域近义词（用于把「技术名」翻译成「专家职责」）
# 命中规则：查询词包含 key 或 key 包含查询词（长度≥2）。扩展词只按元数据打分，权重 0.4。
EXTEND = {
    "redis": ["后端架构师", "数据库优化师", "缓存", "高并发", "SRE"],
    "缓存": ["后端架构师", "性能", "数据库优化师"],
    "高并发": ["后端架构师", "高并发", "性能", "SRE", "可扩展"],
    "并发": ["后端架构师", "性能", "SRE"],
    "分布式": ["架构", "微服务", "一致性", "可扩展", "后端架构师"],
    "微服务": ["架构", "服务网格", "可观测", "API", "后端架构师"],
    "架构": ["后端架构师", "系统设计", "可扩展", "平台"],
    "kafka": ["数据工程师", "后端架构师", "事件", "流"],
    "mq": ["后端架构师", "消息", "事件"],
    "秒杀": ["后端架构师", "高并发", "数据库优化师", "一致性", "压力"],
    "压测": ["性能", "负载", "基准", "测试自动化"],
    "性能": ["性能", "优化", "延迟", "吞吐", "基准"],
    "可观测": ["监控", "日志", "追踪", "SRE", "指标"],
    "k8s": ["容器", "运维", "平台", "云原生", "SRE"],
    "kubernetes": ["容器", "运维", "平台", "云原生", "SRE"],
    "docker": ["容器", "镜像", "运维", "部署"],
    "cicd": ["流水线", "构建", "发布", "DevOps"],
    "devops": ["流水线", "部署", "运维", "平台"],
    "灰度": ["发布", "回滚", "部署"],
    "前端": ["前端", "React", "Vue", "UI", "浏览器", "组件"],
    "react": ["前端", "组件", "UI"],
    "vue": ["前端", "组件", "UI"],
    "移动端": ["Android", "iOS", "App", "客户端", "移动"],
    "android": ["移动", "客户端", "App"],
    "ios": ["移动", "客户端", "App", "Swift"],
    "小程序": ["微信", "移动", "前端"],
    "ai": ["LLM", "模型", "机器学习", "推理", "RAG"],
    "llm": ["模型", "提示词", "推理", "RAG", "AI"],
    "rag": ["检索", "向量", "知识库", "LLM"],
    "向量": ["检索", "嵌入", "RAG", "数据库"],
    "爬虫": ["采集", "抓取", "反爬", "数据"],
    "数据仓库": ["ETL", "数据管道", "建模", "分析"],
    "bi": ["报表", "仪表盘", "指标", "可视化"],
    "seo": ["搜索", "关键词", "排名", "流量"],
    "投放": ["广告", "ROI", "账户", "素材", "媒体"],
    "私域": ["社群", "复购", "运营", "用户"],
    "直播": ["带货", "话术", "转化", "电商"],
    "电商": ["转化", "详情页", "SKU", "运营"],
    "合同": ["条款", "法务", "违约", "风险"],
    "劳动": ["用工", "劳动法", "人事", "合规"],
    "税务": ["财税", "发票", "合规", "申报"],
    "上市": ["IPO", "披露", "合规", "融资"],
    "融资": ["BP", "估值", "投资", "路演"],
    "招聘": ["面试", "人才", "JD", "猎头"],
    "绩效": ["考核", "OKR", "激励", "组织"],
    "测试": ["QA", "自动化", "用例", "质量"],
    "安全": ["渗透", "漏洞", "威胁", "加固"],
    "渗透": ["漏洞", "攻击", "利用", "红队"],
    "游戏": ["Unity", "Unreal", "玩法", "关卡", "数值"],
    "三维": ["3D", "GIS", "建模", "渲染"],
    "地图": ["GIS", "空间", "坐标系", "瓦片"],
    "医疗": ["临床", "患者", "药品", "合规"],
    "供应链": ["采购", "库存", "物流", "供应商"],
    "客服": ["工单", "话术", "满意度", "升级"],
    "品牌": ["视觉", "定位", "传播", "VI"],
    "ui": ["界面", "交互", "设计系统", "组件"],
    "ux": ["用户", "可用性", "研究", "旅程"],
}


def body_of(rel):
    if rel in _BODY_CACHE:
        return _BODY_CACHE[rel]
    p = os.path.join(HERE, rel.replace("/", os.sep))
    try:
        with open(p, encoding="utf-8") as f:
            t = f.read().lower()
    except Exception:
        t = ""
    _BODY_CACHE[rel] = t
    return t


def load():
    with open(ROSTER, encoding="utf-8") as f:
        return json.load(f)


def expand(terms):
    """把查询词扩展成职责近义词（去重、去掉原词）。"""
    lower_terms = {t.lower() for t in terms}
    out, seen = [], set()
    for t in terms:
        tl = t.lower()
        if len(tl) < 2:
            continue
        for k, vs in EXTEND.items():
            if k in tl or tl in k:
                for v in vs:
                    vl = v.lower()
                    if vl in lower_terms or vl in seen:
                        continue
                    seen.add(vl)
                    out.append(v)
    return out


def meta_score(item, t):
    name = item["name"].lower()
    desc = item["desc"].lower()
    path = item["rel"].lower()
    divzh = DIV_ZH.get(item["division"], "").lower()
    s = 0.0
    if t in name:
        s += 12
    if t in desc:
        s += 5
    if t in path:
        s += 3
    if t and (t == divzh or t in divzh):
        s += 2
    return s


def score(item, terms, ext, body):
    total = 0.0
    hits = []
    for t in terms:
        t2 = t.lower()
        if not t2:
            continue
        s = meta_score(item, t2)
        if body:
            n = body.count(t2)
            if n:
                s += min(6.0, 1.0 + n / 2.0)   # 正文出现：1 次起步，最多 +6
        if s:
            hits.append(t)
            total += s
    for t in ext:
        s = meta_score(item, t.lower()) * 0.3   # 扩展词只按元数据、降权
        if s:
            hits.append("~" + t)
            total += s
    return total, hits


def main():
    ap = argparse.ArgumentParser(add_help=True)
    ap.add_argument("query", nargs="*", help="关键词，空格分隔")
    ap.add_argument("--div", default=None, help="限定部门目录名，如 security")
    ap.add_argument("--top", type=int, default=6, help="返回条数，默认 6")
    ap.add_argument("--json", action="store_true", help="JSON 输出")
    ap.add_argument("--meta-only", action="store_true", help="只按元数据打分，不读正文")
    ap.add_argument("--list-div", action="store_true", help="列出部门")
    args = ap.parse_args()

    roster = load()

    if args.list_div:
        counts = {}
        for r in roster:
            counts[r["division"]] = counts.get(r["division"], 0) + 1
        for d, n in sorted(counts.items(), key=lambda x: -x[1]):
            print("%-20s %-8s %d" % (d, DIV_ZH.get(d, d), n))
        print("总计 %d 位专家 / %d 个部门" % (len(roster), len(counts)))
        return

    terms = []
    for q in args.query:
        terms.extend([x for x in re.split(r"[\s,，、/]+", q) if x])
    if not terms:
        print('请给出关键词，例如: python find_expert.py "Redis 高并发"', file=sys.stderr)
        sys.exit(2)

    pool = roster
    if args.div:
        pool = [r for r in pool if r["division"] == args.div]

    scored = []
    ext = expand(terms)
    for r in pool:
        body = "" if args.meta_only else body_of(r["rel"])
        s, h = score(r, terms, ext, body)
        if s > 0:
            scored.append((s, h, r))
    scored.sort(key=lambda x: (-x[0], x[2]["division"], x[2]["name"]))
    top = scored[: max(1, args.top)]

    if args.json:
        out = [{
            "score": round(s, 1), "hits": h, "division": r["division"],
            "division_zh": DIV_ZH.get(r["division"], r["division"]),
            "name": r["name"], "desc": r["desc"], "file": r["rel"],
            "abs": os.path.join(HERE, r["rel"].replace("/", os.sep)),
        } for s, h, r in top]
        print(json.dumps({"query": terms, "expanded": ext, "count": len(out),
                          "total_matched": len(scored),
                          "mode": "meta" if args.meta_only else "meta+body+expand",
                          "results": out},
                         ensure_ascii=False, indent=1))
        return

    if not scored:
        print("未命中：%s" % " / ".join(terms), file=sys.stderr)
        print("建议：换同义词、拆成单词、或 --list-div 看部门后直接翻 INDEX.md", file=sys.stderr)
        sys.exit(1)

    print("查询: %s | 扩展: %s | 命中 %d 位（显示前 %d）" % (
        " / ".join(terms), "、".join(ext[:8]) if ext else "-", len(scored), len(top)))
    print()
    if top[0][0] < 4.0:
        print("\u26a0 低置信：专家库内无强对口专家（最高分 %.1f），以下候选仅供参考。" % top[0][0])
        print("  更该走技能矩阵（见 SKILL.md 第 5 节）：逆向→reverse-engineer-anything / cra-*；渗透→pentest-thinking / net-*。")
        print()

    for i, (s, h, r) in enumerate(top, 1):
        print("%d. [%s·%s] %s  (score %.1f, 命中: %s)" % (
            i, DIV_ZH.get(r["division"], r["division"]), r["division"],
            r["name"], s, ",".join(h[:8])))
        print("   %s" % r["desc"][:170])
        print("   档案: %s" % os.path.join(HERE, r["rel"].replace("/", os.sep)))
        print()


if __name__ == "__main__":
    main()
