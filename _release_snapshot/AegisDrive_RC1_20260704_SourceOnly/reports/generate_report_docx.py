from __future__ import annotations

import re
from pathlib import Path

from docx import Document
from docx.enum.section import WD_SECTION_START
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.oxml.ns import qn
from docx.shared import Mm, Pt


ROOT = Path(r"C:\Users\29170\Desktop\AegisDrive\reports")
SOURCE = ROOT / "AegisDrive_作品报告_完整版.md"
TARGET = ROOT / "AegisDrive_作品报告_模板格式版.docx"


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


def add_cover(doc: Document, work_title: str) -> None:
    lines = [
        "",
        "第十九届全国大学生信息安全竞赛（作品赛）",
        "暨第三届“长城杯”网数智安全大赛（作品赛）",
        "",
        "作品报告",
        "",
        "",
        f"作品名称：{work_title}",
        "赛道：自由赛道",
        "提交日期：2026年7月1日",
    ]
    for idx, text in enumerate(lines):
        p = doc.add_paragraph()
        p.alignment = WD_ALIGN_PARAGRAPH.CENTER
        p.paragraph_format.line_spacing = 1.5
        if idx in [1, 2]:
            run = p.add_run(text)
            set_run_font(run, east_asia="黑体", size=16, bold=True)
        elif idx == 4:
            run = p.add_run(text)
            set_run_font(run, east_asia="黑体", size=22, bold=True)
        elif text.startswith("作品名称") or text.startswith("赛道") or text.startswith("提交日期"):
            run = p.add_run(text)
            set_run_font(run, east_asia="宋体", size=14)
        else:
            run = p.add_run(text)
            set_run_font(run, east_asia="宋体", size=12)
    doc.add_section(WD_SECTION_START.NEW_PAGE)


def add_toc_page(doc: Document) -> None:
    p = doc.add_paragraph()
    p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    run = p.add_run("目    录")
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
    for entry in entries:
        p = doc.add_paragraph()
        p.paragraph_format.line_spacing = 1.5
        p.paragraph_format.first_line_indent = Pt(0)
        run = p.add_run(entry)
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


def add_paragraph_text(doc: Document, text: str, style: str = "Normal", center: bool = False) -> None:
    p = doc.add_paragraph(style=style)
    p.paragraph_format.line_spacing = 1.5
    p.paragraph_format.space_after = Pt(0)
    if center:
        p.alignment = WD_ALIGN_PARAGRAPH.CENTER
        p.paragraph_format.first_line_indent = Pt(0)
    elif style == "Normal":
        p.paragraph_format.first_line_indent = Pt(24)
    run = p.add_run(text)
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
        cells = [cell.strip() for cell in line.strip().strip("|").split("|")]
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
            add_paragraph_text(doc, stripped[4:].strip(), style="Heading 2")
            i += 1
            continue
        if stripped.startswith("#### "):
            add_paragraph_text(doc, stripped[5:].strip(), style="Heading 3")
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
            run = p.add_run(stripped)
            set_run_font(run, east_asia="宋体", size=12)
            i += 1
            continue
        if stripped.startswith("**关键词：**"):
            add_paragraph_text(doc, stripped.replace("**", ""))
            i += 1
            continue
        add_paragraph_text(doc, stripped)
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
        run = p.add_run(stripped)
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
    doc.save(TARGET)


if __name__ == "__main__":
    build_doc()
