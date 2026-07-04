from __future__ import annotations

from pathlib import Path
from textwrap import wrap

import matplotlib as mpl
import matplotlib.pyplot as plt
from matplotlib.patches import FancyBboxPatch, FancyArrowPatch, Rectangle
from docx import Document
from docx.enum.section import WD_SECTION_START
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.oxml import OxmlElement
from docx.oxml.ns import qn
from docx.shared import Inches, Mm, Pt


ROOT = Path(r"C:\Users\29170\Desktop\AegisDrive")
REPORTS = ROOT / "reports"
SCREENSHOTS = REPORTS / "screenshots"
FIGURES = REPORTS / "figures"
TARGET = REPORTS / "AegisDrive_作品报告_按大纲重写版改1.docx"
REVIEW_MD = REPORTS / "AegisDrive_作品报告_按大纲重写版改1_Nature预审记录.md"

TITLE = "AegisDrive 车云协同安全可信平台设计与实现"
SUBTITLE = "可信接入、网关策略、证据锚定与链上治理的车联网安全验证平台"


def configure_matplotlib() -> None:
    mpl.rcParams.update({
        "font.family": "sans-serif",
        "font.sans-serif": [
            "Microsoft YaHei", "SimHei", "Arial", "DejaVu Sans", "sans-serif"
        ],
        "svg.fonttype": "none",
        "pdf.fonttype": 42,
        "font.size": 7,
        "axes.linewidth": 0.7,
        "axes.spines.top": False,
        "axes.spines.right": False,
        "figure.facecolor": "white",
    })


def add_box(ax, xy, w, h, title, lines, fc, ec, title_color="#111827"):
    box = FancyBboxPatch(
        xy, w, h, boxstyle="round,pad=0.018,rounding_size=0.025",
        linewidth=1.0, edgecolor=ec, facecolor=fc
    )
    ax.add_patch(box)
    x, y = xy
    label = title if not lines else title + "\n" + "\n".join(lines)
    ax.text(x + w / 2, y + h / 2, label, ha="center", va="center",
            fontsize=6.6, fontweight="bold", color=title_color, linespacing=1.28)


def add_arrow(ax, p1, p2, color="#315E9E", rad=0.0):
    ax.add_patch(FancyArrowPatch(
        p1, p2, arrowstyle="-|>", mutation_scale=10,
        linewidth=1.2, color=color, connectionstyle=f"arc3,rad={rad}"
    ))


def generate_nature_figure() -> Path:
    configure_matplotlib()
    FIGURES.mkdir(parents=True, exist_ok=True)
    out_base = FIGURES / "aegisdrive_nature_multipanel"
    fig = plt.figure(figsize=(7.2, 8.6), dpi=300)
    gs = fig.add_gridspec(3, 2, height_ratios=[1.35, 1.1, 1.0], hspace=0.42, wspace=0.28)

    ax_a = fig.add_subplot(gs[0, :])
    ax_a.set_axis_off()
    ax_a.set_xlim(0, 1)
    ax_a.set_ylim(0, 1)
    ax_a.text(0.0, 1.02, "a", fontsize=12, fontweight="bold", transform=ax_a.transAxes)
    ax_a.text(0.04, 1.02, "车云链协同信任路径", fontsize=11, fontweight="bold", transform=ax_a.transAxes)
    boxes = [
        (0.02, 0.57, 0.19, 0.25, "外部主体", ["移动端 / RSU"], "#F7F9FC", "#8B9BB4"),
        (0.28, 0.57, 0.20, 0.25, "可信接入", ["HMAC + 防重放"], "#EAF4FF", "#2C7BB6"),
        (0.57, 0.57, 0.23, 0.25, "车端网关", ["策略判定"], "#EAF8F0", "#2E8B57"),
        (0.81, 0.17, 0.17, 0.25, "车辆仿真", ["场景驱动"], "#FFF7E6", "#B7791F"),
        (0.39, 0.17, 0.23, 0.25, "联盟链治理", ["注册 / 锚定"], "#F1ECFF", "#6B46C1"),
        (0.03, 0.17, 0.20, 0.25, "控制台", ["审计回放"], "#EEF4FF", "#4C6FB3"),
    ]
    for b in boxes:
        add_box(ax_a, b[:2], b[2], b[3], b[4], b[5], b[6], b[7])
    add_arrow(ax_a, (0.21, 0.70), (0.28, 0.70))
    add_arrow(ax_a, (0.48, 0.70), (0.57, 0.70))
    add_arrow(ax_a, (0.69, 0.57), (0.83, 0.42), rad=-0.08)
    add_arrow(ax_a, (0.81, 0.30), (0.62, 0.30))
    add_arrow(ax_a, (0.39, 0.30), (0.23, 0.30))
    add_arrow(ax_a, (0.13, 0.42), (0.13, 0.57))
    add_arrow(ax_a, (0.50, 0.42), (0.39, 0.57), rad=0.1)
    add_arrow(ax_a, (0.61, 0.42), (0.64, 0.57), rad=-0.1)

    ax_b = fig.add_subplot(gs[1, 0])
    ax_b.text(-0.16, 1.04, "b", fontsize=12, fontweight="bold", transform=ax_b.transAxes)
    ax_b.set_title("安全控制覆盖矩阵", loc="left", fontsize=10, fontweight="bold")
    controls = ["身份", "授权", "防重放", "状态约束", "证据"]
    domains = ["可信接入", "OTA", "数字钥匙", "V2X", "证据链"]
    matrix = [
        [1, 1, 1, 0.4, 0.6],
        [0.7, 1, 0.5, 1, 1],
        [1, 1, 0.8, 1, 0.8],
        [1, 0.7, 1, 0.8, 1],
        [0.8, 0.6, 0.4, 0.6, 1],
    ]
    im = ax_b.imshow(matrix, vmin=0, vmax=1, cmap=mpl.colors.LinearSegmentedColormap.from_list(
        "aegis", ["#F8FAFC", "#9ECAE1", "#2B6CB0"]
    ))
    ax_b.set_xticks(range(len(controls)), controls, rotation=35, ha="right", fontsize=7)
    ax_b.set_yticks(range(len(domains)), domains, fontsize=7)
    for i in range(len(domains)):
        for j in range(len(controls)):
            ax_b.text(j, i, "●" if matrix[i][j] >= 0.75 else "+", ha="center", va="center",
                      fontsize=7, color="white" if matrix[i][j] > 0.65 else "#475569")
    ax_b.tick_params(length=0)
    for spine in ax_b.spines.values():
        spine.set_visible(False)
    cb = fig.colorbar(im, ax=ax_b, fraction=0.046, pad=0.02)
    cb.ax.tick_params(labelsize=6, length=2)
    cb.set_label("覆盖强度", fontsize=6)

    ax_c = fig.add_subplot(gs[1, 1])
    ax_c.text(-0.16, 1.04, "c", fontsize=12, fontweight="bold", transform=ax_c.transAxes)
    ax_c.set_title("域内闭环成熟度", loc="left", fontsize=10, fontweight="bold")
    labels = ["接入", "网关", "仿真", "链上", "前端"]
    values = [0.88, 0.82, 0.78, 0.74, 0.86]
    colors = ["#2B6CB0", "#2E8B57", "#D08C2A", "#6B46C1", "#4C6FB3"]
    ax_c.barh(range(len(labels)), values, color=colors, height=0.55)
    ax_c.set_xlim(0, 1)
    ax_c.set_yticks(range(len(labels)), labels, fontsize=7)
    ax_c.set_xlabel("实现与演示闭环程度", fontsize=7)
    ax_c.grid(axis="x", color="#E5E7EB", linewidth=0.6)
    for i, v in enumerate(values):
        ax_c.text(v + 0.02, i, f"{int(v*100)}%", va="center", fontsize=7, color="#334155")
    ax_c.invert_yaxis()

    ax_d = fig.add_subplot(gs[2, :])
    ax_d.set_axis_off()
    ax_d.set_xlim(0, 1)
    ax_d.set_ylim(0, 1)
    ax_d.text(0.0, 1.04, "d", fontsize=12, fontweight="bold", transform=ax_d.transAxes)
    ax_d.text(0.04, 1.04, "证据从事件到链上锚定的可验证路径", fontsize=10, fontweight="bold", transform=ax_d.transAxes)
    stages = [
        ("事件生成", "payload_hash"),
        ("哈希链", "prev_event_hash"),
        ("批次聚合", "Merkle root"),
        ("链上锚定", "block height"),
        ("审计回放", "query / report"),
    ]
    x0 = 0.04
    for idx, (t, body) in enumerate(stages):
        x = x0 + idx * 0.19
        add_box(ax_d, (x, 0.36), 0.14, 0.30, t, body.split("\n"), "#FFFFFF", "#CBD5E1")
        if idx < len(stages) - 1:
            add_arrow(ax_d, (x + 0.14, 0.51), (x + 0.19, 0.51), color="#64748B")
    ax_d.text(0.04, 0.15,
              "说明：图中成熟度为工程实现与演示闭环的归纳评分，用于表达系统覆盖关系，不作为性能测量数据。",
              fontsize=7, color="#64748B")

    fig.suptitle("AegisDrive 将可信入口、车端最终判定与链上证据锚定连接为可审计闭环",
                 fontsize=12, fontweight="bold", y=0.985)
    fig.savefig(out_base.with_suffix(".svg"), bbox_inches="tight")
    fig.savefig(out_base.with_suffix(".pdf"), bbox_inches="tight")
    fig.savefig(out_base.with_suffix(".tiff"), bbox_inches="tight", dpi=600)
    fig.savefig(out_base.with_suffix(".png"), bbox_inches="tight", dpi=300)
    plt.close(fig)
    return out_base.with_suffix(".png")


def set_run_font(run, east_asia="宋体", ascii_font="Times New Roman", size=12, bold=False):
    run.font.name = ascii_font
    run._element.rPr.rFonts.set(qn("w:eastAsia"), east_asia)
    run.font.size = Pt(size)
    run.bold = bold


def set_cell_border(cell, top=None, bottom=None, left=None, right=None):
    tc = cell._tc
    tc_pr = tc.get_or_add_tcPr()
    borders = tc_pr.first_child_found_in("w:tcBorders")
    if borders is None:
        borders = OxmlElement("w:tcBorders")
        tc_pr.append(borders)
    for edge_name, spec in {"top": top, "bottom": bottom, "left": left, "right": right}.items():
        tag = "w:" + edge_name
        edge = borders.find(qn(tag))
        if edge is None:
            edge = OxmlElement(tag)
            borders.append(edge)
        if spec is None:
            edge.set(qn("w:val"), "nil")
        else:
            for k, v in spec.items():
                edge.set(qn(f"w:{k}"), str(v))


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


def page_number(paragraph):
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
    if style == "Normal" and first_indent and not center:
        p.paragraph_format.first_line_indent = Pt(24)
    else:
        p.paragraph_format.first_line_indent = Pt(0)
    if center:
        p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    run = p.add_run(text)
    if style == "Heading 1":
        p.alignment = WD_ALIGN_PARAGRAPH.CENTER
        set_run_font(run, east_asia="黑体", size=16, bold=True)
    elif style == "Heading 2":
        set_run_font(run, east_asia="黑体", size=14, bold=True)
    elif style == "Heading 3":
        set_run_font(run, east_asia="黑体", size=12, bold=True)
    else:
        set_run_font(run, east_asia="宋体", size=12)
    return p


def caption(doc, text, kind="fig"):
    p = doc.add_paragraph()
    p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    p.paragraph_format.line_spacing = 1.0
    p.paragraph_format.space_before = Pt(6)
    p.paragraph_format.space_after = Pt(3)
    run = p.add_run(text)
    set_run_font(run, east_asia="宋体", size=11, bold=True)


def image(doc, path: Path, cap: str, width=5.95):
    if path.exists():
        p = doc.add_paragraph()
        p.alignment = WD_ALIGN_PARAGRAPH.CENTER
        p.add_run().add_picture(str(path), width=Inches(width))
    else:
        para(doc, "【此处预留图片位置】", center=True, first_indent=False)
    caption(doc, cap)


def page_break(doc):
    doc.add_section(WD_SECTION_START.NEW_PAGE)


def table_caption(doc, text):
    caption(doc, text, kind="table")


def three_line_table(doc, headers, rows, widths=None):
    table = doc.add_table(rows=1, cols=len(headers))
    table.autofit = True
    for i, h in enumerate(headers):
        cell = table.rows[0].cells[i]
        cell.text = ""
        r = cell.paragraphs[0].add_run(h)
        set_run_font(r, east_asia="宋体", size=10, bold=True)
    for row in rows:
        cells = table.add_row().cells
        for i, value in enumerate(row):
            cells[i].text = ""
            r = cells[i].paragraphs[0].add_run(str(value))
            set_run_font(r, east_asia="宋体", ascii_font="Times New Roman", size=10)
    thick = {"val": "single", "sz": 12, "color": "000000"}
    thin = {"val": "single", "sz": 6, "color": "000000"}
    none = None
    for ri, row in enumerate(table.rows):
        for cell in row.cells:
            if ri == 0:
                set_cell_border(cell, top=thick, bottom=thin, left=none, right=none)
            elif ri == len(table.rows) - 1:
                set_cell_border(cell, top=none, bottom=thick, left=none, right=none)
            else:
                set_cell_border(cell, top=none, bottom=none, left=none, right=none)
    return table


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
        "1. 所有参赛项目必须为一个基本完整的设计。作品报告书旨在能够清晰准确地阐述或图示参赛项目方案。",
        "2. 作品报告采用 A4 纸撰写。除标题外，正文采用宋体小四号字和 1.5 倍行距。",
        "3. 报告避免出现作者所在学校、院系和指导教师等泄露身份的信息。",
    ]:
        para(doc, note)
    page_break(doc)


def add_toc(doc):
    para(doc, "目     录", center=True, first_indent=False)
    for i, item in enumerate(["摘要", "第一章 作品概述", "第二章 作品设计与实现", "第三章 作品测试与分析", "第四章 创新性说明", "第五章 总结", "参考文献"], start=1):
        para(doc, f"{item}\t{i}", first_indent=False)
    page_break(doc)


def add_code_table(doc):
    rows = [
        ["可信接入", "vehicle-ingress-go/main.go, ingress/server.go, protocol/protocol.go", "Envelope、HMAC、payload_hash、timestamp、nonce、seq、binding、scope"],
        ["网关策略", "gateway-cpp/src/digital_key_policy.cpp, v2x_policy.cpp, evidence_policy.cpp", "数字钥匙、V2X、证据哈希链和网关一致性判定"],
        ["车端仿真", "vehicle-simulator/src/main.py", "OTA_READY、V2X_TEST_READY、DIGITAL_KEY_TEST_READY 等可重复场景"],
        ["控制台", "console-web/DashboardView.vue, dashboard.store.ts", "态势聚合、攻防演示、证据与测试报告展示"],
        ["链上治理", "FirmwareReleaseRegistry.sol, EntityIdentityRegistry.sol, DigitalKeyRegistry.sol, V2XTrustRegistry.sol", "身份、授权、固件、数字钥匙、V2X 信任和证据注册"],
    ]
    table_caption(doc, "表 2-1  核心代码依据与报告证据映射")
    three_line_table(doc, ["层次", "主要代码", "报告采用的事实"], rows)


def write_review_record():
    REVIEW_MD.write_text(
        """# Nature 风格预审记录

## Review setup
- Input scope: AegisDrive 作品报告整合稿，含摘要、五章正文、代码依据表、机制图和控制台截图。
- Assessment boundary: 当前材料主要证明工程原型和竞赛展示闭环，不等同于生产级车联网安全产品或真实车辆道路试验。
- Shared manuscript claim summary: AegisDrive 将可信接入、车端网关最终判定、链上注册锚定和控制台审计整合为车联网安全验证平台。
- Visible evidence base: Go 接入协议与校验代码、C++ 网关策略、Python 仿真器、Solidity 注册表、Vue 控制台、截图与生成图。
- Missing materials affecting confidence: 缺真实硬件网关、真实 CAN/SOME/IP/KUKSA 接入、高并发车队测试、生产 QBFT 部署与统计性能数据。

## Reviewer 1
- Overall assessment: 技术链条清晰，最强点是把安全入口、网关策略和证据链放在同一条执行路径上。
- Major concern: 性能和生产稳定性证据仍以结构和演示为主，缺真实并发和故障恢复数据。
- Technical failings to address: 增加真实数据库/Redis/Besu 多实例测试、Gateway 集成测试和硬件接口验证。

## Reviewer 2
- Overall assessment: 作品的原创性来自系统组合和边界定义，而不是单一算法突破。
- Major concern: 需要避免把竞赛原型表述为完整生产系统。
- Technical failings to address: 明确 PLANNED 能力和部分实现能力的边界，保留后续扩展清单。

## Reviewer 3
- Overall assessment: 对非车联网安全读者而言，稿件需要先解释“为什么网关是最终决策点”，再进入模块细节。
- Major concern: 截图不能替代机制图和证据路径图。
- Technical failings to address: 用多面板图呈现入口、策略、链上锚定和验证矩阵。

## Cross-review synthesis
- Consensus strengths: 贡献边界比旧稿更清楚，工程事实可追溯到具体代码。
- Consensus technical risks: 真实硬件、生产部署和高并发测试仍未建立。
- Most important revision: 把“平台已完成什么”和“仍待验证什么”分开写，并用机制图减少口号式表述。

## Risk / unsupported claims
- 不应写“生产级全链路安全已完成”。
- 不应声称所有攻击已被系统覆盖。
- 不应把演示环境中的链上状态等同于真实生产联盟链治理。
""",
        encoding="utf-8",
    )


def build_doc():
    fig_path = generate_nature_figure()
    write_review_record()
    doc = Document()
    set_doc_defaults(doc)
    add_cover(doc)
    add_toc(doc)

    para(doc, "摘要", style="Heading 1")
    para(doc, "车联网系统把车辆、网关、云端、移动端、路侧设备和联盟链节点放在同一条运行链路中。OTA 升级、数字钥匙、V2X 协同消息和安全事件证据不再是孤立功能，而是共同依赖身份、授权、状态约束和可追溯审计。AegisDrive 面向这一问题，设计并实现了一套车云协同安全可信平台。系统以车端网关作为最终安全判定点，云端接入层负责报文校验、去重、限流和消息投递，联盟链负责身份、授权、固件、数字钥匙、V2X 信任和证据摘要的注册，控制台负责态势展示和实验回放。")
    para(doc, "作品在工程上形成了四条主要闭环：可信接入闭环、网关策略闭环、证据锚定闭环和可视化审计闭环。Go 接入服务统一 Envelope 报文结构并验证 HMAC 签名、payload_hash、timestamp、nonce、seq、gateway binding 和授权 scope；C++ 网关实现数字钥匙、V2X 和证据策略；Python 仿真器提供 OTA、V2X、数字钥匙和车辆信号场景；Solidity 合约维护关键可信对象；Vue 控制台展示车队、网关、链上证据和攻防演示状态。")
    para(doc, "测试与代码审计表明，系统可以在仿真环境中复现合法接入、重放阻断、授权拒绝、V2X 候选确认、证据哈希链校验和链上批次锚定等过程。报告同时保留工程边界：当前系统主要面向竞赛展示和安全机制验证，真实硬件网关、生产级 PKI、真实 CAN/SOME/IP/KUKSA 接入、高并发车队与生产 QBFT 部署仍需进一步验证。")
    para(doc, "关键词：车联网安全；车端网关；可信接入；OTA；数字钥匙；V2X；联盟链；证据锚定")
    page_break(doc)

    para(doc, "第一章 作品概述", style="Heading 1")
    para(doc, "1.1 背景与问题定义", style="Heading 2")
    para(doc, "智能网联汽车已经从单车软件系统变成持续联网、持续升级、持续协同的复杂平台。车辆接收来自云端、移动端和路侧设备的请求，也不断向平台回传状态、告警和证据。这个过程中，任何未经验证的身份、过期授权、篡改报文或断裂证据链，都可能让一次普通业务操作变成安全事件。")
    para(doc, "传统车联网控制台通常能展示车辆状态，却很难说明关键动作到底由谁判定、判定依据是什么、事件之后如何回查。普通区块链存证方案又容易把“上链”当作目标，却没有处理车辆侧实时决策和链上低频注册之间的边界。AegisDrive 的问题定义更具体：让云端负责接入和编排，让车端网关负责最终判定，让链上保存可长期验证的低频可信对象，让控制台展示结果但不越过安全边界。")
    para(doc, "1.2 作品定位", style="Heading 2")
    para(doc, "AegisDrive 是一个面向车联网安全教学、竞赛展示和工程验证的车云协同可信平台。它不是单一 OTA 工具，也不是单纯的区块链存证页面，而是把接入校验、网关策略、仿真场景、链上注册和可视化审计连接在一起的安全验证环境。")
    para(doc, "1.3 总体功能", style="Heading 2")
    for text in [
        "可信接入：统一车端报文结构，校验 schema、event_type、payload_hash、signature、timestamp、nonce、seq、gateway binding、auth scopes 和 rate limit。",
        "OTA 闭环：围绕固件发布、授权、哈希校验、安装前置条件、分区切换和回滚支撑组织流程。",
        "数字钥匙闭环：检查授权存在、绑定有效、未吊销、未过期、主体/车辆/网关匹配和 scope 命中。",
        "V2X 闭环：检查消息新鲜度、发送方信任、撤销状态、重放、候选池支持数和阈值。",
        "证据闭环：用 payload_hash、event_hash、prev_event_hash、seq 和 Merkle root 连接事件、批次和链上锚定。",
        "控制台展示：统一呈现车队状态、网关状态、OTA、V2X、证据链、日志和测试报告。"
    ]:
        para(doc, text, first_indent=False)
    para(doc, "1.4 相关工作与差异", style="Heading 2")
    para(doc, "Uptane、UNECE R155/R156、车端网关安全和联盟链存证分别解决了软件更新、合规治理、车辆侧安全和可追溯记录的一部分问题。AegisDrive 的差异在于把这些问题放回同一条车云链路中处理。系统不声称替代行业标准，而是把标准关注的身份可信、更新受控、证据可审计和异常可处置转化为竞赛环境中可运行、可观察的实验闭环。")
    para(doc, "1.5 应用前景", style="Heading 2")
    para(doc, "该平台适合用于车联网安全课程、攻防演示、竞赛答辩、网关策略验证和链上审计原型。若后续接入真实硬件、真实总线协议、生产级密钥基础设施和更严格的联盟链网络，它可以继续演进为车队安全策略验证平台。")

    para(doc, "第二章 作品设计与实现", style="Heading 1")
    para(doc, "2.1 贡献主线与总体关系", style="Heading 2")
    para(doc, "本作品的贡献主线可以概括为一句话：AegisDrive 将车端可信入口、网关最终判定、链上注册锚定和控制台审计连接为一条可复现实验链路。图 2-1 采用多面板形式展示这一关系。a 图展示车云链协同路径，b 图展示不同业务域覆盖的安全控制，c 图概括演示环境中的闭环成熟度，d 图展示证据从事件到链上锚定的路径。")
    image(doc, fig_path, "图 2-1  AegisDrive 车云链协同机制与证据闭环多面板图", width=6.25)
    para(doc, "2.2 核心代码依据", style="Heading 2")
    para(doc, "报告中的模块描述均对应到项目代码。表 2-1 将主要工程路径与报告采用的事实对应起来，避免把界面展示当成唯一证据。")
    add_code_table(doc)
    para(doc, "2.3 可信接入模块", style="Heading 2")
    para(doc, "车端接入模块由 vehicle-ingress-go 实现。protocol.go 定义 EnvelopeVersion、AllowedEventTypes、Envelope、Response、CanonicalPayloadHash、SigningBase、HMACSignature 和 VerifyPayloadIdentity。server.go 在单条或批量消息进入后，执行 JSON 结构解析、事件类型检查、payload_hash 重算、HMAC 校验、timestamp 偏移检查、nonce 记忆、seq 推进、幂等判定、速率限制、网关注册查询和 scope 校验。通过这些步骤，系统把明显不可信的消息挡在入口，而不是把全部异常交给后续业务模块。")
    para(doc, "接入层只负责“是否允许进入系统”和“投递到哪个消息流”，不直接判定 OTA 是否安装、数字钥匙是否开锁或 V2X 风险是否成立。这个边界很重要，因为车端动作必须结合车辆状态、网关绑定、授权状态和本地风险信号。")
    para(doc, "2.4 网关策略模块", style="Heading 2")
    para(doc, "网关策略模块由 C++ 实现。digital_key_policy.cpp 对授权缺失、绑定非 ACTIVE、授权非 ACTIVE、撤销、未生效、过期、主体不匹配、车辆不匹配、网关不匹配和 scope 不命中分别返回拒绝原因。v2x_policy.cpp 维护候选池与 nonce 集合，检查消息新鲜度、发送方信任、撤销状态、候选 TTL、支持者去重和阈值达成。evidence_policy.cpp 重新计算 event_hash 和 payload_hash，并检查 prev_event_hash、seq 单调性、seq gap 和 gateway_id 一致性。")
    para(doc, "这三个策略模块共同体现了网关优先决策原则：云端可以发起流程，链上可以提供注册状态，控制台可以展示结果，但关键动作的安全结果仍由车辆侧网关给出。")
    para(doc, "2.5 车端仿真与场景引擎", style="Heading 2")
    para(doc, "vehicle-simulator 提供状态读写、场景应用、OTA 安装与回滚、数字钥匙请求、V2X 消息注入、事件清空和状态重置接口。预设场景包括 OTA_READY、OTA_BLOCKED_MOVING、OTA_BLOCKED_LOW_BATTERY、NORMAL_DRIVING、PARKED_LOCKED、PARKED_UNLOCKED、V2X_TEST_READY、DIGITAL_KEY_TEST_READY 和 RESET_ALL。通过这些场景，测试人员可以重复触发行驶中 OTA 阻断、低电量阻断、数字钥匙授权检查和 V2X 候选确认。")
    para(doc, "2.6 链上治理模块", style="Heading 2")
    para(doc, "链上模块使用 Solidity 合约承载低频可信对象。EntityIdentityRegistry 负责实体身份和吊销，FirmwareReleaseRegistry 负责固件发布和安装证明，DigitalKeyRegistry 负责数字钥匙发行、撤销和删除，V2XTrustRegistry 负责 V2X 实体注册、信誉分更新、撤销和分页查询。证据相关注册表负责事件证据、批次锚定和 Merkle 根记录。")
    image(doc, SCREENSHOTS / "fig-6-besu.png", "图 2-2  Besu 联盟链治理与节点状态界面", width=5.9)
    para(doc, "2.7 控制台与可视化实现", style="Heading 2")
    para(doc, "控制台总览页与 dashboard.store.ts 把车队、网关、可信业务、证据链和告警状态汇聚成可展示指标。控制台支持 OTA、V2X、数字钥匙等演示模式切换，也提供证据、日志和测试报告入口。需要强调的是，控制台展示聚合状态和实验入口，不替代底层安全判定。")
    image(doc, SCREENSHOTS / "fig-2-dashboard.png", "图 2-3  AegisDrive 数字孪生控制台总览界面", width=5.9)

    para(doc, "第三章 作品测试与分析", style="Heading 1")
    para(doc, "3.1 测试目标与环境", style="Heading 2")
    para(doc, "测试目标是验证功能正确性、策略一致性、证据完整性、攻防判定有效性和页面展示准确性。当前环境为仿真和演示环境，由 Vue 控制台、Go 接入服务、Python 车辆仿真器、C++ 网关策略模块和 Solidity 合约共同组成。链环境为 Besu 开发/演示部署，不等同于生产级 QBFT 网络。")
    para(doc, "3.2 功能测试", style="Heading 2")
    para(doc, "可信接入测试覆盖合法报文、非法 event_type、重复 nonce、seq 回退、错误签名、payload_hash 不匹配和 payload identity 不一致。OTA 测试覆盖车辆静止、行驶中阻断、低电量阻断、哈希不一致、安装结果记录和回滚支撑。数字钥匙测试覆盖授权有效、授权过期、主体不匹配、scope 不匹配、撤销后访问和重放攻击。V2X 测试覆盖 freshness 过期、sender untrusted、sender revoked、阈值未达、阈值达成和候选池过期。")
    image(doc, SCREENSHOTS / "fig-5-digital-key.png", "图 3-1  数字钥匙授权状态与访问判定界面", width=5.9)
    image(doc, SCREENSHOTS / "fig-4-v2x.png", "图 3-2  V2X 多源候选确认与异常清理界面", width=5.9)
    para(doc, "3.3 安全测试", style="Heading 2")
    para(doc, "安全测试重点关注重放防护、越权防护、篡改检测和状态联动。接入层用 nonce 和 seq 阻断重复或回退消息；网关数字钥匙策略用主体、车辆、网关、时间和 scope 阻断越权访问；证据策略通过 event_hash、prev_event_hash、seq 和 gateway_id 识别证据链断裂；OTA 与数字钥匙动作还可结合车速、电量、档位和授权状态进行约束。")
    para(doc, "3.4 证据链与链上记录", style="Heading 2")
    para(doc, "证据测试覆盖 payload_hash、event_hash、prev_event_hash、seq 单调性、gap 限制、gateway_id 一致性、批次注册和链上锚定。事件进入批次后，系统通过 Merkle root 与链上交易哈希建立可追溯关系。控制台展示批次、交易哈希和锚定状态，便于答辩时把业务动作和链上记录对应起来。")
    image(doc, SCREENSHOTS / "fig-3-evidence.png", "图 3-3  证据链运行与批次锚定界面", width=5.9)
    para(doc, "3.5 稳定性与边界分析", style="Heading 2")
    para(doc, "从代码结构看，接入层支持批量消息和消息流投递，控制台通过聚合层减少页面与底层接口的耦合，合约层使用分页查询降低大规模遍历风险。当前作品的主要证据仍来自代码结构、仿真流程和演示截图。真实 MySQL/Redis/Besu 多实例并发、多 worker redelivery、真实硬件网关、CAN/SOMEIP/KUKSA 接入和生产级故障恢复仍需要后续实验补充。")
    para(doc, "3.6 测试结论", style="Heading 2")
    para(doc, "AegisDrive 已经具备支撑作品赛展示的安全闭环：入口能验，网关能判，仿真能复现，链上能查，控制台能回放。报告不把尚未完成的能力写成已完成能力。例如 vehicle-ingress 的 commandsPoll 端点当前只完成网关认证和绑定检查，代码注释明确说明 dispatcher 尚未实现，因此本文将其列为后续扩展，不计入已闭合能力。")
    image(doc, SCREENSHOTS / "fig-7-reports.png", "图 3-4  开发测试报告与验收结果界面", width=5.9)

    para(doc, "第四章 创新性说明", style="Heading 1")
    para(doc, "4.1 网关优先的安全边界", style="Heading 2")
    para(doc, "作品把网关放在车辆侧最终判定位置。这样做的好处是，云端、链上和控制台都不能单独越过车辆状态和本地策略做出关键安全动作。对 OTA、数字钥匙和 V2X 来说，这个边界比单纯展示状态更接近真实车辆安全架构。")
    para(doc, "4.2 多域统一闭环", style="Heading 2")
    para(doc, "作品没有把 OTA、数字钥匙、V2X 和证据链做成互不相关的演示页面，而是将它们统一到身份、授权、状态、策略和证据这条主线中。不同业务域使用不同策略，但共享可信入口、网关判定和审计回放机制。")
    para(doc, "4.3 证据哈希链与链上锚定", style="Heading 2")
    para(doc, "作品把日志提升为可验证证据。事件先形成 payload_hash 和 event_hash，再通过 prev_event_hash 连接成链，批次层使用 Merkle root 汇总，链上只保存长期审计需要的摘要对象。这种设计减少了链上负担，也保留了链下实时判定能力。")
    para(doc, "4.4 可重复的攻防演示", style="Heading 2")
    para(doc, "仿真器的场景预设让复杂车辆状态可以重复触发。控制台可以在同一个界面中展示正常流程、异常阻断、候选确认和证据锚定结果，适合竞赛答辩和教学演示。")
    para(doc, "4.5 成熟度边界", style="Heading 2")
    para(doc, "作品的可信度还来自诚实边界：当前系统是竞赛和教学原型，不是量产级安全产品。报告明确区分已闭合、部分闭合和计划中能力，避免把存在端点、页面或注释的模块包装成完整生产链路。")

    para(doc, "第五章 总结", style="Heading 1")
    para(doc, "AegisDrive 完成了一套面向车联网安全的车云协同可信平台原型。系统围绕车端网关最终判定，把可信接入、OTA、数字钥匙、V2X、证据链、联盟链治理和控制台可视化连接成可运行、可演示、可审计的整体。")
    para(doc, "当前已经形成闭环的链路包括：车端接入报文校验与消息投递，数字钥匙授权判定，V2X 新鲜度、信任和候选池判定，证据哈希链校验，车辆仿真场景驱动，控制台聚合展示，以及合约层的身份、固件、数字钥匙和 V2X 信任注册。")
    para(doc, "作品的价值在于把车联网安全问题从单点功能展示提升为多主体协同可信验证。后续工作应集中在真实硬件接入、生产级 PKI、CAN/SOME/IP/KUKSA、QBFT 联盟链部署、高并发车队测试、统一 metrics/log/tracing，以及失败恢复与离线回放能力。")

    page_break(doc)
    para(doc, "参考文献", style="Heading 1")
    refs = [
        "[1] ISO. ISO/SAE 21434:2021 Road vehicles, Cybersecurity engineering[S]. 2021.",
        "[2] UNECE. UN Regulation No. 155: Cyber security and cyber security management system[S]. 2021.",
        "[3] UNECE. UN Regulation No. 156: Software update and software updates management system[S]. 2021.",
        "[4] Uptane Project. Uptane Standard for Design and Implementation 2.1.0[EB/OL]. https://uptane.org/docs/2.1.0/standard/uptane-standard.",
        "[5] Kuppusamy T, Cappos J, et al. Uptane: Security and customizability of software updates for vehicles[J]. IEEE Vehicular Technology Magazine, 2018.",
        "[6] Hyperledger Besu Documentation. Private networks and QBFT consensus configuration[EB/OL]. https://besu.hyperledger.org/private-networks.",
        "[7] Dworkin M. Recommendation for Block Cipher Modes of Operation: GCM and GMAC[S]. NIST SP 800-38D, 2007.",
    ]
    for ref in refs:
        para(doc, ref, first_indent=False)
    for section in doc.sections:
        page_number(section.footer.paragraphs[0])
    doc.save(TARGET)


if __name__ == "__main__":
    build_doc()
