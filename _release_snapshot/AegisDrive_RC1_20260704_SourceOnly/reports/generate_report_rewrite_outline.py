from __future__ import annotations

from pathlib import Path
from textwrap import wrap

from docx import Document
from docx.enum.section import WD_SECTION_START
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.oxml import OxmlElement
from docx.oxml.ns import qn
from docx.shared import Inches, Mm, Pt
from PIL import Image, ImageDraw, ImageFont


ROOT = Path(r"C:\Users\29170\Desktop\AegisDrive")
REPORTS = ROOT / "reports"
SCREENSHOTS = REPORTS / "screenshots"
FIGURES = REPORTS / "figures"
TARGET = REPORTS / "AegisDrive_作品报告_按大纲重写版.docx"


TITLE = "AegisDrive 车云协同安全可信平台设计与实现"


CODE_BASIS = [
    ("车端接入主入口", "apps/vehicle-ingress-go/cmd/vehicle-ingress/main.go"),
    ("车端接入校验与投递", "apps/vehicle-ingress-go/internal/ingress/server.go"),
    ("车端接入报文协议与 HMAC 校验", "apps/vehicle-ingress-go/internal/protocol/protocol.go"),
    ("网关 V2X 策略引擎", "apps/gateway-cpp/src/v2x_policy.cpp"),
    ("网关数字钥匙策略", "apps/gateway-cpp/src/digital_key_policy.cpp"),
    ("网关证据链校验", "apps/gateway-cpp/src/evidence_policy.cpp"),
    ("车端仿真与 OTA / V2X / 数钥闭环", "apps/vehicle-simulator/src/main.py"),
    ("控制台总览页", "apps/console-web/src/views/dashboard/DashboardView.vue"),
    ("控制台指标聚合层", "apps/console-web/src/stores/dashboard.store.ts"),
    ("链上固件发布注册表", "contracts/contracts/FirmwareReleaseRegistry.sol"),
    ("链上实体身份注册表", "contracts/contracts/EntityIdentityRegistry.sol"),
    ("链上数字钥匙注册表", "contracts/contracts/DigitalKeyRegistry.sol"),
    ("链上 V2X 信任与证据注册表", "contracts/contracts/V2XTrustRegistry.sol"),
]


def font(name: str = "msyh.ttc", size: int = 28, bold: bool = False) -> ImageFont.FreeTypeFont:
    candidates = [
        Path(r"C:\Windows\Fonts\msyhbd.ttc") if bold else Path(r"C:\Windows\Fonts\msyh.ttc"),
        Path(r"C:\Windows\Fonts\simhei.ttf"),
        Path(r"C:\Windows\Fonts\simsun.ttc"),
    ]
    for candidate in candidates:
        if candidate.exists():
            return ImageFont.truetype(str(candidate), size)
    return ImageFont.load_default()


def draw_round_box(draw: ImageDraw.ImageDraw, xy, text: str, fill, outline, text_fill=(20, 28, 40), width=3):
    x1, y1, x2, y2 = xy
    draw.rounded_rectangle(xy, radius=18, fill=fill, outline=outline, width=width)
    lines: list[str] = []
    for raw in text.split("\n"):
        lines.extend(wrap(raw, width=18) or [""])
    f = font(size=26, bold=True)
    line_h = 34
    total_h = line_h * len(lines)
    y = y1 + (y2 - y1 - total_h) / 2
    for line in lines:
        bbox = draw.textbbox((0, 0), line, font=f)
        draw.text((x1 + (x2 - x1 - (bbox[2] - bbox[0])) / 2, y), line, font=f, fill=text_fill)
        y += line_h


def arrow(draw: ImageDraw.ImageDraw, start, end, fill=(39, 91, 160), width=4):
    draw.line([start, end], fill=fill, width=width)
    x1, y1 = start
    x2, y2 = end
    dx = x2 - x1
    dy = y2 - y1
    if abs(dx) >= abs(dy):
        if dx >= 0:
            pts = [(x2, y2), (x2 - 16, y2 - 9), (x2 - 16, y2 + 9)]
        else:
            pts = [(x2, y2), (x2 + 16, y2 - 9), (x2 + 16, y2 + 9)]
    else:
        if dy >= 0:
            pts = [(x2, y2), (x2 - 9, y2 - 16), (x2 + 9, y2 - 16)]
        else:
            pts = [(x2, y2), (x2 - 9, y2 + 16), (x2 + 9, y2 + 16)]
    draw.polygon(pts, fill=fill)


def generate_overall_diagram() -> Path:
    FIGURES.mkdir(parents=True, exist_ok=True)
    out = FIGURES / "aegisdrive_overall_relationship.png"
    img = Image.new("RGB", (1800, 1080), "white")
    d = ImageDraw.Draw(img)
    title_f = font(size=42, bold=True)
    sub_f = font(size=24)
    d.text((560, 40), "AegisDrive 总体关系与信任闭环", font=title_f, fill=(17, 24, 39))
    d.text((485, 95), "车端最终决策 / 云端可信接入 / 联盟链注册锚定 / 控制台可视化审计", font=sub_f, fill=(78, 92, 116))

    boxes = {
        "user": (80, 210, 360, 360, "外部主体\n运维人员 / 移动端\n固件发布者 / RSU"),
        "ingress": (520, 190, 850, 380, "云端接入层\nEnvelope / HMAC\nnonce / seq / scope\n消息投递"),
        "gateway": (1040, 175, 1400, 395, "车端安全网关\nDigital Key Policy\nV2X Policy\nEvidence Policy\n最终安全判定"),
        "sim": (1040, 515, 1400, 710, "车端仿真层\nOTA / V2X / 数字钥匙\n车辆信号 / 场景预设\n事件回放"),
        "chain": (520, 560, 850, 770, "联盟链治理层\n身份注册 / 授权审计\n固件发布 / 数钥注册\nV2X 信任 / 证据锚定"),
        "console": (80, 590, 360, 760, "控制台展示层\nDashboard / 车队\nOTA / V2X / 证据\n日志与测试报告"),
    }
    colors = {
        "user": ((246, 248, 252), (122, 139, 166)),
        "ingress": ((236, 247, 255), (38, 120, 190)),
        "gateway": ((240, 252, 246), (43, 143, 92)),
        "sim": ((255, 249, 235), (201, 143, 39)),
        "chain": ((245, 240, 255), (118, 83, 190)),
        "console": ((241, 246, 255), (70, 112, 190)),
    }
    for key, (x1, y1, x2, y2, text) in boxes.items():
        fill, outline = colors[key]
        draw_round_box(d, (x1, y1, x2, y2), text, fill, outline)

    arrow(d, (360, 285), (520, 285))
    arrow(d, (850, 285), (1040, 285))
    arrow(d, (1220, 395), (1220, 515))
    arrow(d, (1040, 625), (850, 665))
    arrow(d, (520, 665), (360, 675))
    arrow(d, (220, 590), (220, 360))
    arrow(d, (680, 560), (680, 380))
    arrow(d, (850, 610), (1040, 360))
    arrow(d, (1040, 560), (850, 360))

    note_f = font(size=22)
    notes = [
        ("1. 入口可信化：接入层完成报文结构、摘要、签名、时间、序号和授权范围校验。", 120, 860),
        ("2. 决策网关化：云端负责协调，OTA、数字钥匙、V2X 等最终安全结果由车端网关判定。", 120, 900),
        ("3. 证据链路化：事件在网关侧形成哈希链，再通过批次 Merkle 根与合约记录完成可追溯锚定。", 120, 940),
        ("4. 展示闭环化：控制台呈现聚合状态、攻防演示与审计结果，但不替代底层安全决策。", 120, 980),
    ]
    for text, x, y in notes:
        d.text((x, y), text, font=note_f, fill=(50, 64, 84))
    img.save(out)
    return out


def set_run_font(run, east_asia: str = "宋体", ascii_font: str = "Times New Roman", size: int = 12, bold: bool = False):
    run.font.name = ascii_font
    run._element.rPr.rFonts.set(qn("w:eastAsia"), east_asia)
    run.font.size = Pt(size)
    run.bold = bold


def set_doc_defaults(doc: Document) -> None:
    section = doc.sections[0]
    section.page_width = Mm(210)
    section.page_height = Mm(297)
    section.top_margin = Mm(25.4)
    section.bottom_margin = Mm(25.4)
    section.left_margin = Mm(31.7)
    section.right_margin = Mm(31.7)
    normal = doc.styles["Normal"]
    normal.font.name = "Times New Roman"
    normal._element.rPr.rFonts.set(qn("w:eastAsia"), "宋体")
    normal.font.size = Pt(12)
    for style_name in ["Heading 1", "Heading 2", "Heading 3", "Title"]:
        style = doc.styles[style_name]
        style.font.name = "Times New Roman"
        style._element.rPr.rFonts.set(qn("w:eastAsia"), "黑体")
    doc.styles["Heading 1"].font.size = Pt(16)
    doc.styles["Heading 2"].font.size = Pt(14)
    doc.styles["Heading 3"].font.size = Pt(12)


def add_page_number(paragraph) -> None:
    paragraph.alignment = WD_ALIGN_PARAGRAPH.CENTER
    run = paragraph.add_run()
    for tag, value in [("begin", None), ("instr", "PAGE"), ("end", None)]:
        if tag == "instr":
            el = OxmlElement("w:instrText")
            el.set(qn("xml:space"), "preserve")
            el.text = value
        else:
            el = OxmlElement("w:fldChar")
            el.set(qn("w:fldCharType"), tag)
        run._r.append(el)


def para(doc: Document, text: str = "", style: str = "Normal", center: bool = False) -> None:
    p = doc.add_paragraph(style=style)
    p.paragraph_format.line_spacing = 1.5
    p.paragraph_format.space_after = Pt(0)
    p.paragraph_format.first_line_indent = Pt(0 if center or style != "Normal" else 24)
    if center:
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


def bullet(doc: Document, text: str) -> None:
    p = doc.add_paragraph()
    p.paragraph_format.line_spacing = 1.5
    p.paragraph_format.first_line_indent = Pt(0)
    p.paragraph_format.left_indent = Pt(18)
    run = p.add_run(text)
    set_run_font(run, east_asia="宋体", size=12)


def caption(doc: Document, text: str) -> None:
    p = doc.add_paragraph()
    p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    p.paragraph_format.line_spacing = 1.5
    run = p.add_run(text)
    set_run_font(run, east_asia="宋体", size=10)


def add_image(doc: Document, path: Path, cap: str, width: float = 5.8) -> None:
    if path.exists():
        p = doc.add_paragraph()
        p.alignment = WD_ALIGN_PARAGRAPH.CENTER
        p.add_run().add_picture(str(path), width=Inches(width))
    else:
        para(doc, "【此处预留图片位置】", center=True)
    caption(doc, cap)


def add_cover(doc: Document) -> None:
    lines = [
        ("附件2：", 12, False),
        ("", 12, False),
        ("第十九届全国大学生信息安全竞赛（作品赛）", 16, True),
        ("暨第三届“长城杯”网数智安全大赛（作品赛）", 16, True),
        ("", 12, False),
        ("作品报告", 22, True),
        ("", 12, False),
        ("■自由赛道             □命题赛道", 14, False),
        ("", 12, False),
        (f"作品名称：{TITLE}", 14, False),
        ("电子邮箱：", 14, False),
        ("提交日期：2026年7月4日", 14, False),
    ]
    for text, size, bold in lines:
        p = doc.add_paragraph()
        p.alignment = WD_ALIGN_PARAGRAPH.LEFT if text == "附件2：" else WD_ALIGN_PARAGRAPH.CENTER
        p.paragraph_format.line_spacing = 1.5
        run = p.add_run(text)
        set_run_font(run, east_asia="黑体" if bold else "宋体", size=size, bold=bold)
    para(doc, "")
    para(doc, "填写说明", style="Heading 3")
    notes = [
        "1. 所有参赛项目必须为一个基本完整的设计。作品报告书旨在能够清晰准确地阐述（或图示）该参赛队的参赛项目（或方案）。",
        "2. 作品报告采用A4纸撰写。除标题外，所有内容必需为宋体、小四号字、1.5倍行距。",
        "3. 作品报告中各项目说明文字部分仅供参考，作品报告书撰写完毕后，请删除所有说明文字。(本页不删除)",
        "4. 作品报告模板里已经列的内容仅供参考，作者可以在此基础上增加内容或对文档结构进行微调。",
        "5. 为保证网评的公平、公正，作品报告中应避免出现作者所在学校、院系和指导教师等泄露身份的信息。",
    ]
    for note in notes:
        para(doc, note)
    doc.add_section(WD_SECTION_START.NEW_PAGE)


def add_toc(doc: Document) -> None:
    para(doc, "目     录", center=True)
    for i, item in enumerate(["摘要", "第一章 作品概述", "第二章 作品设计与实现", "第三章 作品测试与分析", "第四章 创新性说明", "第五章 总结", "参考文献"], start=1):
        para(doc, f"{item}\t{i}")
    doc.add_section(WD_SECTION_START.NEW_PAGE)


def add_code_basis_table(doc: Document) -> None:
    table = doc.add_table(rows=1, cols=2)
    table.style = "Table Grid"
    table.rows[0].cells[0].text = "依据代码"
    table.rows[0].cells[1].text = "工程路径"
    for name, path in CODE_BASIS:
        row = table.add_row().cells
        row[0].text = name
        row[1].text = path
    for row_idx, row in enumerate(table.rows):
        for cell in row.cells:
            for p in cell.paragraphs:
                for r in p.runs:
                    set_run_font(r, east_asia="宋体", ascii_font="Consolas" if row_idx else "Times New Roman", size=9 if row_idx else 10, bold=(row_idx == 0))


def build_doc() -> None:
    diagram = generate_overall_diagram()
    doc = Document()
    set_doc_defaults(doc)
    add_cover(doc)
    add_toc(doc)

    para(doc, "摘要", style="Heading 1")
    para(doc, "AegisDrive 面向车联网安全场景，设计并实现了一套覆盖可信接入、网关策略、联盟链注册、车端仿真与控制台可视化的车云协同安全可信平台。作品聚焦 OTA 升级、数字钥匙、V2X 协同消息和证据存证四类典型业务，目标是在演示环境中回答“谁可以接入、谁可以授权、谁做最终安全判定、事件如何被审计、证据如何被追溯”等核心问题。")
    para(doc, "系统采用“车端网关最终决策、云端接入编排、链上最小可信注册、控制台聚合展示”的设计思路。Go 车端接入服务负责 Envelope 结构校验、HMAC 签名验证、payload_hash 校验、timestamp/nonce/seq 防重放、网关绑定和授权范围检查；C++ 网关通过数字钥匙、V2X 与证据策略模块执行最终安全判定；车辆仿真器驱动 OTA、V2X、数字钥匙和车辆信号场景；Solidity 合约负责实体身份、固件发布、数字钥匙、V2X 信任与证据锚定等可信注册；Vue 控制台负责展示大屏态势、攻防演示和测试结果。")
    para(doc, "作品的创新性体现在三个方面：第一，将网关置于车辆侧安全核心位置，避免由云端页面直接替代车辆最终判定；第二，把 OTA、数字钥匙、V2X 和证据链统一到同一条可验证逻辑链中；第三，结合仿真场景、链上合约和数字孪生控制台形成可重复演示、可审计回放的攻防验证闭环。当前作品适用于车联网安全教学、竞赛展示、策略验证与原型审计，也为后续接入真实 CAN、SOME/IP、KUKSA、生产级 PKI 与 QBFT 联盟链部署预留了扩展空间。")
    para(doc, "关键词：车联网安全；车端网关；可信接入；OTA；数字钥匙；V2X；联盟链；证据锚定")

    para(doc, "第一章 作品概述", style="Heading 1")
    para(doc, "1.1 背景与问题定义", style="Heading 2")
    para(doc, "智能网联汽车由车辆终端、车载网关、云端平台、移动端、路侧设备和联盟链节点共同组成。车辆状态、升级包、数字钥匙授权、V2X 消息和安全证据在多个主体之间流动，任何一个环节缺少身份校验、授权约束或证据追溯，都可能造成错误升级、越权开锁、伪造道路风险、证据不可采信等问题。传统车联网平台往往偏重状态展示和远程运维，缺少从接入、判定、执行到存证的完整安全闭环。")
    para(doc, "AegisDrive 将问题定义为一个跨域协同安全问题：云端可以负责统一入口、业务编排和状态聚合，但不能绕过车辆侧状态直接决定关键安全动作；链上可以负责可信注册和长期审计，但不适合承载高频原始车辆数据；控制台可以展示结果和触发演示，但不能替代网关策略。")
    para(doc, "1.2 作品定位", style="Heading 2")
    para(doc, "AegisDrive 是一个面向车联网安全的车云协同可信平台。当前实现以 Gateway 为车辆侧安全核心，Cloud API 和 vehicle-ingress 负责协调与可信接入，Solidity 合约负责身份、授权、固件发布、数字钥匙、V2X 信任和证据摘要的链上注册，控制台负责统一可视化与攻防演示。")
    para(doc, "1.3 总体功能", style="Heading 2")
    for item in ["可信接入与报文校验：统一 Envelope，校验 schema、event_type、payload_hash、signature、timestamp、nonce、seq、gateway binding、auth scopes 和 rate limit。", "OTA 固件发布、分发、安装与回滚：围绕固件摘要、授权、安装前置条件、分区切换和安装结果形成闭环。", "数字钥匙授权判定：检查授权存在、绑定有效、未吊销、未过期、主体/车辆/网关匹配和 scope 命中。", "V2X 消息可信决策：检查消息新鲜度、重放、发送方信任、撤销状态、候选池阈值和 quorum。", "证据批次锚定与链上存证：校验事件哈希、前序哈希、序号单调、gap、网关一致性，支持批次 Merkle 根锚定。", "统一可视化控制台：展示车队、网关、OTA、V2X、证据、日志、开发报告和攻防演示状态。"]:
        bullet(doc, item)
    para(doc, "1.4 相关工作与对比", style="Heading 2")
    para(doc, "与只展示车辆状态的传统平台相比，本作品把身份、授权、证据、升级和协同消息纳入同一套逻辑链中；与普通区块链存证方案相比，本作品不把上链本身作为目标，而是强调链下实时判定与链上最小可信注册的协作；与单点安全演示相比，本作品能够在同一控制台中复现实验场景、展示网关策略结果，并把关键证据落入可追溯链路。")
    para(doc, "1.5 应用前景", style="Heading 2")
    para(doc, "AegisDrive 可用于车队安全运维原型、网关安全管理验证、OTA 灰度发布演示、数字钥匙访问控制教学、V2X 攻防实验、证据链审计和信息安全竞赛展示。后续接入真实硬件与生产级链环境后，可进一步演进为车辆安全策略验证平台。")

    para(doc, "第二章 作品设计与实现", style="Heading 1")
    para(doc, "2.1 系统总体架构", style="Heading 2")
    para(doc, "系统总体关系如图 2.1 所示。图中各层并非简单上下游关系，而是围绕“入口可信化、决策网关化、证据链路化、展示闭环化”形成协同：外部主体通过云端接入层提交消息，车端网关结合车辆状态和链上/云端注册信息做最终策略判定，仿真层提供可重复实验状态，联盟链保存身份、授权、固件和证据等低频可信对象，控制台展示聚合指标与审计结果。")
    add_image(doc, diagram, "图 2.1 AegisDrive 总体关系与信任闭环图", width=6.1)
    para(doc, "本报告的实现分析主要依据表 2.1 所列核心代码。", style="Normal")
    add_code_basis_table(doc)
    caption(doc, "表 2.1 核心代码依据与工程路径")
    add_image(doc, SCREENSHOTS / "fig-2-dashboard.png", "图 2.2 AegisDrive 数字孪生控制台总览界面", width=5.8)

    para(doc, "2.2 关键业务流程", style="Heading 2")
    para(doc, "车端信号写入流程由仿真器负责，场景预设通过 `/simulator/scenarios/apply` 改变车辆速度、档位、电量、门锁等状态，并把事件写入本地事件流。网关安全判定流程以车辆状态、请求主体、绑定状态、授权状态和风险状态为输入，输出 ALLOW、DENY、CANDIDATE、CONFIRMED、REJECTED、EXPIRED 等结果。证据闭环流程由网关产生事件证据，聚合成批次后计算 Merkle 根，再由链上合约登记锚定对象。OTA、数字钥匙和 V2X 则分别围绕安装、访问控制和候选池确认形成独立业务闭环。")
    para(doc, "2.3 车端接入模块实现", style="Heading 2")
    para(doc, "`vehicle-ingress-go` 的职责是安全入口与消息投递，而不是替代业务域做最终决策。`protocol.go` 定义了 `Envelope`，包含 `message_id`、`idempotency_key`、`vehicle_id`、`gateway_id`、`boot_id`、`seq`、`nonce`、`timestamp`、`event_type`、`payload_hash`、`signature`、`key_version` 和 `payload` 等字段；同时实现 canonical payload hash、HMAC 签名基串和 payload identity 一致性检查。`server.go` 在接收单条或批量消息后执行结构校验、防重放、序号推进、幂等、速率限制、网关绑定和 scope 校验，再按事件类型投递到不同消息流。")
    para(doc, "2.4 网关策略模块实现", style="Heading 2")
    para(doc, "数字钥匙策略在 `digital_key_policy.cpp` 中实现，拒绝条件包括授权缺失、绑定非 ACTIVE、授权非 ACTIVE、授权已撤销、尚未生效、已过期、主体不匹配、车辆不匹配、网关不匹配和 scope 不命中。V2X 策略在 `v2x_policy.cpp` 中实现，重点检查 nonce 重放、30 秒新鲜度窗口、发送方信任、发送方撤销、候选池 TTL、支持者去重、threshold 达成状态。证据策略在 `evidence_policy.cpp` 中实现，能够重新计算 event_hash 和 payload_hash，并检查哈希篡改、链路断裂、序号非单调、序号 gap 和 gateway_id 不一致。")
    para(doc, "2.5 车端仿真与演示引擎", style="Heading 2")
    para(doc, "车辆仿真器以 FastAPI 形式提供状态读写、场景应用、OTA 安装/回滚、数字钥匙请求、V2X 消息注入、事件清空和状态重置接口。预设场景包括 OTA_READY、OTA_BLOCKED_MOVING、OTA_BLOCKED_LOW_BATTERY、NORMAL_DRIVING、PARKED_LOCKED、PARKED_UNLOCKED、V2X_TEST_READY、DIGITAL_KEY_TEST_READY 和 RESET_ALL，便于把复杂车辆状态抽象成可重复实验单元。")
    para(doc, "2.6 链上合约设计", style="Heading 2")
    para(doc, "链上治理层通过多个合约承载低频可信注册：EntityIdentityRegistry 管理实体身份、密钥版本、信任分数和吊销；FirmwareReleaseRegistry 记录固件发布、吊销和安装证明；DigitalKeyRegistry 负责数字钥匙发行、吊销和删除；V2XTrustRegistry 负责 V2X 实体注册、撤销、信誉分更新和分页查询；证据相关注册表负责事件证据、BFT 确认、无效化、网关批次锚定、Merkle 根和链路连续性。")
    add_image(doc, SCREENSHOTS / "fig-6-besu.png", "图 2.3 Besu 联盟链治理与节点状态界面", width=5.8)
    para(doc, "2.7 控制台与可视化实现", style="Heading 2")
    para(doc, "控制台总览页聚合车队、网关、可信业务、证据链和告警态势。Dashboard 页和 `dashboard.store.ts` 负责把多个接口的状态汇聚为可展示指标，支持 OTA、V2X、数字钥匙等演示模式切换。控制台展示的是聚合指标和演示入口，不承担底层安全策略执行职责。")
    para(doc, "2.8 数据与配置设计", style="Heading 2")
    para(doc, "项目将场景配置、部署配置、链配置、信号配置和运行态数据分层管理。静态配置便于演示环境复现，运行态数据保存在 runtime、数据库、对象存储或链上注册表中，保证状态回放、测试复验和审计查询能够分层定位。")

    para(doc, "第三章 作品测试与分析", style="Heading 1")
    para(doc, "3.1 测试目标", style="Heading 2")
    para(doc, "测试目标包括功能正确性、策略一致性、链上记录完整性、攻防判定有效性和页面展示准确性。具体而言，测试需要证明合法报文能够进入消息流，非法报文被拒绝；OTA、数字钥匙、V2X 和证据链均能形成闭环；控制台展示与底层状态保持一致；同时，对尚未完成的生产链路如 command dispatcher 应明确标记为后续扩展。")
    para(doc, "3.2 测试环境", style="Heading 2")
    para(doc, "当前测试环境为仿真/演示环境，不是量产车硬件环境。系统由 Vue 控制台、Go 车端接入服务、Python 车辆仿真器、C++ 网关策略模块和 Solidity 合约共同组成；链环境使用 Besu 开发/演示部署，可验证合约交互、状态展示和证据锚定思路，但不等同于生产级 QBFT 联盟链。")
    para(doc, "3.3 功能测试", style="Heading 2")
    for item in ["可信接入测试：覆盖合法报文、非法 event_type、重复 nonce、seq 回退、错误签名、payload_hash 不匹配、payload identity 不一致等场景。", "OTA 测试：覆盖车辆静止、电量不足、行驶中阻断、包缺失、哈希不一致、吊销后安装、安装结果记录和回滚支撑。", "数字钥匙测试：覆盖授权有效、授权过期、主体不匹配、scope 不匹配、网关不匹配、撤销后访问和重放攻击。", "V2X 测试：覆盖 freshness 过期、sender untrusted、sender revoked、候选阈值未达、候选阈值达成、重复 supporter 和候选池过期。", "证据测试：覆盖事件哈希重算、哈希链连续性、批次注册、锚定结果、链路断裂检测、无效化与恢复。"]:
        bullet(doc, item)
    add_image(doc, SCREENSHOTS / "fig-5-digital-key.png", "图 3.1 数字钥匙授权状态与访问判定界面", width=5.8)
    add_image(doc, SCREENSHOTS / "fig-4-v2x.png", "图 3.2 V2X 多源候选确认与异常清理界面", width=5.8)
    para(doc, "3.4 安全测试", style="Heading 2")
    para(doc, "安全测试重点验证重放攻击、越权访问、篡改检测和跨域约束。接入层通过 nonce 和 seq 阻断重复或回退消息；网关数字钥匙策略通过主体、车辆、网关、时间和 scope 约束阻断越权访问；证据策略通过 event_hash、prev_event_hash、seq 和 gateway_id 检测证据链断裂；OTA 和数字钥匙动作还可结合车速、电量、档位和授权状态进行联动约束。")
    para(doc, "3.5 性能与稳定性分析", style="Heading 2")
    para(doc, "从实现结构看，接入层支持批量消息和消息流投递，控制台通过轮询与聚合层降低前端页面的接口复杂度，合约层增加分页查询以避免大规模数据遍历导致 Gas 风险。当前作品更侧重竞赛演示与策略闭环验证，高并发车辆、多 worker 并发、Redis redelivery、真实 MySQL 并发冲突和生产级故障恢复仍属于后续增强方向。")
    para(doc, "3.6 结果分析", style="Heading 2")
    para(doc, "测试结果表明，作品已经能够展示“前端可见、后端可验、链上可查”的核心特征：攻击或异常请求可以被接入层或网关策略层拒绝，合规事件可以进入候选池、生成证据或完成锚定，控制台能够展示业务状态、证据批次和测试报告。对于命令下发等代码中明确标记为 PLANNED 的链路，报告不将其计入已完成能力。")
    add_image(doc, SCREENSHOTS / "fig-3-evidence.png", "图 3.3 证据链运行与批次锚定界面", width=5.8)
    add_image(doc, SCREENSHOTS / "fig-7-reports.png", "图 3.4 开发测试报告与验收结果界面", width=5.8)
    para(doc, "3.7 测试结论", style="Heading 2")
    para(doc, "AegisDrive 的核心功能链条已经能够支撑作品赛展示：可信接入、网关策略、链上注册、车辆仿真和控制台展示之间形成了相互印证的闭环。系统仍需在真实硬件、生产级链部署、高并发验证和统一可观测性方面继续增强，但现阶段已经具备清晰的安全边界和可复现实验能力。")

    para(doc, "第四章 创新性说明", style="Heading 1")
    para(doc, "4.1 网关优先决策", style="Heading 2")
    para(doc, "作品将网关作为车辆侧可信核心，云端不直接代替最终安全判定。这一设计更符合车辆安全动作必须结合本地状态、绑定关系和实时风险的工程现实。")
    para(doc, "4.2 多域统一闭环", style="Heading 2")
    para(doc, "作品把 OTA、数字钥匙、V2X、证据和链治理纳入同一套安全框架，避免不同业务域各自为政，使身份、授权、事件和审计能够在同一个平台内关联。")
    para(doc, "4.3 事件证据链与链上锚定联动", style="Heading 2")
    para(doc, "作品不是简单记录日志，而是通过 event_hash、prev_event_hash、payload_hash、seq 和批次 Merkle 根形成可验证证据链，再把摘要对象锚定到链上注册表。")
    para(doc, "4.4 可演示的攻防模式", style="Heading 2")
    para(doc, "作品能够在控制台中切换正常态与攻击态，通过 OTA、V2X、数字钥匙和证据页面展示防护结果，适合竞赛答辩和教学演示。")
    para(doc, "4.5 场景驱动的实验设计", style="Heading 2")
    para(doc, "仿真器通过预置场景把复杂车辆状态拆分为可重复验证的实验单元，使测试从抽象描述变成可操作流程。")
    para(doc, "4.6 现实约束的诚实表达", style="Heading 2")
    para(doc, "报告如实区分已完成、部分完成和计划中能力。例如 command poll 端点当前只完成网关认证和绑定检查，代码中明确标注 dispatcher 未实现，因此不把它包装成完整命令下发能力。这种边界表达增强了作品可信度。")

    para(doc, "第五章 总结", style="Heading 1")
    para(doc, "AegisDrive 完成了一套面向车联网安全的车云协同可信平台原型。系统围绕车端网关最终决策，把可信接入、OTA、数字钥匙、V2X、证据链、联盟链治理和控制台可视化连接成一个可运行、可演示、可审计的整体。")
    para(doc, "当前已经形成闭环的链路包括：车端接入报文校验与消息投递，数字钥匙授权判定，V2X 新鲜度/信任/候选池判定，证据哈希链校验，车辆仿真场景驱动，控制台聚合展示，以及合约层的身份、固件、数字钥匙和 V2X 信任注册。")
    para(doc, "作品的价值在于把车联网安全问题从单点功能展示提升为多主体协同可信验证，适合用于信息安全竞赛、车联网安全课程、攻防演示和工程原型验证。后续可继续增强真实 CAN、SOME/IP、KUKSA 接入，生产级 PKI 和密钥治理，真实 QBFT 联盟链部署，高并发车队测试，统一 metrics/log/tracing，以及更完善的失败恢复与离线回放能力。")

    para(doc, "参考文献", style="Heading 1")
    refs = [
        "[1] ISO. ISO/SAE 21434:2021 Road vehicles — Cybersecurity engineering.",
        "[2] UNECE. UN Regulation No. 155: Cyber security and cyber security management system.",
        "[3] UNECE. UN Regulation No. 156: Software update and software updates management system.",
        "[4] Uptane Project. Uptane Standard for Design and Implementation 2.1.0.",
        "[5] Hyperledger Besu Documentation. Private Networks and QBFT consensus configuration.",
        "[6] NIST. Recommendation for Block Cipher Modes of Operation: GCM and GMAC, SP 800-38D.",
    ]
    for ref in refs:
        para(doc, ref)
    for section in doc.sections:
        add_page_number(section.footer.paragraphs[0])
    doc.save(TARGET)


if __name__ == "__main__":
    build_doc()
