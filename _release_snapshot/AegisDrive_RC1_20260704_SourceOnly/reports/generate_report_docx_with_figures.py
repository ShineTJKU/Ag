from __future__ import annotations

import re
from pathlib import Path

from docx import Document
from docx.enum.section import WD_SECTION_START
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.oxml import OxmlElement
from docx.oxml.ns import qn
from docx.shared import Inches, Mm, Pt


ROOT = Path(r"C:\Users\29170\Desktop\AegisDrive\reports")
SOURCE = ROOT / "AegisDrive_作品报告_完整版.md"
SCREENSHOTS = ROOT / "screenshots"
TARGET = ROOT / "AegisDrive_作品报告_模板格式带截图版.docx"


FIGURES_BY_HEADING = {
    "项目背景": [
        ("fig-1-login.png", "图 1.1 AegisDrive 登录控制台界面"),
    ],
    "系统总体架构": [
        ("fig-2-dashboard.png", "图 2.1 AegisDrive 数字孪生主控台运行界面"),
    ],
    "智能合约与链上治理设计": [
        ("fig-6-besu.png", "图 2.2 Besu 联盟链治理与节点状态界面"),
    ],
    "功能测试结果": [
        ("fig-5-digital-key.png", "图 3.1 数字钥匙授权状态与访问判定界面"),
    ],
    "典型测试场景分析": [
        ("fig-4-v2x.png", "图 3.2 V2X 多源候选确认与异常清理界面"),
    ],
    "链上证据与数据一致性分析": [
        ("fig-3-evidence.png", "图 3.3 证据链运行与批次锚定界面"),
    ],
    "页面与实验展示留白": [
        ("fig-7-reports.png", "图 3.4 开发测试报告与验收结果界面"),
    ],
}


def set_run_font(
    run,
    east_asia: str = "宋体",
    ascii_font: str = "Times New Roman",
    size: int = 12,
    bold: bool = False,
) -> None:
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

    for style_name in ["Title", "Heading 1", "Heading 2", "Heading 3"]:
        style = doc.styles[style_name]
        style.font.name = "Times New Roman"
        style._element.rPr.rFonts.set(qn("w:eastAsia"), "黑体")

    doc.styles["Title"].font.size = Pt(20)
    doc.styles["Heading 1"].font.size = Pt(16)
    doc.styles["Heading 1"].font.bold = True
    doc.styles["Heading 2"].font.size = Pt(14)
    doc.styles["Heading 2"].font.bold = True
    doc.styles["Heading 3"].font.size = Pt(12)
    doc.styles["Heading 3"].font.bold = True


def add_page_number(paragraph) -> None:
    paragraph.alignment = WD_ALIGN_PARAGRAPH.CENTER
    run = paragraph.add_run()
    fld_begin = OxmlElement("w:fldChar")
    fld_begin.set(qn("w:fldCharType"), "begin")
    instr = OxmlElement("w:instrText")
    instr.set(qn("xml:space"), "preserve")
    instr.text = "PAGE"
    fld_end = OxmlElement("w:fldChar")
    fld_end.set(qn("w:fldCharType"), "end")
    run._r.append(fld_begin)
    run._r.append(instr)
    run._r.append(fld_end)


def add_cover(doc: Document, work_title: str) -> None:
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
        (f"作品名称：{work_title}", 14, False),
        ("电子邮箱：", 14, False),
        ("提交日期：2026年7月4日", 14, False),
    ]
    for text, size, bold in lines:
        p = doc.add_paragraph()
        p.alignment = WD_ALIGN_PARAGRAPH.CENTER if text != "附件2：" else WD_ALIGN_PARAGRAPH.LEFT
        p.paragraph_format.line_spacing = 1.5
        run = p.add_run(text)
        set_run_font(run, east_asia="黑体" if bold else "宋体", size=size, bold=bold)

    doc.add_paragraph()
    p = doc.add_paragraph()
    p.alignment = WD_ALIGN_PARAGRAPH.LEFT
    run = p.add_run("填写说明")
    set_run_font(run, east_asia="黑体", size=12, bold=True)
    notes = [
        "1. 所有参赛项目必须为一个基本完整的设计。作品报告书旨在能够清晰准确地阐述（或图示）该参赛队的参赛项目（或方案）。",
        "2. 作品报告采用A4纸撰写。除标题外，所有内容必需为宋体、小四号字、1.5倍行距。",
        "3. 作品报告中各项目说明文字部分仅供参考，作品报告书撰写完毕后，请删除所有说明文字。(本页不删除)",
        "4. 作品报告模板里已经列的内容仅供参考，作者可以在此基础上增加内容或对文档结构进行微调。",
        "5. 为保证网评的公平、公正，作品报告中应避免出现作者所在学校、院系和指导教师等泄露身份的信息。",
    ]
    for note in notes:
        add_paragraph_text(doc, note)
    doc.add_section(WD_SECTION_START.NEW_PAGE)


def add_toc_page(doc: Document) -> None:
    p = doc.add_paragraph()
    p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    run = p.add_run("目     录")
    set_run_font(run, east_asia="黑体", size=16, bold=True)
    entries = [
        "摘要",
        "第一章 作品概述",
        "第二章 作品设计与实现",
        "第三章 作品测试与分析",
        "第四章 创新性说明",
        "第五章 总结",
        "参考文献",
    ]
    for idx, entry in enumerate(entries, start=1):
        p = doc.add_paragraph()
        p.paragraph_format.line_spacing = 1.5
        run = p.add_run(f"{entry}\t{idx}")
        set_run_font(run)
    doc.add_section(WD_SECTION_START.NEW_PAGE)


def parse_markdown_sections(text: str):
    title = ""
    sections: list[tuple[str, list[str]]] = []
    current_heading = None
    current_lines: list[str] = []
    for line in text.splitlines():
        if line.startswith("# "):
            title = line[2:].strip()
            continue
        if line.startswith("## "):
            if current_heading is not None:
                sections.append((current_heading, current_lines))
            current_heading = line[3:].strip()
            current_lines = []
            continue
        if current_heading is not None:
            current_lines.append(line)
    if current_heading is not None:
        sections.append((current_heading, current_lines))
    return title, sections


def clean_inline_markdown(text: str) -> str:
    text = re.sub(r"\*\*(.*?)\*\*", r"\1", text)
    text = re.sub(r"`([^`]+)`", r"\1", text)
    return text


def add_paragraph_text(doc: Document, text: str, style: str = "Normal", center: bool = False) -> None:
    p = doc.add_paragraph(style=style)
    p.paragraph_format.line_spacing = 1.5
    p.paragraph_format.space_after = Pt(0)
    if center:
        p.alignment = WD_ALIGN_PARAGRAPH.CENTER
        p.paragraph_format.first_line_indent = Pt(0)
    elif style == "Normal":
        p.paragraph_format.first_line_indent = Pt(24)
    run = p.add_run(clean_inline_markdown(text))
    if style == "Normal":
        set_run_font(run, east_asia="宋体", size=12)
    elif style == "Heading 1":
        set_run_font(run, east_asia="黑体", size=16, bold=True)
    elif style == "Heading 2":
        set_run_font(run, east_asia="黑体", size=14, bold=True)
    elif style == "Heading 3":
        set_run_font(run, east_asia="黑体", size=12, bold=True)
    else:
        set_run_font(run, east_asia="宋体", size=12)


def add_code_block(doc: Document, code_lines: list[str]) -> None:
    for line in code_lines:
        p = doc.add_paragraph()
        p.paragraph_format.line_spacing = 1.2
        p.paragraph_format.first_line_indent = Pt(0)
        run = p.add_run(line)
        set_run_font(run, east_asia="Consolas", ascii_font="Consolas", size=9)


def add_table(doc: Document, table_lines: list[str]) -> None:
    rows = []
    for line in table_lines:
        if re.match(r"^\|\s*-", line):
            continue
        cells = [clean_inline_markdown(cell.strip()) for cell in line.strip().strip("|").split("|")]
        rows.append(cells)
    if not rows:
        return
    table = doc.add_table(rows=len(rows), cols=max(len(r) for r in rows))
    table.style = "Table Grid"
    for r_idx, row in enumerate(rows):
        for c_idx, cell in enumerate(row):
            p = table.cell(r_idx, c_idx).paragraphs[0]
            p.paragraph_format.line_spacing = 1.2
            run = p.add_run(cell)
            set_run_font(run, east_asia="宋体", size=10, bold=(r_idx == 0))


def add_figure(doc: Document, filename: str, caption: str) -> None:
    image_path = SCREENSHOTS / filename
    if image_path.exists():
        p = doc.add_paragraph()
        p.alignment = WD_ALIGN_PARAGRAPH.CENTER
        p.paragraph_format.first_line_indent = Pt(0)
        p.add_run().add_picture(str(image_path), width=Inches(5.8))
    else:
        p = doc.add_paragraph()
        p.alignment = WD_ALIGN_PARAGRAPH.CENTER
        p.paragraph_format.first_line_indent = Pt(0)
        run = p.add_run("【此处预留图片位置】")
        set_run_font(run, east_asia="宋体", size=12)
    cap = doc.add_paragraph()
    cap.alignment = WD_ALIGN_PARAGRAPH.CENTER
    cap.paragraph_format.first_line_indent = Pt(0)
    cap.paragraph_format.line_spacing = 1.5
    run = cap.add_run(caption)
    set_run_font(run, east_asia="宋体", size=10)


def maybe_add_figures(doc: Document, heading: str) -> None:
    normalized = re.sub(r"^\d+(?:\.\d+)*\s+", "", heading).strip()
    for filename, caption in FIGURES_BY_HEADING.get(normalized, []):
        add_figure(doc, filename, caption)


def render_section(doc: Document, heading: str, lines: list[str]) -> None:
    if heading == "附录：Mermaid 图代码汇总":
        return
    add_paragraph_text(doc, heading, style="Heading 1")

    i = 0
    while i < len(lines):
        line = lines[i].rstrip()
        stripped = line.strip()
        if not stripped:
            i += 1
            continue
        if stripped.startswith("### "):
            subheading = stripped[4:].strip()
            add_paragraph_text(doc, subheading, style="Heading 2")
            maybe_add_figures(doc, subheading)
            i += 1
            continue
        if stripped.startswith("#### "):
            subheading = stripped[5:].strip()
            add_paragraph_text(doc, subheading, style="Heading 3")
            maybe_add_figures(doc, subheading)
            i += 1
            continue
        if stripped.startswith("```"):
            block = []
            i += 1
            while i < len(lines) and not lines[i].strip().startswith("```"):
                block.append(lines[i])
                i += 1
            add_code_block(doc, block)
            i += 1
            continue
        if stripped.startswith("|"):
            block = [line]
            i += 1
            while i < len(lines) and lines[i].strip().startswith("|"):
                block.append(lines[i])
                i += 1
            add_table(doc, block)
            continue
        if re.match(r"^\d+\.\s", stripped):
            p = doc.add_paragraph(style="Normal")
            p.paragraph_format.line_spacing = 1.5
            p.paragraph_format.first_line_indent = Pt(0)
            run = p.add_run(clean_inline_markdown(stripped))
            set_run_font(run, east_asia="宋体", size=12)
            i += 1
            continue
        add_paragraph_text(doc, stripped.replace("**关键词：**", "关键词："))
        i += 1


def render_references(doc: Document, lines: list[str]) -> None:
    add_paragraph_text(doc, "参考文献", style="Heading 1")
    for line in lines:
        stripped = line.strip()
        if not stripped:
            continue
        p = doc.add_paragraph()
        p.paragraph_format.line_spacing = 1.5
        p.paragraph_format.first_line_indent = Pt(-24)
        p.paragraph_format.left_indent = Pt(24)
        run = p.add_run(clean_inline_markdown(stripped))
        set_run_font(run, east_asia="宋体", size=12)


def build_doc() -> None:
    text = SOURCE.read_text(encoding="utf-8")
    title, sections = parse_markdown_sections(text)
    doc = Document()
    set_doc_defaults(doc)
    add_cover(doc, title)
    add_toc_page(doc)

    reference_lines: list[str] = []
    for heading, lines in sections:
        if heading == "参考文献":
            reference_lines = lines
            continue
        render_section(doc, heading, lines)
    if reference_lines:
        render_references(doc, reference_lines)
    for section in doc.sections:
        add_page_number(section.footer.paragraphs[0])
    doc.save(TARGET)


if __name__ == "__main__":
    build_doc()
