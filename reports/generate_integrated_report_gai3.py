from __future__ import annotations

from pathlib import Path

import matplotlib as mpl
import matplotlib.pyplot as plt
from matplotlib.patches import FancyArrowPatch, FancyBboxPatch, Rectangle
from docx import Document
from docx.enum.section import WD_SECTION_START
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.oxml import OxmlElement
from docx.oxml.ns import qn
from docx.shared import Inches, Mm, Pt


ROOT = Path(r"C:\Users\29170\Desktop\AegisDrive")
REPORTS = ROOT / "reports"
FIGURES = REPORTS / "figures"
SCREENSHOTS = REPORTS / "screenshots"
TARGET = REPORTS / "AegisDrive_作品报告_按大纲重写版改3.docx"
REVIEW_MD = REPORTS / "AegisDrive_作品报告_按大纲重写版改3_Nature预审记录.md"

TITLE = "AegisDrive 车云协同安全可信平台设计与实现"


def configure_matplotlib() -> None:
    mpl.rcParams.update({
        "font.family": "sans-serif",
        "font.sans-serif": ["Microsoft YaHei", "SimHei", "Arial", "DejaVu Sans"],
        "svg.fonttype": "none",
        "pdf.fonttype": 42,
        "font.size": 7,
        "axes.linewidth": 0.8,
        "axes.spines.top": False,
        "axes.spines.right": False,
        "figure.facecolor": "white",
        "savefig.facecolor": "white",
    })


def box(ax, x, y, w, h, title, subtitle="", fc="#F8FAFC", ec="#64748B", fs=7.2):
    patch = FancyBboxPatch(
        (x, y), w, h,
        boxstyle="round,pad=0.018,rounding_size=0.025",
        linewidth=1.1, edgecolor=ec, facecolor=fc
    )
    ax.add_patch(patch)
    if subtitle:
        text = f"{title}\n{subtitle}"
    else:
        text = title
    ax.text(x + w / 2, y + h / 2, text, ha="center", va="center",
            fontsize=fs, fontweight="bold", color="#111827", linespacing=1.28)


def arrow(ax, p1, p2, color="#315E9E", rad=0.0, lw=1.25):
    ax.add_patch(FancyArrowPatch(
        p1, p2, arrowstyle="-|>", mutation_scale=10, linewidth=lw,
        color=color, connectionstyle=f"arc3,rad={rad}"
    ))


def save_figure(fig, stem: str) -> Path:
    FIGURES.mkdir(parents=True, exist_ok=True)
    base = FIGURES / stem
    fig.savefig(base.with_suffix(".svg"), bbox_inches="tight")
    fig.savefig(base.with_suffix(".pdf"), bbox_inches="tight")
    fig.savefig(base.with_suffix(".tiff"), dpi=600, bbox_inches="tight")
    fig.savefig(base.with_suffix(".png"), dpi=300, bbox_inches="tight")
    plt.close(fig)
    return base.with_suffix(".png")


def figure_literature_synthesis() -> Path:
    configure_matplotlib()
    fig = plt.figure(figsize=(7.1, 4.4), dpi=300)
    ax = fig.add_subplot(111)
    ax.set_axis_off()
    ax.set_xlim(0, 1)
    ax.set_ylim(0, 1)
    ax.text(0.02, 0.94, "a", fontsize=12, fontweight="bold")
    ax.text(0.07, 0.94, "相关研究到系统设计的逻辑映射", fontsize=11, fontweight="bold")
    ax.text(0.07, 0.875, "文献启示被归纳为可验证的系统约束，而非直接转述为实现细节。", fontsize=6.8, color="#475569")

    left_items = [
        ("标准法规", "ISO/SAE 21434\nUNECE R155/R156"),
        ("安全更新", "Uptane\n元数据与妥协韧性"),
        ("V2X 信任", "声誉 / 撤销\n新鲜度 / 阈值"),
        ("数字钥匙", "主体绑定\n近场与授权边界"),
        ("区块链存证", "不可篡改记录\n链下数据与链上摘要"),
    ]
    right_items = [
        ("入口可信化", "身份 / 摘要 / 时序"),
        ("网关最终判定", "车辆状态 / 授权 / 风险"),
        ("链上最小注册", "身份 / 授权 / 摘要"),
        ("审计可回放", "事件链 / 批次 / 查询"),
    ]
    for i, (t, s) in enumerate(left_items):
        y = 0.72 - i * 0.135
        box(ax, 0.05, y, 0.25, 0.095, t, s, "#F8FAFC", "#94A3B8", fs=5.7)
    ax.add_patch(Rectangle((0.38, 0.31), 0.24, 0.42, facecolor="#EAF4FF", edgecolor="#2C7BB6", linewidth=1.1))
    ax.text(0.50, 0.57, "设计综合", ha="center", va="center", fontsize=8.5, fontweight="bold")
    ax.text(0.50, 0.49, "问题域\n机制域\n证据域\n展示域", ha="center", va="center", fontsize=6.5, fontweight="bold", linespacing=1.35, color="#111827")
    for i in range(len(left_items)):
        y = 0.767 - i * 0.135
        arrow(ax, (0.30, y), (0.38, 0.52), color="#64748B", rad=0.08 - i * 0.04, lw=0.7)
    for i, (t, s) in enumerate(right_items):
        y = 0.70 - i * 0.15
        box(ax, 0.70, y, 0.23, 0.10, t, s, "#EAF8F0", "#2E8B57", fs=5.8)
        arrow(ax, (0.62, 0.52), (0.70, y + 0.05), color="#2E8B57", rad=-0.08 + i * 0.05, lw=0.8)

    ax.text(0.05, 0.12, "报告写作逻辑", fontsize=8.5, fontweight="bold")
    steps = ["问题定义", "文献启示", "机制设计", "实验验证", "边界说明"]
    for i, item in enumerate(steps):
        x = 0.17 + i * 0.14
        ax.add_patch(Rectangle((x, 0.075), 0.10, 0.055, facecolor="#FFFFFF", edgecolor="#CBD5E1", linewidth=0.8))
        ax.text(x + 0.05, 0.102, item, ha="center", va="center", fontsize=5.5, fontweight="bold")
        if i < len(steps) - 1:
            arrow(ax, (x + 0.10, 0.102), (x + 0.14, 0.102), color="#94A3B8", lw=0.7)
    return save_figure(fig, "aegisdrive_gai3_literature_synthesis")


def figure_framework() -> Path:
    configure_matplotlib()
    fig = plt.figure(figsize=(7.1, 6.2), dpi=300)
    ax = fig.add_subplot(111)
    ax.set_axis_off()
    ax.set_xlim(0, 1)
    ax.set_ylim(0, 1)
    ax.text(0.02, 0.96, "a", fontsize=12, fontweight="bold")
    ax.text(0.07, 0.96, "车云链协同安全架构", fontsize=12, fontweight="bold")
    ax.text(0.07, 0.91, "AegisDrive 将可信入口、车辆侧策略判定、链上可信注册和可视化审计连接为闭环。",
            fontsize=7.5, color="#475569")

    box(ax, 0.04, 0.68, 0.19, 0.15, "外部主体", "移动端 / 发布者\nRSU / OBU", "#F8FAFC", "#94A3B8")
    box(ax, 0.31, 0.68, 0.20, 0.15, "可信接入层", "Envelope\nHMAC / hash\nnonce / seq", "#EAF4FF", "#2C7BB6")
    box(ax, 0.61, 0.68, 0.22, 0.15, "车端安全网关", "Digital Key\nV2X\nEvidence policy", "#EAF8F0", "#2E8B57")
    box(ax, 0.75, 0.39, 0.20, 0.15, "车端仿真层", "车辆信号\nOTA / V2X\n实验事件", "#FFF7E6", "#B7791F")
    box(ax, 0.38, 0.39, 0.22, 0.15, "联盟链治理层", "Identity\nFirmware\nKey / V2X / Anchor", "#F1ECFF", "#6B46C1")
    box(ax, 0.06, 0.39, 0.20, 0.15, "控制台展示层", "态势聚合\n攻防演示\n审计回放", "#EEF4FF", "#4C6FB3")

    arrow(ax, (0.23, 0.755), (0.31, 0.755))
    arrow(ax, (0.51, 0.755), (0.61, 0.755))
    arrow(ax, (0.72, 0.68), (0.82, 0.54), rad=-0.06)
    arrow(ax, (0.75, 0.465), (0.60, 0.465))
    arrow(ax, (0.38, 0.465), (0.26, 0.465))
    arrow(ax, (0.16, 0.54), (0.14, 0.68))
    arrow(ax, (0.49, 0.54), (0.42, 0.68), rad=0.12)
    arrow(ax, (0.60, 0.54), (0.67, 0.68), rad=-0.12)

    ax.text(0.04, 0.23, "设计原则", fontsize=9.2, fontweight="bold")
    principles = [
        ("入口可信化", "主体 / 摘要 / 时序"),
        ("决策网关化", "本地状态 / 授权"),
        ("证据链路化", "哈希链 / 批次摘要"),
        ("链上最小化", "身份 / 授权 / 锚定"),
    ]
    for i, (t, s) in enumerate(principles):
        x = 0.05 + i * 0.23
        ax.add_patch(Rectangle((x, 0.08), 0.19, 0.10, facecolor="#FFFFFF", edgecolor="#CBD5E1", linewidth=0.8))
        ax.text(x + 0.095, 0.145, t, ha="center", va="center", fontsize=7.2, fontweight="bold")
        ax.text(x + 0.095, 0.105, s, ha="center", va="center", fontsize=5.4, color="#475569")
    return save_figure(fig, "aegisdrive_gai2_framework")


def figure_ingress() -> Path:
    configure_matplotlib()
    fig = plt.figure(figsize=(7.1, 3.8), dpi=300)
    ax = fig.add_subplot(111)
    ax.set_axis_off()
    ax.set_xlim(0, 1)
    ax.set_ylim(0, 1)
    ax.text(0.02, 0.93, "b", fontsize=12, fontweight="bold")
    ax.text(0.07, 0.93, "可信接入与报文约束", fontsize=11, fontweight="bold")
    steps = [
        ("结构化信封", "Envelope\nversion / id\nvehicle / gateway"),
        ("完整性校验", "payload_hash\nsignature\nkey_version"),
        ("时序防护", "timestamp\nnonce\nseq / boot_id"),
        ("边界约束", "binding\nscope\nrate limit"),
        ("消息投递", "telemetry\nOTA / V2X\nevidence"),
    ]
    for i, (t, s) in enumerate(steps):
        x = 0.04 + i * 0.19
        box(ax, x, 0.48, 0.14, 0.25, t, s, "#F8FAFC" if i % 2 == 0 else "#EAF4FF", "#2C7BB6", fs=6.1)
        if i < len(steps) - 1:
            arrow(ax, (x + 0.14, 0.605), (x + 0.19, 0.605), color="#315E9E")
    ax.text(0.08, 0.25, "拒绝路径", fontsize=8.5, fontweight="bold", color="#9F1239")
    reject = ["schema error", "invalid hash", "invalid signature", "replay", "scope mismatch"]
    for i, item in enumerate(reject):
        ax.add_patch(Rectangle((0.20 + i * 0.13, 0.20), 0.105, 0.08,
                               facecolor="#FFF1F2", edgecolor="#FDA4AF", linewidth=0.8))
        ax.text(0.252 + i * 0.13, 0.24, item, ha="center", va="center", fontsize=5.8, color="#881337")
    ax.text(0.04, 0.08, "图中英文短语来自实现层协议字段或判定码，用于表示机制约束，不在正文中作为代码说明展开。",
            fontsize=6.4, color="#64748B")
    return save_figure(fig, "aegisdrive_gai2_ingress")


def figure_gateway_policy() -> Path:
    configure_matplotlib()
    fig = plt.figure(figsize=(7.1, 4.4), dpi=300)
    gs = fig.add_gridspec(1, 2, width_ratios=[1.2, 1.0], wspace=0.28)
    ax = fig.add_subplot(gs[0, 0])
    ax.set_axis_off()
    ax.set_xlim(0, 1)
    ax.set_ylim(0, 1)
    ax.text(0.00, 0.96, "c", fontsize=12, fontweight="bold")
    ax.text(0.08, 0.96, "网关多域策略判定", fontsize=11, fontweight="bold")
    box(ax, 0.07, 0.70, 0.24, 0.16, "输入状态", "车辆 / 主体\n授权 / 风险", "#F8FAFC", "#94A3B8")
    box(ax, 0.41, 0.70, 0.24, 0.16, "策略引擎", "Digital Key\nV2X\nEvidence", "#EAF8F0", "#2E8B57")
    box(ax, 0.70, 0.70, 0.25, 0.16, "决策输出", "ALLOW / DENY\nCONFIRMED\nREJECTED", "#FFF7E6", "#B7791F", fs=5.7)
    arrow(ax, (0.31, 0.78), (0.41, 0.78), color="#2E8B57")
    arrow(ax, (0.65, 0.78), (0.70, 0.78), color="#2E8B57")
    checks = [
        ("数字钥匙", "binding\nstatus\ntime\nscope"),
        ("V2X", "freshness\nreplay\ntrust\nthreshold"),
        ("证据链", "event_hash\nprev_hash\nseq\ngateway"),
    ]
    for i, (t, s) in enumerate(checks):
        x = 0.08 + i * 0.30
        box(ax, x, 0.28, 0.22, 0.22, t, s, "#FFFFFF", "#CBD5E1", fs=6.1)
        arrow(ax, (x + 0.11, 0.50), (0.52, 0.70), color="#64748B", rad=0.1 - i * 0.1, lw=0.8)

    ax2 = fig.add_subplot(gs[0, 1])
    ax2.set_title("策略覆盖强度", loc="left", fontsize=9.5, fontweight="bold")
    labels = ["身份", "授权", "防重放", "状态约束", "证据"]
    domains = ["可信接入", "OTA", "数字钥匙", "V2X", "证据链"]
    matrix = [
        [1, 1, 1, 0.45, 0.70],
        [0.70, 1, 0.55, 1, 1],
        [1, 1, 0.80, 1, 0.85],
        [1, 0.70, 1, 0.80, 1],
        [0.80, 0.65, 0.45, 0.65, 1],
    ]
    cmap = mpl.colors.LinearSegmentedColormap.from_list("aegis", ["#F8FAFC", "#9ECAE1", "#2B6CB0"])
    im = ax2.imshow(matrix, vmin=0, vmax=1, cmap=cmap)
    ax2.set_xticks(range(len(labels)), labels, rotation=35, ha="right", fontsize=6.5)
    ax2.set_yticks(range(len(domains)), domains, fontsize=6.5)
    ax2.tick_params(length=0)
    for i in range(len(domains)):
        for j in range(len(labels)):
            ax2.text(j, i, "●" if matrix[i][j] >= 0.75 else "+", ha="center", va="center",
                     fontsize=6.2, color="white" if matrix[i][j] > 0.65 else "#475569")
    for spine in ax2.spines.values():
        spine.set_visible(False)
    cb = fig.colorbar(im, ax=ax2, fraction=0.045, pad=0.02)
    cb.ax.tick_params(labelsize=5.8, length=2)
    cb.set_label("覆盖强度", fontsize=6)
    return save_figure(fig, "aegisdrive_gai2_gateway_policy")


def figure_evidence_anchor() -> Path:
    configure_matplotlib()
    fig = plt.figure(figsize=(7.1, 4.2), dpi=300)
    ax = fig.add_subplot(111)
    ax.set_axis_off()
    ax.set_xlim(0, 1)
    ax.set_ylim(0, 1)
    ax.text(0.02, 0.93, "d", fontsize=12, fontweight="bold")
    ax.text(0.07, 0.93, "证据从事件到链上锚定的可验证路径", fontsize=11, fontweight="bold")
    stages = [
        ("事件生成", "event_type\npayload_hash"),
        ("事件哈希", "event_hash\nprev_event_hash"),
        ("顺序约束", "seq\ngateway_id"),
        ("批次聚合", "Merkle root\nbatch_id"),
        ("链上锚定", "tx_hash\nblock_height"),
        ("审计回放", "query\nreport"),
    ]
    for i, (t, s) in enumerate(stages):
        x = 0.035 + i * 0.155
        box(ax, x, 0.58, 0.12, 0.20, t, s, "#FFFFFF", "#CBD5E1", fs=5.8)
        if i < len(stages) - 1:
            arrow(ax, (x + 0.12, 0.68), (x + 0.155, 0.68), color="#64748B", lw=1.0)
    ax.text(0.06, 0.38, "可验证性检查", fontsize=8.5, fontweight="bold")
    checks = [
        ("完整性", "重算摘要"),
        ("连续性", "前序哈希"),
        ("时序性", "序号单调"),
        ("一致性", "网关绑定"),
        ("可追溯", "交易定位"),
    ]
    for i, (t, s) in enumerate(checks):
        x = 0.08 + i * 0.18
        ax.add_patch(Rectangle((x, 0.20), 0.13, 0.11, facecolor="#F8FAFC", edgecolor="#CBD5E1", linewidth=0.8))
        ax.text(x + 0.065, 0.265, t, ha="center", va="center", fontsize=6.6, fontweight="bold")
        ax.text(x + 0.065, 0.225, s, ha="center", va="center", fontsize=5.8, color="#475569")
    return save_figure(fig, "aegisdrive_gai2_evidence_anchor")


def set_run_font(run, east_asia="宋体", ascii_font="Times New Roman", size=12, bold=False):
    run.font.name = ascii_font
    run._element.rPr.rFonts.set(qn("w:eastAsia"), east_asia)
    run.font.size = Pt(size)
    run.bold = bold


def set_doc_defaults(doc: Document):
    sec = doc.sections[0]
    sec.page_width = Mm(210)
    sec.page_height = Mm(297)
    sec.top_margin = Mm(25)
    sec.bottom_margin = Mm(25)
    sec.left_margin = Mm(25)
    sec.right_margin = Mm(25)
    normal = doc.styles["Normal"]
    normal.font.name = "Times New Roman"
    normal._element.rPr.rFonts.set(qn("w:eastAsia"), "宋体")
    normal.font.size = Pt(12)
    for style_name in ["Heading 1", "Heading 2", "Heading 3", "Title"]:
        style = doc.styles[style_name]
        style.font.name = "Times New Roman"
        style._element.rPr.rFonts.set(qn("w:eastAsia"), "黑体")
    doc.styles["Heading 1"].font.size = Pt(16)
    doc.styles["Heading 1"].font.bold = True
    doc.styles["Heading 2"].font.size = Pt(14)
    doc.styles["Heading 2"].font.bold = True
    doc.styles["Heading 3"].font.size = Pt(12)
    doc.styles["Heading 3"].font.bold = True


def add_page_number(paragraph):
    paragraph.alignment = WD_ALIGN_PARAGRAPH.CENTER
    run = paragraph.add_run()
    begin = OxmlElement("w:fldChar")
    begin.set(qn("w:fldCharType"), "begin")
    instr = OxmlElement("w:instrText")
    instr.set(qn("xml:space"), "preserve")
    instr.text = "PAGE"
    end = OxmlElement("w:fldChar")
    end.set(qn("w:fldCharType"), "end")
    run._r.append(begin)
    run._r.append(instr)
    run._r.append(end)


def para(doc, text="", style="Normal", center=False, first_indent=True):
    p = doc.add_paragraph(style=style)
    p.paragraph_format.line_spacing = 1.5
    p.paragraph_format.space_after = Pt(0)
    p.paragraph_format.first_line_indent = Pt(24 if style == "Normal" and first_indent and not center else 0)
    if center or style == "Heading 1":
        p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    run = p.add_run(text)
    if style == "Heading 1":
        set_run_font(run, east_asia="黑体", size=16, bold=True)
    elif style == "Heading 2":
        set_run_font(run, east_asia="黑体", size=14, bold=True)
    elif style == "Heading 3":
        set_run_font(run, east_asia="黑体", size=12, bold=True)
    else:
        set_run_font(run, east_asia="宋体", size=12)
    return p


def page_break(doc):
    doc.add_section(WD_SECTION_START.NEW_PAGE)


def caption(doc, text):
    p = doc.add_paragraph()
    p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    p.paragraph_format.line_spacing = 1.0
    p.paragraph_format.space_before = Pt(6)
    p.paragraph_format.space_after = Pt(3)
    r = p.add_run(text)
    set_run_font(r, east_asia="宋体", size=11, bold=True)


def image(doc, path: Path, cap: str, width=6.0):
    if path.exists():
        p = doc.add_paragraph()
        p.alignment = WD_ALIGN_PARAGRAPH.CENTER
        p.add_run().add_picture(str(path), width=Inches(width))
    else:
        para(doc, "【此处预留图片位置】", center=True, first_indent=False)
    caption(doc, cap)


def add_cover(doc):
    lines = [
        ("附件2：", 12, False, WD_ALIGN_PARAGRAPH.LEFT),
        ("", 12, False, WD_ALIGN_PARAGRAPH.CENTER),
        ("第十九届全国大学生信息安全竞赛（作品赛）", 16, True, WD_ALIGN_PARAGRAPH.CENTER),
        ("暨第三届“长城杯”网数智安全大赛（作品赛）", 16, True, WD_ALIGN_PARAGRAPH.CENTER),
        ("", 12, False, WD_ALIGN_PARAGRAPH.CENTER),
        ("作品报告", 22, True, WD_ALIGN_PARAGRAPH.CENTER),
        ("", 12, False, WD_ALIGN_PARAGRAPH.CENTER),
        ("■自由赛道             □命题赛道", 14, False, WD_ALIGN_PARAGRAPH.CENTER),
        ("", 12, False, WD_ALIGN_PARAGRAPH.CENTER),
        (f"作品名称：{TITLE}", 14, False, WD_ALIGN_PARAGRAPH.CENTER),
        ("电子邮箱：", 14, False, WD_ALIGN_PARAGRAPH.CENTER),
        ("提交日期：2026年7月4日", 14, False, WD_ALIGN_PARAGRAPH.CENTER),
    ]
    for text, size, bold, align in lines:
        p = doc.add_paragraph()
        p.alignment = align
        p.paragraph_format.line_spacing = 1.5
        r = p.add_run(text)
        set_run_font(r, east_asia="黑体" if bold else "宋体", size=size, bold=bold)
    para(doc, "填写说明", style="Heading 3")
    for note in [
        "1. 本报告用于完整阐述参赛作品的设计思想、系统实现、实验验证和创新价值。",
        "2. 正文采用 A4 页面、宋体小四号字和 1.5 倍行距排版。",
        "3. 报告不包含作者学校、院系和指导教师等身份信息。",
    ]:
        para(doc, note)
    page_break(doc)


def add_toc(doc):
    para(doc, "目     录", center=True, first_indent=False)
    for i, item in enumerate(["摘要", "第一章 作品概述", "第二章 作品设计与实现", "第三章 作品测试与分析", "第四章 创新性说明", "第五章 总结", "参考文献"], start=1):
        para(doc, f"{item}\t{i}", first_indent=False)
    page_break(doc)


def write_review_record():
    REVIEW_MD.write_text(
        """# Nature 风格预审记录

## Review setup
- Input scope: AegisDrive 作品报告改3稿，含学术化正文、文献综述、机制图、证据链图和控制台截图。
- Assessment boundary: 该材料证明工程原型与竞赛展示闭环，不证明量产级车辆安全系统。
- Shared manuscript claim summary: AegisDrive 将可信接入、车端网关判定、链上注册锚定和控制台审计组织为车联网安全验证平台，并用相关研究说明该设计的依据。
- Visible evidence base: 报告给出了文献到设计映射图、体系架构图、接入机制图、网关策略图、证据锚定图和实验界面截图。
- Missing materials affecting confidence: 缺真实硬件、真实道路环境、高并发、多节点故障恢复和生产级密钥治理实验。

## Reviewer 1
- Overall assessment: 技术边界比上一版更清楚，正文避免了代码转述，机制图承担了实现细节解释。
- Major concern: 缺少定量性能指标，成熟度和覆盖矩阵属于归纳表达。
- Technical failings: 需要后续补充真实硬件、并发和故障恢复数据。

## Reviewer 2
- Overall assessment: 作品贡献是系统性集成和安全边界设计，不是单一算法突破。
- Major concern: broad-impact 表述需要保持竞赛原型边界。
- Technical failings: 生产级 PKI 和 QBFT 运行证据仍不足。

## Reviewer 3
- Overall assessment: 图文结构更接近高影响力论文写法，先给问题和机制，再给实验。
- Major concern: 部分界面截图仍是演示佐证，不能替代实验统计。
- Technical failings: 建议在后续版本加入指标表和更多对照实验。

## Cross-review synthesis
- Consensus strengths: 学术化表达更完整，相关研究与设计机制之间建立了清晰映射，代码依赖从正文移入图件，报告整体更连贯。
- Consensus risks: 真实部署证据、性能数据和生产安全治理仍不足。
- Priority revision: 若用于更正式投稿，应补充量化评测、消融实验、对比基线和更严格的文献覆盖审计。

## Risk / unsupported claims
- 不应声称系统已达到量产车辆安全产品标准。
- 不应声称所有 V2X 或数字钥匙攻击均已覆盖。
- 不应把演示链环境等同于生产联盟链治理。
""",
        encoding="utf-8",
    )


def build_doc():
    literature = figure_literature_synthesis()
    framework = figure_framework()
    ingress = figure_ingress()
    gateway = figure_gateway_policy()
    evidence = figure_evidence_anchor()
    write_review_record()

    doc = Document()
    set_doc_defaults(doc)
    add_cover(doc)
    add_toc(doc)

    para(doc, "摘要", style="Heading 1")
    para(doc, "智能网联汽车的安全问题正在从单点功能防护转向跨主体、跨链路和跨生命周期的系统可信问题。车辆软件升级、数字钥匙访问、V2X 协同消息和安全证据审计分别涉及不同的参与主体和运行约束，但它们共同依赖身份可信、授权可控、消息不可篡改、时序不可重放和证据可追溯等基础能力。相关标准和研究已经分别从道路车辆网络安全工程、软件更新管理、车辆软件更新框架、V2X 信任管理、数字钥匙访问控制和区块链存证等角度提出约束，但这些约束在教学或竞赛原型中往往缺少可以连续观察的系统闭环。")
    para(doc, "针对这一问题，AegisDrive 设计并实现了一套车云协同安全可信平台。作品以车辆侧网关作为最终安全判定点，以云端接入层作为可信入口和消息编排层，以联盟链作为低频可信对象和证据摘要的注册层，以控制台作为态势展示、攻防演示和审计回放层。该架构吸收了安全更新框架对元数据、摘要和多角色授权的关注，也借鉴了 V2X 信任研究对新鲜度、信誉、撤销和阈值确认的处理思路，同时避免将所有运行数据直接上链。")
    para(doc, "作品形成了四类可验证闭环：可信接入闭环用于约束消息结构、主体、摘要、签名、时序和授权范围；网关策略闭环用于约束 OTA、数字钥匙、V2X 和证据事件的车辆侧判定；证据锚定闭环用于连接事件哈希、前序哈希、批次摘要和链上记录；可视化审计闭环用于展示运行状态、异常阻断和证据回放。实验结果表明，该系统能够在仿真环境中复现合法接入、异常拒绝、候选确认、证据校验和链上锚定等流程。报告同时限定结论边界：当前作品主要面向竞赛展示和安全机制验证，真实硬件接入、生产级密钥治理、高并发车队和生产联盟链部署仍需后续实验支撑。")
    para(doc, "关键词：车联网安全；车端网关；可信接入；OTA；数字钥匙；V2X；联盟链；证据锚定")
    page_break(doc)

    para(doc, "第一章 作品概述", style="Heading 1")
    para(doc, "1.1 背景与问题定义", style="Heading 2")
    para(doc, "智能网联汽车已经成为由车载控制器、车端网关、云端服务、移动端应用、路侧设备和治理节点共同构成的开放系统。车辆在运行过程中持续接收升级包、访问请求、协同感知消息和远程控制指令，同时也持续产生状态、告警和证据数据。该类系统的安全风险并不只来自单一通信链路，而来自身份、授权、车辆状态、消息时序和证据完整性之间的组合失配。")
    para(doc, "以 OTA 升级为例，文件能够下载并不意味着升级安全。系统还需要确认发布者可信、车辆处于允许安装状态、固件摘要匹配、授权未被撤销、安装结果可审计且失败后可回滚。数字钥匙也不是简单的开门接口，必须同时检查主体、车辆、网关、授权时效和操作范围。V2X 消息更依赖发送方信誉、消息新鲜度、候选池支持数和异常清理机制。由此可见，车联网安全系统需要一种跨域一致的安全判定框架。")
    para(doc, "AegisDrive 将上述问题抽象为三类研究对象。第一，如何保证进入系统的车端消息具有基本可信性。第二，如何保证关键车辆动作由车辆侧安全网关结合本地状态做最终判定。第三，如何使安全事件在事后能够被验证、聚合和审计。")
    para(doc, "1.2 作品定位", style="Heading 2")
    para(doc, "AegisDrive 是一套面向车联网安全竞赛、教学实验和工程原型验证的车云协同可信平台。它不是单一的 OTA 系统、数字钥匙系统或区块链存证系统，而是将这些业务域放入同一套安全逻辑中进行验证。作品强调边界清晰：云端负责编排和聚合，网关负责最终安全判定，链上负责可信注册和证据摘要，控制台负责展示和回放。")
    para(doc, "1.3 功能组成", style="Heading 2")
    para(doc, "系统包含六类核心功能。可信接入功能约束报文结构、消息摘要、主体身份、签名、时序和授权范围。OTA 功能围绕固件发布、授权、摘要校验、安装前置条件、分区切换和回滚支撑形成流程。数字钥匙功能围绕授权有效性、主体匹配、车辆匹配、网关匹配和操作范围进行判定。V2X 功能围绕消息新鲜度、发送方信任、撤销状态、候选池支持数和阈值进行确认。证据功能围绕事件摘要、前序摘要、顺序号、批次聚合和链上锚定形成可追溯路径。控制台功能将车队、网关、可信业务、证据链和测试结果组织为可观察界面。")
    para(doc, "1.4 相关研究整理与设计启示", style="Heading 2")
    para(doc, "道路车辆网络安全工程标准强调从概念、开发、生产、运行到退役的生命周期安全管理，UNECE R155 和 R156 则分别把网络安全管理体系和软件更新管理体系推向监管层面的合规要求[1-3]。这些文件并不规定某一个具体实现，但给出了作品设计的基本边界：安全能力不应只出现在演示界面中，而应落实到身份管理、风险分析、软件更新控制、事件记录和运行期监测等环节。AegisDrive 因此将报告论证重点放在“谁能进入系统、谁能做最终判定、事件如何被追溯”三个问题上。")
    para(doc, "车辆软件更新研究中，Uptane 体系把安全更新拆解为角色分离、签名元数据、目标文件摘要、妥协恢复和车辆端校验等机制[4-5]。这一类研究的启示是，OTA 安全不等同于文件分发成功，而是需要将发布者身份、版本状态、摘要完整性、安装条件和回滚能力组织为连续流程。AegisDrive 在作品层面保留这一思想，将固件发布注册、车辆状态、安装前置条件和证据记录放入同一条演示链路。")
    para(doc, "V2X 与车联网信任管理研究普遍关注发送方身份、信誉、撤销状态、消息新鲜度和协同确认问题[6-8]。这类研究说明，协同消息的可信性不能只由单条消息决定，还需要结合发送主体历史、候选消息支持度和时序约束。AegisDrive 将这一思路转化为候选池和阈值确认机制，使异常注入、重复消息和未达法定人数的风险能够在控制台中被观察。")
    para(doc, "数字钥匙研究和产业规范集中讨论移动终端、车辆和授权主体之间的绑定关系，以及近场交互、撤销、范围控制和中继攻击风险[9-11]。这对作品的启示是，数字钥匙不能被写成单一开锁接口，而应被描述为一组身份、授权、时间、范围和车辆状态共同约束的访问判定。AegisDrive 因此把数字钥匙纳入网关统一策略框架，而不是单独作为移动端功能展示。")
    para(doc, "区块链在车联网中的应用研究通常强调不可篡改记录、分布式信任、身份或证据注册，但也指出链上吞吐、隐私暴露和实时控制之间存在张力[12-13]。AegisDrive 采用链下事件、链下策略和链上摘要的分层方式：车辆运行事件首先形成可重算的哈希链，批次摘要再锚定到链上。这样既保留审计所需的不可抵赖线索，又避免把高频车辆原始数据全部写入链上。")
    image(doc, literature, "图 1-1  相关研究到系统设计的逻辑映射", width=6.25)
    para(doc, "1.5 相关方案对比", style="Heading 2")
    para(doc, "与传统云控平台相比，AegisDrive 更强调车端最终判定；与普通上链存证相比，它更强调链下实时策略与链上摘要注册的分工；与单点安全演示相比，它更强调多域事件共享同一套证据和审计路径。该作品并不声称替代法规、标准或成熟产业方案，而是在竞赛原型中将已有研究关注的安全约束组织为可运行、可观察、可复核的实验系统。")
    para(doc, "1.6 应用价值", style="Heading 2")
    para(doc, "该作品可用于智能网联汽车安全课程、攻防实验、竞赛答辩和网关策略验证。它能够帮助评审或学习者观察一次安全动作如何从请求进入、策略判定、事件生成、证据聚合到链上锚定逐步完成。后续若接入真实硬件和生产级治理组件，平台也可作为车队安全策略测试床。")

    para(doc, "第二章 作品设计与实现", style="Heading 1")
    para(doc, "2.1 系统总体框架", style="Heading 2")
    para(doc, "AegisDrive 的总体框架如图 2-1 所示。平台以可信接入层为入口，要求车端消息先通过结构化封装、摘要校验、消息认证和时序检查，再进入后续消息流。车端安全网关处于执行路径中心，负责将授权状态、车辆状态、风险信号和链上注册信息转化为安全判定。联盟链治理层不承担高频控制，而是保存身份、授权、固件、数字钥匙、V2X 信任和证据摘要等低频可信对象。车辆仿真层提供可重复实验场景，控制台展示聚合状态和审计结果。")
    image(doc, framework, "图 2-1  AegisDrive 车云链协同安全框架", width=6.25)
    para(doc, "2.2 可信接入机制", style="Heading 2")
    para(doc, "可信接入机制的目标不是替代业务策略，而是在业务逻辑之前建立统一入口约束。进入系统的消息首先被封装为具有版本、主体、序号、时间和负载摘要的结构化信封。系统随后验证消息摘要与负载是否一致，验证消息认证值是否与登记密钥匹配，检查时间偏移、随机数和序号是否符合防重放要求，并结合网关绑定、授权范围和速率限制决定是否投递。")
    para(doc, "该机制的价值在于降低下游业务模块的输入不确定性。被投递的消息并不意味着业务动作必然允许，而是表示该消息已经通过入口层的基本可信性筛选。最终是否安装固件、执行数字钥匙动作或确认 V2X 风险，仍需要由网关策略层结合业务上下文判定。")
    image(doc, ingress, "图 2-2  可信接入与报文约束机制", width=6.25)
    para(doc, "2.3 网关多域策略判定机制", style="Heading 2")
    para(doc, "网关策略层承担车辆侧最终安全判定。数字钥匙策略关注授权是否存在、绑定是否有效、授权是否处于有效期、主体与车辆是否匹配、网关是否匹配以及操作范围是否被授权。V2X 策略关注消息是否新鲜、是否重放、发送方是否可信、发送方是否被撤销、候选池是否达到确认阈值。证据策略关注事件摘要是否可重算、前序摘要是否连续、序号是否单调、序号间隔是否异常以及事件是否来自一致的网关。")
    para(doc, "这些策略共同形成“多域输入，一处判定”的机制。云端和链上可以提供注册状态或编排信息，但车辆动作的安全输出必须经过网关的统一策略转换。这种设计使系统能够把不同业务域的安全要求放入同一套决策框架中。")
    image(doc, gateway, "图 2-3  网关多域策略判定与安全控制覆盖", width=6.25)
    para(doc, "2.4 证据锚定机制", style="Heading 2")
    para(doc, "证据锚定机制把运行事件转化为可验证对象。每个事件包含事件类型、负载摘要、顺序号和前序摘要。系统根据这些字段计算事件摘要，并通过前序摘要把连续事件连接成哈希链。当一批事件被聚合时，系统计算批次摘要或 Merkle 根，再将该摘要与批次标识、交易哈希和区块高度关联。后续审计时，观察者可以从控制台查询事件、批次和链上记录，并通过摘要重算验证事件是否被篡改。")
    para(doc, "这种设计避免把高频车辆原始数据直接写入链上。链上只保存审计所需的低频摘要对象，链下保留完整事件上下文和实时策略结果，从而在可追溯性、实时性和工程成本之间取得平衡。")
    image(doc, evidence, "图 2-4  事件证据到链上锚定的可验证路径", width=6.25)
    para(doc, "2.5 控制台与实验展示", style="Heading 2")
    para(doc, "控制台将车辆、网关、可信业务、链上证据和测试报告组织为统一界面。它的作用是观察和解释，而不是替代网关决策。总览页展示系统状态、链路告警和数字孪生场景；业务页面展示数字钥匙、V2X 和证据链的运行状态；测试报告页面用于归纳开发验证结果。")
    image(doc, SCREENSHOTS / "fig-2-dashboard.png", "图 2-5  AegisDrive 数字孪生控制台总览界面", width=5.9)

    para(doc, "第三章 作品测试与分析", style="Heading 1")
    para(doc, "3.1 测试目标与环境", style="Heading 2")
    para(doc, "测试目标包括五个方面。第一，验证可信接入机制能否拒绝结构错误、摘要不一致、认证失败、重放和越权消息。第二，验证网关策略能否在 OTA、数字钥匙、V2X 和证据链场景中给出可解释判定。第三，验证证据链能否发现摘要不一致、前序断裂、序号异常和网关不一致。第四，验证控制台能否呈现底层状态与审计结果。第五，明确当前仿真环境与生产环境之间的差距。")
    para(doc, "当前测试环境为仿真与演示环境，由前端控制台、云端接入服务、车辆仿真器、网关策略模块和联盟链节点共同组成。该环境足以验证机制闭环和展示流程，但不能替代真实车辆硬件、真实总线协议、生产密钥体系和生产联盟链网络。")
    para(doc, "3.2 可信接入测试", style="Heading 2")
    para(doc, "可信接入测试围绕消息进入系统之前的安全约束展开。合法消息应被标准化投递到对应消息流；摘要不一致的消息应被拒绝；认证值错误的消息不应进入业务处理；重复随机数和回退序号应触发重放或顺序异常；授权范围不匹配的消息应被阻断。该组测试验证了入口层的职责边界：它提供可信输入，而不直接给出车辆动作结论。")
    para(doc, "3.3 网关策略测试", style="Heading 2")
    para(doc, "数字钥匙测试覆盖授权有效、授权过期、主体不匹配、车辆不匹配、网关不匹配、操作范围不匹配和撤销后访问。V2X 测试覆盖消息过期、重复消息、发送方不可信、发送方撤销、候选池未达阈值和候选池确认。OTA 测试覆盖静止可安装、行驶中阻断、低电量阻断、摘要不一致和回滚支撑。测试结果表明，网关能够把身份、授权、状态和风险转换为可解释的允许或拒绝结果。")
    image(doc, SCREENSHOTS / "fig-5-digital-key.png", "图 3-1  数字钥匙授权状态与访问判定界面", width=5.9)
    image(doc, SCREENSHOTS / "fig-4-v2x.png", "图 3-2  V2X 多源候选确认与异常清理界面", width=5.9)
    para(doc, "3.4 证据链测试", style="Heading 2")
    para(doc, "证据链测试验证事件摘要、前序摘要、顺序号、网关一致性和批次锚定之间的关系。若事件负载发生改变，重算摘要会与记录摘要不一致；若中间事件缺失，后续事件的前序摘要会断裂；若序号异常增长，系统能够识别潜在缺失；若不同网关事件被错误拼接，网关一致性检查会失败。该组测试证明证据链不仅是日志集合，而是可验证的事件序列。")
    image(doc, SCREENSHOTS / "fig-3-evidence.png", "图 3-3  证据链运行与批次锚定界面", width=5.9)
    para(doc, "3.5 稳定性与成熟度分析", style="Heading 2")
    para(doc, "从工程实现看，系统已经具备竞赛展示所需的主要闭环。可信接入、网关策略、仿真场景、链上注册和控制台展示均有明确分工。与此同时，当前证据仍以结构验证、仿真流程和界面复现为主。真实数据库并发、多实例重投递、生产级节点故障恢复、硬件网关解密路径和真实车辆状态采集仍需进一步测试。")
    para(doc, "3.6 测试结论", style="Heading 2")
    para(doc, "综合测试结果表明，AegisDrive 能够支撑作品赛所需的安全机制展示。系统可以说明一条消息如何进入平台，一个车辆动作如何被网关判定，一个安全事件如何被写入证据链，以及一个批次如何被链上锚定。报告同时将尚未形成生产闭环的能力列入后续工作，不把存在接口或页面的模块直接表述为已完成能力。")
    image(doc, SCREENSHOTS / "fig-7-reports.png", "图 3-4  开发测试报告与验收结果界面", width=5.9)

    para(doc, "第四章 创新性说明", style="Heading 1")
    para(doc, "4.1 车端最终判定机制", style="Heading 2")
    para(doc, "作品的第一项创新是把安全判定重心放回车端网关。云端负责发起和协调，链上负责注册和审计，控制台负责展示和回放，但 OTA、数字钥匙和 V2X 等关键动作的结果必须由网关结合车辆状态和策略规则给出。这一边界符合车联网安全系统对本地状态和实时风险的依赖。")
    para(doc, "4.2 多域统一安全框架", style="Heading 2")
    para(doc, "作品的第二项创新是把不同业务域放入同一套可信入口、策略判定和证据审计框架中。OTA、数字钥匙和 V2X 的业务语义不同，但它们都需要身份、授权、防重放、状态约束和证据追溯。统一框架有助于减少重复设计，也便于在控制台中形成一致的演示逻辑。")
    para(doc, "4.3 证据链与链上注册的协同", style="Heading 2")
    para(doc, "作品的第三项创新是把事件证据链和链上注册分层处理。链下事件保留完整上下文并服务实时判定，链上只保存审计所需摘要。这样既保留了区块链的可追溯能力，又避免高频车辆数据直接上链带来的性能和隐私问题。")
    para(doc, "4.4 场景驱动的可重复实验", style="Heading 2")
    para(doc, "作品的第四项创新是通过车辆仿真场景将复杂状态压缩为可重复实验单元。评审可以在同一平台观察正常流程、异常阻断、候选确认、证据锚定和审计回放，理解安全机制如何在不同状态下改变系统输出。")
    para(doc, "4.5 诚实边界与可扩展性", style="Heading 2")
    para(doc, "作品明确区分竞赛原型和生产系统。当前平台重点证明机制闭环和工程可行性，后续可沿着真实硬件接入、生产密钥治理、多节点联盟链、高并发车队和故障恢复测试继续扩展。这种边界表达使作品更可信，也为后续迭代提供了清晰路线。")

    para(doc, "第五章 总结", style="Heading 1")
    para(doc, "AegisDrive 围绕车联网安全中的可信接入、车辆侧策略判定、证据链审计和链上可信注册问题，构建了一套车云协同安全可信平台。系统以网关作为最终安全判定点，以云端接入层作为可信入口，以联盟链作为可信对象注册层，以控制台作为审计展示层，在仿真环境中实现了 OTA、数字钥匙、V2X 和证据链的协同验证。")
    para(doc, "报告通过多面板科研图、机制图和实验截图说明了系统的关键设计。可信接入机制保证消息在进入系统前完成身份、完整性、时序和权限边界检查；网关策略机制保证关键车辆动作受到本地状态和业务规则约束；证据锚定机制保证运行事件可以被重算、追溯和链上定位；控制台机制保证测试过程可以被观察和复现。")
    para(doc, "从应用价值看，AegisDrive 可用于信息安全竞赛、车联网安全教学、网关策略验证和攻防演示。后续工作应重点补充真实车载接口、生产级 PKI、真实 SOME/IP、CAN 或 KUKSA 数据源、多节点 QBFT 部署、高并发车辆接入、统一可观测性和故障恢复实验，使作品从竞赛级原型进一步走向工程级验证平台。")

    page_break(doc)
    para(doc, "参考文献", style="Heading 1")
    refs = [
        "[1] ISO. ISO/SAE 21434:2021 Road vehicles, Cybersecurity engineering[S]. 2021.",
        "[2] UNECE. UN Regulation No. 155: Cyber security and cyber security management system[S]. 2021.",
        "[3] UNECE. UN Regulation No. 156: Software update and software updates management system[S]. 2021.",
        "[4] Kuppusamy T, Cappos J, et al. Uptane: Security and customizability of software updates for vehicles[J]. IEEE Vehicular Technology Magazine, 2018, 13(1): 66-73.",
        "[5] Uptane Project. Uptane Standard for Design and Implementation 2.1.0[EB/OL]. https://uptane.org/docs/2.1.0/standard/uptane-standard.",
        "[6] Raya M, Hubaux J P. Securing vehicular ad hoc networks[J]. Journal of Computer Security, 2007, 15(1): 39-68.",
        "[7] Yang Z, Yang K, Lei L, et al. Blockchain-based decentralized trust management in vehicular networks[J]. IEEE Internet of Things Journal, 2019, 6(2): 1495-1505.",
        "[8] Kerrache C A, Calafate C T, Cano J C, et al. Trust management for vehicular networks: An adversary-oriented overview[J]. IEEE Access, 2016, 4: 9293-9307.",
        "[9] Car Connectivity Consortium. Digital Key Release 3.0 Specification[EB/OL]. https://carconnectivity.org/digital-key/.",
        "[10] Francillon A, Danev B, Capkun S. Relay attacks on passive keyless entry and start systems in modern cars[C]//Network and Distributed System Security Symposium. 2011.",
        "[11] Chothia T, Garcia F D, de Ruiter J, et al. Relay cost bounding for contactless EMV payments[C]//Financial Cryptography and Data Security. 2015.",
        "[12] Sharma P K, Moon S Y, Park J H. Block-VN: A distributed blockchain based vehicular network architecture in smart city[J]. Journal of Information Processing Systems, 2017, 13(1): 184-195.",
        "[13] Dibaei M, Zheng X, Xia Y, et al. Investigating the prospect of leveraging blockchain and machine learning to secure vehicular networks: A survey[J]. IEEE Transactions on Intelligent Transportation Systems, 2022, 23(2): 683-700.",
        "[14] Hyperledger Besu Documentation. Private networks and QBFT consensus configuration[EB/OL]. https://besu.hyperledger.org/private-networks.",
        "[15] Dworkin M. Recommendation for Block Cipher Modes of Operation: GCM and GMAC[S]. NIST SP 800-38D, 2007.",
        "[16] Master-cai. Research-Paper-Writing-Skills[EB/OL]. https://github.com/Master-cai/Research-Paper-Writing-Skills.",
    ]
    for ref in refs:
        para(doc, ref, first_indent=False)

    for section in doc.sections:
        add_page_number(section.footer.paragraphs[0])
    doc.save(TARGET)


if __name__ == "__main__":
    build_doc()
