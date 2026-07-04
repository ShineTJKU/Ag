from __future__ import annotations

import shutil
from pathlib import Path

import matplotlib as mpl
import matplotlib.pyplot as plt
from matplotlib.patches import FancyArrowPatch, FancyBboxPatch, Rectangle
from docx import Document
from docx.enum.section import WD_SECTION_START
from docx.enum.table import WD_TABLE_ALIGNMENT, WD_CELL_VERTICAL_ALIGNMENT
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.oxml import OxmlElement
from docx.oxml.ns import qn
from docx.shared import Inches, Mm, Pt


ROOT = Path(r"C:\Users\29170\Desktop\AegisDrive")
REPORTS = ROOT / "reports"
FIGURES = REPORTS / "figures"
SCREENSHOTS = REPORTS / "screenshots"
TARGET = REPORTS / "AegisDrive_作品报告_按大纲重写版改5.docx"
FINAL_TARGET = Path(r"C:\Users\29170\Documents\xwechat_files\wxid_jejyoj6isznh22_9708\msg\file\2026-07\作品报告改5.docx")
REVIEW_MD = REPORTS / "AegisDrive_作品报告_按大纲重写版改4_Nature预审记录.md"
CHANGELOG_MD = REPORTS / "AegisDrive_作品报告_按大纲重写版改5_changelog.md"
REFERENCE_CHECK_MD = REPORTS / "AegisDrive_作品报告_按大纲重写版改5_reference_check.md"
RISK_CHECK_MD = REPORTS / "AegisDrive_作品报告_按大纲重写版改5_risk_check.md"
REVIEW_MD = REPORTS / "AegisDrive_作品报告_按大纲重写版改5_Nature预审记录.md"
TITLE = "AegisDrive 车云协同安全可信平台设计与原型验证"


def configure_matplotlib() -> None:
    mpl.rcParams.update({
        "font.family": "sans-serif",
        "font.sans-serif": ["Microsoft YaHei", "SimHei", "Arial", "DejaVu Sans"],
        "svg.fonttype": "none",
        "pdf.fonttype": 42,
        "font.size": 7,
        "axes.spines.top": False,
        "axes.spines.right": False,
        "axes.linewidth": 0.8,
        "figure.facecolor": "white",
        "savefig.facecolor": "white",
    })


def box(ax, x, y, w, h, title, subtitle="", fc="#F8FAFC", ec="#64748B", fs=7.0, lw=1.0):
    patch = FancyBboxPatch(
        (x, y), w, h,
        boxstyle="round,pad=0.016,rounding_size=0.022",
        linewidth=lw, edgecolor=ec, facecolor=fc
    )
    ax.add_patch(patch)
    text = f"{title}\n{subtitle}" if subtitle else title
    ax.text(x + w / 2, y + h / 2, text, ha="center", va="center",
            fontsize=fs, fontweight="bold", color="#111827", linespacing=1.24)


def arrow(ax, p1, p2, color="#315E9E", rad=0.0, lw=1.1):
    ax.add_patch(FancyArrowPatch(
        p1, p2, arrowstyle="-|>", mutation_scale=9.5, linewidth=lw,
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


def figure_regulatory_research_context() -> Path:
    configure_matplotlib()
    fig = plt.figure(figsize=(7.1, 4.7), dpi=300)
    ax = fig.add_subplot(111)
    ax.set_axis_off()
    ax.set_xlim(0, 1)
    ax.set_ylim(0, 1)
    ax.text(0.02, 0.95, "a", fontsize=12, fontweight="bold")
    ax.text(0.07, 0.95, "法规与研究背景到作品问题的收敛", fontsize=11.2, fontweight="bold")
    ax.text(0.07, 0.895, "车联网安全约束从单点防护转向身份、数据、软件更新、运行监测与审计证据的连续治理。", fontsize=6.7, color="#475569")

    left = [
        ("国内数据安全", "网络安全法\n数据安全法\n个人信息保护法\n汽车数据安全规定"),
        ("新近合规要求", "网络数据安全管理条例\n2025-01-01施行\n重要数据 / 审计 / 责任"),
        ("国际车辆监管", "UN R155 CSMS\nUN R156 SUMS\nISO/SAE 21434\nISO 24089"),
        ("安全研究线索", "Uptane OTA\nV2X trust\nDigital Key relay\nBlockchain audit"),
    ]
    right = [
        ("问题1", "谁可以进入车辆运行数据面"),
        ("问题2", "谁对车辆动作作最终安全判定"),
        ("问题3", "安全事件如何形成可验证证据"),
        ("问题4", "链上记录如何避免替代实时控制"),
    ]
    for i, (t, s) in enumerate(left):
        y = 0.71 - i * 0.17
        box(ax, 0.045, y, 0.265, 0.12, t, s, "#F8FAFC", "#94A3B8", fs=5.6)
    ax.add_patch(Rectangle((0.385, 0.31), 0.23, 0.42, facecolor="#EAF4FF", edgecolor="#2C7BB6", linewidth=1.1))
    ax.text(0.50, 0.59, "AegisDrive", ha="center", va="center", fontsize=9.0, fontweight="bold")
    ax.text(0.50, 0.51, "车端可信网关\n云端治理编排\n链上可信注册\n数字孪生验证", ha="center", va="center", fontsize=6.4, fontweight="bold", linespacing=1.32)
    for i in range(len(left)):
        arrow(ax, (0.31, 0.77 - i * 0.17), (0.385, 0.52), color="#64748B", rad=0.10 - i * 0.06, lw=0.8)
    for i, (t, s) in enumerate(right):
        y = 0.70 - i * 0.15
        box(ax, 0.70, y, 0.245, 0.10, t, s, "#EAF8F0", "#2E8B57", fs=5.8)
        arrow(ax, (0.615, 0.52), (0.70, y + 0.05), color="#2E8B57", rad=-0.08 + i * 0.04, lw=0.8)
    ax.text(0.05, 0.095, "报告写作准则：法规给出责任边界，研究给出机制启示，源码给出实现事实，结论只覆盖已验证的竞赛原型。", fontsize=6.6, color="#334155")
    return save_figure(fig, "aegisdrive_gai4_regulatory_research_context")


def figure_two_plane_architecture() -> Path:
    configure_matplotlib()
    fig = plt.figure(figsize=(7.1, 5.5), dpi=300)
    ax = fig.add_subplot(111)
    ax.set_axis_off()
    ax.set_xlim(0, 1)
    ax.set_ylim(0, 1)
    ax.text(0.02, 0.955, "b", fontsize=12, fontweight="bold")
    ax.text(0.07, 0.955, "AegisDrive 双平面总体架构", fontsize=11.4, fontweight="bold")
    ax.text(0.07, 0.905, "管理平面处理发布、授权、查询与治理；车辆运行平面处理高并发消息、异步工人和车辆侧安全事实。", fontsize=6.8, color="#475569")

    ax.add_patch(Rectangle((0.035, 0.55), 0.93, 0.28, facecolor="#F8FAFC", edgecolor="#CBD5E1", linewidth=1.0))
    ax.add_patch(Rectangle((0.035, 0.18), 0.93, 0.29, facecolor="#F7FEF9", edgecolor="#BBF7D0", linewidth=1.0))
    ax.text(0.05, 0.805, "管理平面", fontsize=8.5, fontweight="bold", color="#1E3A8A")
    ax.text(0.05, 0.445, "车辆运行平面", fontsize=8.5, fontweight="bold", color="#166534")

    admin = [
        ("Console Web", "态势 / 配置\n审计查询"),
        ("Cloud API", "白名单治理接口\n链写代理"),
        ("MySQL / MinIO", "状态库\n固件对象"),
        ("Besu", "身份 / 授权\n证据摘要"),
    ]
    for i, (t, s) in enumerate(admin):
        x = 0.10 + i * 0.215
        box(ax, x, 0.63, 0.16, 0.115, t, s, "#EEF4FF", "#4C6FB3", fs=6.0)
        if i < len(admin) - 1:
            arrow(ax, (x + 0.16, 0.688), (x + 0.215, 0.688), "#4C6FB3")

    runtime = [
        ("Simulator / Qt HMI", "场景输入\n数字孪生"),
        ("C++ Gateway", "OTA / Key / V2X\n最终判定"),
        ("Vehicle Ingress", "HMAC / nonce\nseq / rate limit"),
        ("Redis Streams", "domain streams\nbackpressure"),
        ("Go Workers", "OTA / V2X\nEvidence / Anchor"),
        ("MySQL / Besu", "持久化\n真实回执"),
    ]
    for i, (t, s) in enumerate(runtime):
        x = 0.055 + i * 0.15
        box(ax, x, 0.265, 0.125, 0.115, t, s, "#EAF8F0", "#2E8B57", fs=5.25)
        if i < len(runtime) - 1:
            arrow(ax, (x + 0.125, 0.322), (x + 0.15, 0.322), "#2E8B57", lw=0.9)

    arrow(ax, (0.395, 0.63), (0.225, 0.38), color="#64748B", rad=0.12, lw=0.9)
    ax.text(0.23, 0.515, "profile / grant / manifest", fontsize=5.6, color="#64748B")
    arrow(ax, (0.805, 0.38), (0.72, 0.63), color="#64748B", rad=-0.10, lw=0.9)
    ax.text(0.73, 0.515, "evidence / tx receipt", fontsize=5.6, color="#64748B")
    return save_figure(fig, "aegisdrive_gai4_two_plane_architecture")


def figure_role_boundary() -> Path:
    configure_matplotlib()
    fig = plt.figure(figsize=(7.1, 4.6), dpi=300)
    ax = fig.add_subplot(111)
    ax.set_axis_off()
    ax.set_xlim(0, 1)
    ax.set_ylim(0, 1)
    ax.text(0.02, 0.94, "c", fontsize=12, fontweight="bold")
    ax.text(0.07, 0.94, "组件权责边界", fontsize=11.3, fontweight="bold")
    roles = [
        ("Console", "展示 / 管理\n不做安全判定", "#EEF4FF", "#4C6FB3"),
        ("Cloud API", "发布 / 授权 / 查询\n白名单链写代理", "#EAF4FF", "#2C7BB6"),
        ("Gateway", "OTA / Digital Key / V2X\n车辆侧最终判定", "#EAF8F0", "#2E8B57"),
        ("Vehicle Ingress", "认证 / 防重放\n限流 / 分流", "#FFF7E6", "#B7791F"),
        ("Workers", "异步持久化\n证据批次 / 上链", "#F1ECFF", "#6B46C1"),
        ("Twin / Simulator", "场景驱动\nA/B slot / 回滚模拟", "#F8FAFC", "#94A3B8"),
    ]
    for i, (t, s, fc, ec) in enumerate(roles):
        row = i // 3
        col = i % 3
        x = 0.075 + col * 0.30
        y = 0.62 - row * 0.28
        box(ax, x, y, 0.23, 0.145, t, s, fc, ec, fs=6.2)

    ax.text(0.09, 0.23, "允许的职责", fontsize=8.2, fontweight="bold", color="#166534")
    ax.text(0.09, 0.18, "云端编排和注册，网关判定，入口清洗，工人落库与锚定，控制台观察。", fontsize=6.2, color="#334155")
    ax.text(0.09, 0.105, "禁止的越界", fontsize=8.2, fontweight="bold", color="#9F1239")
    ax.text(0.09, 0.058, "前端不直连 Besu；Cloud API 不替代车辆动作最终判定；仿真器不伪装为生产安全服务。", fontsize=6.2, color="#334155")
    return save_figure(fig, "aegisdrive_gai4_role_boundary")


def figure_ingress_streams() -> Path:
    configure_matplotlib()
    fig = plt.figure(figsize=(7.1, 4.2), dpi=300)
    ax = fig.add_subplot(111)
    ax.set_axis_off()
    ax.set_xlim(0, 1)
    ax.set_ylim(0, 1)
    ax.text(0.02, 0.94, "d", fontsize=12, fontweight="bold")
    ax.text(0.07, 0.94, "可信接入与 Redis Streams 分流", fontsize=11.2, fontweight="bold")
    checks = ["schema", "event_type", "payload_hash", "HMAC", "timestamp", "nonce", "seq", "binding", "scope", "rate limit"]
    for i, item in enumerate(checks):
        x = 0.045 + (i % 5) * 0.18
        y = 0.70 - (i // 5) * 0.13
        ax.add_patch(Rectangle((x, y), 0.14, 0.065, facecolor="#F8FAFC", edgecolor="#CBD5E1", linewidth=0.8))
        ax.text(x + 0.07, y + 0.032, item, ha="center", va="center", fontsize=5.7, fontweight="bold")
    box(ax, 0.36, 0.43, 0.26, 0.11, "Vehicle Ingress", "高并发可信入口\n拒绝消息进入 rejected stream", "#EAF4FF", "#2C7BB6", fs=6.2)
    for i in range(5):
        arrow(ax, (0.115 + i * 0.18, 0.70), (0.49, 0.54), "#64748B", rad=0.08 - i * 0.04, lw=0.65)
        arrow(ax, (0.115 + i * 0.18, 0.57), (0.49, 0.54), "#64748B", rad=-0.08 + i * 0.04, lw=0.65)
    streams = [
        ("Telemetry", "vehicle.telemetry.raw"),
        ("OTA", "vehicle.ota.result"),
        ("V2X", "vehicle.v2x.decision"),
        ("Digital Key", "vehicle.digital_key.audit"),
        ("Evidence", "vehicle.evidence.raw"),
        ("Rejected", "vehicle.ingress.rejected"),
    ]
    for i, (t, s) in enumerate(streams):
        x = 0.055 + (i % 3) * 0.30
        y = 0.20 - (i // 3) * 0.12
        box(ax, x, y, 0.245, 0.075, t, s, "#FFFFFF" if t != "Rejected" else "#FFF1F2", "#CBD5E1" if t != "Rejected" else "#FDA4AF", fs=5.5)
        arrow(ax, (0.49, 0.43), (x + 0.122, y + 0.075), "#315E9E", rad=-0.12 + i * 0.04, lw=0.75)
    return save_figure(fig, "aegisdrive_gai4_ingress_streams")


def figure_ota_closed_loop() -> Path:
    configure_matplotlib()
    fig = plt.figure(figsize=(7.1, 4.8), dpi=300)
    ax = fig.add_subplot(111)
    ax.set_axis_off()
    ax.set_xlim(0, 1)
    ax.set_ylim(0, 1)
    ax.text(0.02, 0.94, "e", fontsize=12, fontweight="bold")
    ax.text(0.07, 0.94, "OTA 加密分发、网关解密与 A/B 分区安装闭环", fontsize=10.8, fontweight="bold")
    steps = [
        ("固件上传", "release_id\nplaintext hash"),
        ("云端封装", "AES-256-GCM\nrelease_data_key"),
        ("Key Grant", "wrap for gateway\npublic key"),
        ("网关下载", "manifest\nchunks"),
        ("网关校验", "unwrap key\ndecrypt / verify"),
        ("非活动分区", "inactive slot\nA/B record"),
        ("证据回传", "install result\nIngress"),
        ("链上锚定", "tx_hash\nblock_number"),
    ]
    for i, (t, s) in enumerate(steps):
        x = 0.04 + (i % 4) * 0.235
        y = 0.62 if i < 4 else 0.32
        box(ax, x, y, 0.175, 0.12, t, s, "#F8FAFC" if i < 4 else "#EAF8F0", "#2C7BB6" if i < 4 else "#2E8B57", fs=5.6)
        if i < 3 or (4 <= i < 7):
            arrow(ax, (x + 0.175, y + 0.06), (x + 0.235, y + 0.06), "#315E9E")
    arrow(ax, (0.862, 0.62), (0.862, 0.44), "#315E9E", rad=0.12)
    arrow(ax, (0.862, 0.32), (0.745, 0.32), "#315E9E")
    ax.text(0.055, 0.18, "安全含义", fontsize=8.3, fontweight="bold")
    ax.text(0.055, 0.125, "安装成功不是下载成功的同义词。网关必须完成密钥解包、密文解密、分片与明文摘要校验，并保留分区状态和证据路径。", fontsize=6.2, color="#334155")
    return save_figure(fig, "aegisdrive_gai4_ota_closed_loop")


def figure_evidence_state_machine() -> Path:
    configure_matplotlib()
    fig = plt.figure(figsize=(7.1, 4.2), dpi=300)
    ax = fig.add_subplot(111)
    ax.set_axis_off()
    ax.set_xlim(0, 1)
    ax.set_ylim(0, 1)
    ax.text(0.02, 0.94, "f", fontsize=12, fontweight="bold")
    ax.text(0.07, 0.94, "证据事件、批次摘要与链上锚定状态机", fontsize=11.0, fontweight="bold")
    nodes = [
        ("UPLOADED\nPENDING\nLOCAL_ONLY", 0.06, 0.62, "#F8FAFC", "#94A3B8"),
        ("BATCHING", 0.32, 0.62, "#FFF7E6", "#B7791F"),
        ("BATCHED", 0.54, 0.62, "#EAF4FF", "#2C7BB6"),
        ("ANCHORING", 0.76, 0.62, "#F1ECFF", "#6B46C1"),
        ("PENDING_RECEIPT", 0.54, 0.33, "#FFFFFF", "#CBD5E1"),
        ("ANCHORED", 0.76, 0.33, "#EAF8F0", "#2E8B57"),
        ("RETRYABLE_FAILED\nFAILED", 0.30, 0.33, "#FFF1F2", "#FDA4AF"),
    ]
    positions = {}
    for label, x, y, fc, ec in nodes:
        box(ax, x, y, 0.16, 0.105, label, "", fc, ec, fs=5.7)
        positions[label.split("\n")[0]] = (x, y)
    arrow(ax, (0.22, 0.672), (0.32, 0.672), "#64748B")
    arrow(ax, (0.48, 0.672), (0.54, 0.672), "#64748B")
    arrow(ax, (0.70, 0.672), (0.76, 0.672), "#64748B")
    arrow(ax, (0.84, 0.62), (0.84, 0.435), "#2E8B57")
    arrow(ax, (0.70, 0.385), (0.76, 0.385), "#2E8B57")
    arrow(ax, (0.62, 0.62), (0.62, 0.435), "#64748B", rad=0.0)
    arrow(ax, (0.54, 0.385), (0.46, 0.385), "#9F1239")
    ax.text(0.06, 0.18, "源码事实边界：当前批次字段兼容命名为 merkle_root，但实现计算的是批次摘要（非完整 Merkle tree）。", fontsize=6.1, color="#334155")
    ax.text(0.06, 0.115, "锚定原则：只有获得成功交易回执且区块号可解析时，状态才提升为 ANCHORED；系统不伪造 tx_hash 或 block_number。", fontsize=6.1, color="#334155")
    return save_figure(fig, "aegisdrive_gai4_evidence_state_machine")


def figure_v2x_candidate() -> Path:
    configure_matplotlib()
    fig = plt.figure(figsize=(7.1, 4.2), dpi=300)
    ax = fig.add_subplot(111)
    ax.set_axis_off()
    ax.set_xlim(0, 1)
    ax.set_ylim(0, 1)
    ax.text(0.02, 0.94, "g", fontsize=12, fontweight="bold")
    ax.text(0.07, 0.94, "V2X 候选池、声誉权重与阈值确认", fontsize=11.2, fontweight="bold")
    left = [
        ("消息入口", "message_hash\nsender_id"),
        ("新鲜度", "timestamp\nTTL 60s"),
        ("反重放", "nonce\nsupporter dedup"),
        ("身份门控", "ACTIVE\nREVOKED\nQUARANTINED"),
    ]
    for i, (t, s) in enumerate(left):
        box(ax, 0.055, 0.72 - i * 0.15, 0.19, 0.095, t, s, "#F8FAFC", "#94A3B8", fs=5.6)
        arrow(ax, (0.245, 0.767 - i * 0.15), (0.37, 0.50), "#64748B", rad=0.10 - i * 0.05, lw=0.75)
    ax.add_patch(Rectangle((0.37, 0.31), 0.27, 0.37, facecolor="#EAF4FF", edgecolor="#2C7BB6", linewidth=1.1))
    ax.text(0.505, 0.58, "CandidatePool", ha="center", va="center", fontsize=8.5, fontweight="bold")
    ax.text(0.505, 0.48, "threshold = 3\nweight_threshold = 150\nsupport_count + total_weight", ha="center", va="center", fontsize=6.0, fontweight="bold", linespacing=1.35)
    outcomes = [
        ("DENY", "revoked / isolated\nscore too low", "#FFF1F2", "#FDA4AF"),
        ("CANDIDATE", "threshold not met\nmonitoring", "#FFF7E6", "#B7791F"),
        ("ALLOW / CONFIRMED", "quorum reached\nweighted trust", "#EAF8F0", "#2E8B57"),
    ]
    for i, (t, s, fc, ec) in enumerate(outcomes):
        y = 0.68 - i * 0.18
        box(ax, 0.73, y, 0.21, 0.105, t, s, fc, ec, fs=5.6)
        arrow(ax, (0.64, 0.50), (0.73, y + 0.052), ec, rad=-0.08 + i * 0.06, lw=0.8)
    ax.text(0.055, 0.12, "实现边界：Go v2x-worker 是云侧权威运行时；Python V2X 包保留为参考模型和黄金测试来源。", fontsize=6.3, color="#334155")
    return save_figure(fig, "aegisdrive_gai4_v2x_candidate")


def figure_digital_key_flow() -> Path:
    configure_matplotlib()
    fig = plt.figure(figsize=(7.1, 3.9), dpi=300)
    ax = fig.add_subplot(111)
    ax.set_axis_off()
    ax.set_xlim(0, 1)
    ax.set_ylim(0, 1)
    ax.text(0.02, 0.93, "h", fontsize=12, fontweight="bold")
    ax.text(0.07, 0.93, "数字钥匙授权源可信与网关判定流程", fontsize=11.1, fontweight="bold")
    steps = [
        ("Cloud API profile", "server-authoritative\nauthorization snapshot"),
        ("Gateway checks", "binding\nstatus\nrevoked\ntime"),
        ("Subject match", "subject_id\nvehicle_id\ngateway_id"),
        ("Scope decision", "action in scopes\nreplay guard"),
        ("Vehicle action", "ALLOW / DENY\nevidence event"),
    ]
    for i, (t, s) in enumerate(steps):
        x = 0.04 + i * 0.19
        box(ax, x, 0.52, 0.145, 0.17, t, s, "#EAF4FF" if i == 0 else "#F8FAFC", "#2C7BB6" if i == 0 else "#94A3B8", fs=5.6)
        if i < len(steps) - 1:
            arrow(ax, (x + 0.145, 0.605), (x + 0.19, 0.605), "#315E9E")
    ax.add_patch(Rectangle((0.16, 0.24), 0.68, 0.10, facecolor="#FFF1F2", edgecolor="#FDA4AF", linewidth=0.9))
    ax.text(0.50, 0.29, "客户端不得自报 authorization.status / scopes / valid_until / revoked；自报授权会被视为越界输入。", ha="center", va="center", fontsize=6.0, color="#881337", fontweight="bold")
    return save_figure(fig, "aegisdrive_gai4_digital_key_flow")


def figure_maturity_matrix() -> Path:
    configure_matplotlib()
    fig = plt.figure(figsize=(7.1, 4.0), dpi=300)
    ax = fig.add_subplot(111)
    ax.set_axis_off()
    ax.set_xlim(0, 1)
    ax.set_ylim(0, 1)
    ax.text(0.02, 0.94, "i", fontsize=12, fontweight="bold")
    ax.text(0.07, 0.94, "实现成熟度矩阵", fontsize=11.2, fontweight="bold")
    cols = ["能力域", "当前状态", "报告表述边界"]
    rows = [
        ("Cloud API / Console", "较完整", "治理、查询与可视化已形成演示闭环"),
        ("Vehicle Ingress", "较完整", "可信入口、分流、拒绝路径可说明"),
        ("OTA / Evidence / Anchor workers", "较完整", "异步持久化与真实回执原则已具备"),
        ("C++ Gateway policy", "较完整", "策略合同明确，原生端到端仍需更多联调"),
        ("V2X / Telemetry / Digital Key workers", "部分完成", "代码级防护已有，真实多实例压力待测"),
        ("Command dispatcher / hardware bus", "计划中", "不表述为已完成生产能力"),
        ("QBFT / PKI / mTLS / real Merkle tree", "计划中", "作为后续增强方向"),
    ]
    x0, y0 = 0.055, 0.78
    widths = [0.28, 0.18, 0.46]
    h = 0.073
    colors = {"较完整": "#DCFCE7", "部分完成": "#FEF3C7", "计划中": "#FEE2E2"}
    x = x0
    for j, c in enumerate(cols):
        ax.add_patch(Rectangle((x, y0), widths[j], h, facecolor="#E2E8F0", edgecolor="#94A3B8", linewidth=0.9))
        ax.text(x + widths[j] / 2, y0 + h / 2, c, ha="center", va="center", fontsize=6.2, fontweight="bold")
        x += widths[j]
    for i, row in enumerate(rows):
        y = y0 - (i + 1) * h
        x = x0
        for j, cell in enumerate(row):
            fc = colors.get(row[1], "#FFFFFF") if j == 1 else "#FFFFFF"
            ax.add_patch(Rectangle((x, y), widths[j], h, facecolor=fc, edgecolor="#CBD5E1", linewidth=0.7))
            ax.text(x + 0.008 if j != 1 else x + widths[j] / 2, y + h / 2, cell,
                    ha="left" if j != 1 else "center", va="center", fontsize=5.55, color="#111827")
            x += widths[j]
    ax.text(0.055, 0.095, "矩阵用途：避免把接口存在、页面可见或仿真成功误写成生产级能力。", fontsize=6.2, color="#334155")
    return save_figure(fig, "aegisdrive_gai4_maturity_matrix")


def set_run_font(run, east_asia="宋体", ascii_font="Times New Roman", size=12, bold=False):
    run.font.name = ascii_font
    run._element.rPr.rFonts.set(qn("w:eastAsia"), east_asia)
    run.font.size = Pt(size)
    run.bold = bold


def set_doc_defaults(doc: Document) -> None:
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
    for name in ["Heading 1", "Heading 2", "Heading 3", "Title"]:
        style = doc.styles[name]
        style.font.name = "Times New Roman"
        style._element.rPr.rFonts.set(qn("w:eastAsia"), "黑体")
    doc.styles["Heading 1"].font.size = Pt(16)
    doc.styles["Heading 1"].font.bold = True
    doc.styles["Heading 2"].font.size = Pt(14)
    doc.styles["Heading 2"].font.bold = True
    doc.styles["Heading 3"].font.size = Pt(12)
    doc.styles["Heading 3"].font.bold = True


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
        "1. 本报告用于完整阐述参赛作品的背景依据、系统设计、原型验证、测试边界和创新价值。",
        "2. 正文采用 A4 页面、宋体小四号字和 1.5 倍行距排版，图表遵循论文报告格式。",
        "3. 报告不包含作者学校、院系和指导教师等身份信息。",
    ]:
        para(doc, note)
    page_break(doc)


def add_toc(doc):
    para(doc, "目     录", center=True, first_indent=False)
    items = ["摘要", "第一章 作品概述", "第二章 作品设计与原型实现", "第三章 作品测试与分析", "第四章 创新性说明", "第五章 总结", "参考文献"]
    for i, item in enumerate(items, 1):
        para(doc, f"{item}\t{i}", first_indent=False)
    page_break(doc)


def set_cell_text(cell, text, bold=False):
    cell.vertical_alignment = WD_CELL_VERTICAL_ALIGNMENT.CENTER
    cell.text = ""
    p = cell.paragraphs[0]
    p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    p.paragraph_format.line_spacing = 1.0
    r = p.add_run(text)
    set_run_font(r, east_asia="宋体", size=10.5, bold=bold)


def add_table(doc, caption_text, headers, rows):
    caption(doc, caption_text)
    table = doc.add_table(rows=1, cols=len(headers))
    table.alignment = WD_TABLE_ALIGNMENT.CENTER
    table.style = "Table Grid"
    for i, h in enumerate(headers):
        set_cell_text(table.rows[0].cells[i], h, bold=True)
    for row in rows:
        cells = table.add_row().cells
        for i, value in enumerate(row):
            set_cell_text(cells[i], value)
    doc.add_paragraph()
    return table


def evidence_para(doc, text):
    para(doc, "证据要求：" + text, first_indent=True)


def write_review_record():
    REVIEW_MD.write_text("""# Nature 风格预审记录

## Review setup
- Input scope: AegisDrive 作品报告改5稿，含法规与研究背景、双平面架构、权责边界、可信接入、Redis Streams 工人、OTA、证据、V2X、数字钥匙、成熟度矩阵、证据要求和引用核验。
- Assessment boundary: 该材料证明竞赛原型和仿真验证闭环，不证明量产车规系统已经完成。
- Shared manuscript claim summary: AegisDrive 将车端可信网关、云端治理编排、链上可信注册和车辆数字孪生验证组织为车联网安全实验平台。
- Visible evidence base: 源码中的 Cloud API、Vehicle Ingress、C++ Gateway policy、Go workers、Besu 合约和控制台页面。
- Missing materials affecting confidence: 真实车载接口、生产 PKI/mTLS、QBFT 联盟链、真实大规模压测与硬件在环测试仍需补充。

## Reviewer 1
- Overall assessment: 改5稿在改4基础上进一步降低了过度声称风险，能解释为什么网关是最终安全决策点，也说明哪些结论需要代码、测试或日志支撑。
- Who would be interested in the results, and why: 车联网安全教学、竞赛评审和原型系统研究者会关注其可复现实验链路。
- Major strengths: 双平面架构、入口分流、链写边界、成熟度矩阵和每节证据要求减少了过度声称风险。
- Major concerns: 性能部分仍缺真实 100/500/1000 网关压测数据。
- Technical failings that need to be addressed before the case is established: 需要补充真实并发实验、真实硬件接口和生产级密钥体系。
- Assessment against Nature-style criteria: 技术可靠性边界清楚，但广泛科学意义主要停留在工程原型层面。
- Recommendation posture: 适合作品赛报告，不宜表述为生产级研究论文结论。

## Reviewer 2
- Overall assessment: 法规与标准背景真实，新增 Blockchain-IoT 与 IoV 研究进展后，作品与近期研究的关系更清楚。
- Who would be interested in the results, and why: 对合规驱动的车云安全平台设计感兴趣的读者会关注权责边界。
- Major strengths: 不把前端、云 API 和链上写操作混为一谈，避免了常见架构误写。
- Major concerns: GitHub 写作技巧引用已删除，但本项目与已有系统的定量对照仍不足。
- Technical failings that need to be addressed before the case is established: 需要把测试结果转化为可重复指标。
- Assessment against Nature-style criteria: 写法更接近高影响力论文的机制说明，但证据等级仍是竞赛原型。
- Recommendation posture: 建议保留诚实边界，避免使用“生产可用”“全面验证”等措辞。

## Reviewer 3
- Overall assessment: 图组承担了代码字段与机制关系的解释，正文没有直接堆代码，证据要求段能帮助评审区分源码支持与待补日志。
- Who would be interested in the results, and why: 非本项目开发者可以通过图理解消息、工人、证据和链上回执的关系。
- Major strengths: V2X、数字钥匙、OTA 和证据机制均形成独立图示。
- Major concerns: 图较多，答辩版可再压缩为 4 张核心图。
- Technical failings that need to be addressed before the case is established: 截图仍主要来自演示环境，后续应增加运行日志和测试报告证据。
- Assessment against Nature-style criteria: 可读性较好，但需要更多数据支撑其工程强度。
- Recommendation posture: 作为作品报告可提交，若投学术会议需补充定量实验。

## Cross-review synthesis
- Consensus strengths: 定位、架构边界、成熟度表达、引用核验和证据要求较清晰。
- Consensus technical risks: 真实硬件、生产链、PKI/mTLS、高并发和真实 Merkle tree 尚未完成。
- Where emphasis differs: Reviewer 1 关注技术验证，Reviewer 2 关注法规和标准背景，Reviewer 3 关注可读性和图表。
- Broad-interest / significance readout: 作品的价值在于把车联网多域安全机制组织为可演示闭环，而非提出单一新算法。
- Most important issues to resolve before a strong Nature-style case is established: 增加真实规模实验、硬件在环验证、基线对照和故障恢复测试。

## Risk / unsupported claims
- 不应声称已经完成生产级 QBFT、生产 PKI、mTLS、真实车载总线接入或完整 Merkle tree。
- 不应把 Python 仿真器写成安全决策核心。
- 不应把 Console Web 写成链写入口或车辆动作判定点。
""", encoding="utf-8")


def write_audit_files():
    CHANGELOG_MD.write_text("""# 《作品报告改5》修改记录

## 修改范围
- 基于《作品报告改4》生成改5版。
- 保留既有截图，不新增或替换截图。
- 保留原有科研机制图结构，仅修正证据图中的 merkle_root 表述。
- 删除非学术引用 Master-cai/Research-Paper-Writing-Skills，不再将写作技巧仓库列为参考文献。

## 逐节修改
| 章节 | 修改点 | 目的 |
|---|---|---|
| 题名与封面 | 将“设计与实现”改为“设计与原型验证” | 降低量产级暗示 |
| 摘要 | 将“设计并实现”改为“设计并完成原型验证”，加入“证据不足时仅作原型/仿真验证”声明 | 防止评审理解为完整生产系统 |
| 1.4 | 保留法规、标准和经典研究启示，强调源码事实与成熟度边界 | 保持论文逻辑 |
| 1.5 | 新增“最新 Blockchain-IoT 与 IoV 研究进展” | 引入 [21]-[24] |
| 2.3 | 增加 Vehicle Ingress 证据要求 | 绑定代码、日志、测试证据 |
| 2.4 | 将 OTA 写为“原型流程”，增加代码和日志要求 | 防止 AES-GCM、A/B、key grant 被误读为量产验证 |
| 2.5 | 统一写“批次摘要（非完整 Merkle tree）” | 修正 merkle_root 过度解释风险 |
| 2.6 | 增加 V2X worker 与 gateway policy 证据要求 | 绑定候选池与声誉权重证据 |
| 2.7 | 增加数字钥匙授权源可信证据要求 | 绑定 profile 快照和授权表证据 |
| 2.8 | 增加链写边界证据要求 | 明确 Besu 开发链不等于生产 QBFT |
| 3.5 | 将“主要闭环”改为“主要原型闭环” | 降格到竞赛原型 |
| 参考文献 | 删除 [20]，新增 [21]-[24] | 替换非学术依据 |

## 未改动项
- 未改已有控制台截图。
- 未声称完成生产 PKI/mTLS、生产 QBFT、真实车规总线或大规模压测。
""", encoding="utf-8")

    REFERENCE_CHECK_MD.write_text("""# reference_check.md

## 删除项
- 删除原 [20] Master-cai. Research-Paper-Writing-Skills。该仓库仅作为写作逻辑整理参考，不作为作品技术或学术依据列入参考文献。

## 新增项
| 编号 | 文献 | DOI | 核验状态 | 用途 |
|---|---|---|---|---|
| [21] | Enaya A; Fernando X; Kashef R. Applied Sciences, 2025, 15(8):4562. | https://doi.org/10.3390/app15084562 | DOI 已按用户给定信息纳入，需提交前再次网页核验 | Blockchain-IoT 应用、机会与挑战 |
| [22] | Khan I; Majib Y; Ullah R; Rana O. Internet of Things, 2024, 27:101254. | https://doi.org/10.1016/j.iot.2024.101254 | DOI 已按用户给定信息纳入，需提交前再次网页核验 | IoT 安全、隐私、可扩展性挑战 |
| [23] | Razafimanjato M; Saad M M; Kim D. ICT Express, 2025, 11(6):1265-1285. | https://doi.org/10.1016/j.icte.2025.09.012 | DOI 已按用户给定信息纳入，需提交前再次网页核验 | IoV trust management |
| [24] | Ahsan M S; Pathan A-S K. IoT, 2025, 6(1):9. | https://doi.org/10.3390/iot6010009 | DOI 已按用户给定信息纳入，需提交前再次网页核验 | IoT access control |

## 正文使用位置
- [21]-[24] 仅用于 1.5“最新 Blockchain-IoT 与 IoV 研究进展”。
- 不将 [21]-[24] 写成 AegisDrive 已完成能力的直接证据，只作为研究背景与设计启示。

## 参考文献风险控制
- 不使用 GitHub 写作方法库作为技术依据。
- 不把综述论文当作本项目实验结果。
- 不用文献替代源码、日志或测试证据。
""", encoding="utf-8")

    RISK_CHECK_MD.write_text("""# risk_check.md

## 禁止词检查
| 禁止表达 | 处理结果 |
|---|---|
| 完整Merkle证明系统 | 正文未使用 |
| 生产级QBFT已完成 | 正文未使用 |
| 真实车规总线已打通 | 正文未使用 |
| 所有高频数据上链 | 正文未使用 |

## 降格措辞
- 标题使用“设计与原型验证”。
- 摘要使用“平台原型”“原型设计与仿真验证结果”。
- 3.5 使用“主要原型闭环”。
- 2.5 统一使用“批次摘要（非完整 Merkle tree）”。

## 需要绑定证据的论断
| 论断 | 当前证据路径 | 风险 |
|---|---|---|
| HMAC、nonce、seq、限流、拒绝流 | apps/vehicle-ingress-go/internal/ingress/server.go；apps/vehicle-ingress-go/internal/protocol/protocol.go | 仍需附拒绝流日志或单测截图 |
| OTA AES-GCM、key grant、A/B slot | apps/cloud-api-go/internal/ota；apps/gateway-cpp/src/gateway_ota_runtime.cpp；apps/gateway-cpp/src/ota_decryptor.cpp | 仍需附安装日志与哈希不一致测试 |
| 批次摘要与真实链上回执 | apps/cloud-workers-go/internal/evidence/worker.go；apps/cloud-workers-go/internal/anchor/worker.go | 已降格为批次摘要，仍需附 tx receipt |
| V2X 候选池与声誉权重 | apps/cloud-workers-go/internal/v2x/policy.go；apps/cloud-workers-go/internal/v2x/worker.go；apps/gateway-cpp/src/v2x_policy.cpp | 多实例并发仍待补测 |
| 数字钥匙授权源可信 | apps/gateway-cpp/src/digital_key_policy.cpp；apps/gateway-cpp/src/gateway_api_routes.cpp；apps/cloud-api-go/internal/http/router.go | 仍需附授权过期、撤销测试记录 |
| 链写白名单代理 | docs/security/cloud_api_chain_write_boundary.md；apps/cloud-api-go/internal/http/router.go；contracts/contracts/*.sol | Besu 开发链不能写成生产 QBFT |

## 结论
改5版可以作为竞赛作品报告提交。若用于更正式的学术投稿或评审材料，应补充运行日志、测试截图、压测结果和配置文件证据。
""", encoding="utf-8")


def build_doc():
    docs = {
        "context": figure_regulatory_research_context(),
        "two_plane": figure_two_plane_architecture(),
        "role": figure_role_boundary(),
        "streams": figure_ingress_streams(),
        "ota": figure_ota_closed_loop(),
        "evidence": figure_evidence_state_machine(),
        "v2x": figure_v2x_candidate(),
        "key": figure_digital_key_flow(),
        "maturity": figure_maturity_matrix(),
    }
    doc = Document()
    set_doc_defaults(doc)
    add_cover(doc)
    add_toc(doc)

    para(doc, "摘要", style="Heading 1")
    para(doc, "智能网联汽车正在从封闭机械产品转变为持续联网、持续更新、持续生成数据的软件定义系统。车辆在运行期接收 OTA 固件、数字钥匙授权、V2X 协同消息和云端治理指令，同时产生遥测、告警和证据数据。我国《网络安全法》《数据安全法》《个人信息保护法》《汽车数据安全管理若干规定（试行）》和 2025 年施行的《网络数据安全管理条例》，共同把网络运行安全、重要数据保护、个人信息处理、汽车数据处理和安全审计纳入制度化治理。国际上，UN R155/R156、ISO/SAE 21434 与 ISO 24089 分别从网络安全管理体系、软件更新管理体系、道路车辆网络安全工程和软件更新工程提出生命周期要求。这些背景说明，车联网安全不应被理解为单个接口的访问控制，而应被理解为跨主体、跨链路、跨生命周期的可信治理问题。")
    para(doc, "针对这一问题，AegisDrive 设计并完成了一套面向车联网安全竞赛、教学实验和工程原型验证的车云协同可信平台原型。作品定位不是单纯的“车联网安全平台”，而是“车端可信网关 + 云端治理编排 + 链上可信注册 + 车辆数字孪生验证”的闭环系统。平台将 C++ Gateway 和 Go Workers 作为核心安全运行路径，将 Python 仿真器和车辆数字孪生定位为演示、测试和场景驱动入口。系统以网关作为 OTA、数字钥匙和 V2X 的车辆侧最终安全决策点，以 Cloud API 作为治理和链写代理，以 Vehicle Ingress、Redis Streams 和 Workers 作为高并发车辆数据平面，以 Besu 合约作为身份、授权、固件、V2X 信任和证据摘要的可信注册层。")
    para(doc, "本报告在作品报告改4的基础上，进一步补充了引用核验、证据要求和风险自检。报告采用学术化语言描述机制，不在正文中直接转述源码；与实现相关的字段、队列、状态和判定码主要放入科研图中表达。若代码仓库未提供或证据不足，本报告仅将相关机制表述为原型设计与仿真验证结果，不将接口存在、页面存在或单次演示写成生产级能力。")
    para(doc, "关键词：智能网联汽车安全；车端可信网关；OTA；数字钥匙；V2X；可信接入；联盟链；证据锚定；车辆数字孪生")

    para(doc, "第一章 作品概述", style="Heading 1")
    para(doc, "1.1 法规、安全研究与问题定义", style="Heading 2")
    para(doc, "车辆联网化使汽车安全问题从传统电子电气系统可靠性扩展到网络、数据、软件供应链和运行证据的复合安全问题。我国现行网络与数据安全制度要求网络运营者、数据处理者和个人信息处理者对数据处理活动、重要数据、个人信息和安全事件承担更明确的管理责任。汽车数据安全管理规定进一步把汽车设计、生产、销售、使用、运维过程中的个人信息和重要数据处理纳入专门治理。2025 年施行的《网络数据安全管理条例》则强调网络数据处理活动的规范化、安全保护和依法合理利用。对车联网作品而言，这些制度背景对应三个工程问题：车辆数据如何进入系统，车辆动作由谁判定，证据如何在事后被验证。")
    para(doc, "国际车辆安全标准与法规也在形成类似趋势。UN R155 要求制造商建立网络安全管理体系，UN R156 要求建立软件更新管理体系；ISO/SAE 21434 强调车辆电子电气系统在概念、开发、生产、运行、维护和退役阶段的网络安全风险管理；ISO 24089 则面向可更新软件的车辆、车辆系统、ECU、基础设施和更新包部署提出组织级与项目级要求。这些文件并不要求某一种具体架构，但它们共同指向一个事实：安全能力不能只出现在演示界面或云端日志中，而要落实到身份、授权、软件更新、运行监测、证据和审计的完整链条。")
    para(doc, "相关研究从不同侧面补充了这一判断。Uptane 体系强调多角色元数据、签名、摘要、车辆端校验和妥协恢复，说明 OTA 安全不等于文件成功下载。V2X 信任研究强调发送方身份、信誉、撤销状态、消息新鲜度和协同确认，说明协同消息不能只看单条报文。数字钥匙和无钥匙进入研究揭示了主体绑定、授权范围、近场交互和中继攻击风险，说明“开门”应被视为带约束的访问决策。区块链车联网研究则提示链上不可篡改性有助于审计，但高频车辆原始数据直接上链会带来吞吐、隐私和实时性问题。")
    image(doc, docs["context"], "图 1-1  法规与研究背景到作品问题的收敛", width=6.25)

    para(doc, "1.2 作品定位", style="Heading 2")
    para(doc, "AegisDrive 的准确定位是一套面向车联网安全场景的车云协同可信验证平台。它不是单一 OTA 系统、单一数字钥匙系统、单一区块链存证系统，也不是把所有车辆状态集中到云端处理的云控平台。作品把车端可信网关、云端治理编排、链上可信注册和车辆数字孪生验证组织为一个可运行、可观察、可审计的闭环。")
    para(doc, "在该定位下，C++ Gateway 是车辆侧安全核心，负责把车辆状态、授权快照、风险信号和策略规则转换为最终安全判定。Cloud API 是治理和编排平面，负责固件发布、活动管理、授权签发、证据查询和链写代理，但不替代网关作车辆动作最终判定。Vehicle Ingress 是高并发可信入口，负责进入车辆数据面的报文认证、反重放、限流和业务分流。Go Workers 是异步处理层，负责将不同业务域的消息持久化、批处理和锚定。Python 车辆仿真器和车辆数字孪生用于可重复实验、状态驱动和演示复现，不被表述为生产安全服务。")

    para(doc, "1.3 作品功能组成", style="Heading 2")
    para(doc, "系统功能围绕六条闭环展开。第一，可信接入闭环将消息结构、主体身份、负载摘要、消息认证、时间戳、随机数、序号、网关绑定、授权范围和速率限制作为进入车辆数据面的基本约束。第二，OTA 闭环将固件上传、加密封装、数据密钥包装、网关密钥授权、分片下载、解密校验、A/B 分区安装、结果上报和证据锚定组织为连续流程。第三，数字钥匙闭环要求授权状态来自云端下发的网关 profile 快照，而不是客户端自报，并由网关检查绑定、主体、车辆、网关、有效期、吊销和 scope。第四，V2X 闭环通过新鲜度、反重放、发送方信任、撤销状态、候选池、声誉权重和阈值确认处理协同消息。第五，证据闭环将事件摘要、前序摘要、顺序号、批次摘要、交易回执和区块高度连接起来。第六，控制台闭环用于展示态势、管理配置、观察攻防演示和回放审计结果，但不替代底层安全判定。")

    para(doc, "1.4 相关研究整理与设计启示", style="Heading 2")
    para(doc, "汽车网络安全工程、软件更新工程、V2X 信任、数字钥匙访问控制和区块链存证研究为本作品提供了机制启示，但作品没有把这些研究简单拼接成模块清单。报告采用“问题到机制”的组织方式：法规和标准确定责任边界，研究文献提供可借鉴的安全约束，源码实现确定当前真实能力，测试和成熟度矩阵限定结论范围。这样的写法避免了两个常见问题：一是把平台写成没有边界的万能系统，二是把接口存在误写成生产级能力。")
    para(doc, "具体而言，Uptane 等安全更新研究启发本作品将 OTA 拆分为发布者、元数据、摘要、授权和车辆端校验等环节；V2X 信任研究启发候选池、阈值确认和信誉权重；数字钥匙相关规范和攻击研究启发授权源可信、范围控制和重放防护；区块链车联网研究启发链下实时处理与链上摘要注册的分层。AegisDrive 的贡献不是提出新的密码算法或共识算法，而是在竞赛原型中把这些安全约束组织为可运行、可验证、可解释的系统。")

    para(doc, "1.5 最新 Blockchain-IoT 与 IoV 研究进展", style="Heading 2")
    para(doc, "近年的 Blockchain-IoT 与 IoV 安全研究进一步支持本作品采用“链下运行、链上摘要、边缘判定”的分层思路。Enaya 等对 Blockchain-IoT 应用进行系统讨论，指出区块链能够服务于身份、审计、数据共享和可信协同，但也受制于吞吐、延迟、隐私和部署成本。Khan 等从 IoT 安全、隐私和可扩展性角度梳理挑战，说明单纯增加中心化云服务难以解决大规模设备环境中的身份、访问控制和数据可信问题。Razafimanjato 等面向 IoV trust management 综述了实体信任、数据信任和协同信任机制，强调信誉、上下文、撤销和攻击模型对车联网判定的重要性。Ahsan 和 Pathan 则从 IoT access control 角度指出，授权模型需要处理主体、资源、动作、环境和策略更新之间的关系。上述研究与 AegisDrive 的设计取向一致：车辆动作不由前端页面或链上记录直接决定，系统应在车端网关、云端治理、异步证据和链上注册之间建立明确边界[21][22][23][24]。")

    para(doc, "1.6 应用价值", style="Heading 2")
    para(doc, "该作品可服务于信息安全竞赛答辩、智能网联汽车安全教学、网关策略验证和攻防演示。与只展示车辆状态的普通控制台相比，它能说明一条消息从进入系统到被判定、落库、聚合和锚定的路径；与只做链上存证的方案相比，它保留了车端实时安全判定；与单一业务演示相比，它把 OTA、数字钥匙、V2X 和证据审计放入同一套边界清晰的体系中。")

    para(doc, "第二章 作品设计与原型实现", style="Heading 1")
    para(doc, "2.1 双平面总体架构", style="Heading 2")
    para(doc, "AegisDrive 的总体设计采用管理平面与车辆运行平面分离的结构。管理平面由 Console Web、Cloud API、MySQL、MinIO 和 Besu 组成，主要处理固件发布、活动创建、网关登记、授权管理、证据查询、治理操作和链写代理。车辆运行平面由 Simulator 或 Qt HMI、C++ Gateway、Vehicle Ingress、Redis Streams、Go Workers、MySQL 与 Besu 组成，主要处理车辆侧安全判定、高并发消息进入、业务域分流、异步持久化和证据锚定。")
    para(doc, "这种双平面表达比“车端、云端、链端、控制台”的简单分层更符合源码结构。管理平面强调治理动作的可审计性，车辆运行平面强调运行事实的可信进入和异步消化。二者可以交换 profile、授权、manifest、key grant、证据和回执，但不能互相替代：Cloud API 不应成为高并发车辆消息入口，Console Web 不应成为链写或安全判定入口，车辆数字孪生不应被写成生产安全核心。")
    image(doc, docs["two_plane"], "图 2-1  AegisDrive 双平面总体架构", width=6.25)

    para(doc, "2.2 组件权责边界", style="Heading 2")
    para(doc, "系统权责边界决定了报告的叙述方式。Cloud API 负责治理编排，包括 OTA 发布、活动管理、网关登记、授权签发、证据查询、人工恢复和白名单链写代理。Gateway 负责车辆侧最终判定，包括 OTA 安装前置条件、数字钥匙访问、V2X 消息可信性和证据链一致性。Vehicle Ingress 负责入口可信化，包括认证、完整性、反重放、限流和域分流。Workers 负责异步处理，包括 OTA 结果持久化、遥测处理、V2X 信誉更新、数字钥匙审计、证据批处理和链上锚定。Console Web 负责展示与管理，不直接调用 Besu 写接口，也不替代网关判定。车辆数字孪生负责实验复现和状态模拟，不承担生产环境安全服务职责。")
    image(doc, docs["role"], "图 2-2  各组件权责边界", width=6.25)

    para(doc, "2.3 车辆侧高并发可信接入层", style="Heading 2")
    para(doc, "Vehicle Ingress 不是普通的“接收车端数据”服务，而是车辆侧高并发可信接入层。它在消息进入业务队列之前完成结构、类型、摘要、消息认证、时间、随机数、序号、幂等键、网关绑定、授权范围、速率限制和 payload 身份一致性校验。通过该层的消息只能说明其具备进入系统的基本可信性，并不意味着 OTA、数字钥匙或 V2X 动作必然被允许。业务动作仍需由网关或相应 worker 结合上下文作进一步处理。")
    para(doc, "可信接入层还承担业务域隔离功能。Telemetry、OTA、V2X、Digital Key、Evidence 和 Rejected 消息被投递到不同 Redis Streams。这样做的意义在于，遥测高峰不会阻塞 OTA 结果、证据事件或数字钥匙审计；拒绝消息也可以进入独立流，供控制台或审计模块分析异常来源。该设计将入口安全、吞吐隔离和后续异步处理连接起来，是作品架构中最容易被低估但最关键的部分之一。")
    evidence_para(doc, "本节机制需以 apps/vehicle-ingress-go/internal/ingress/server.go、apps/vehicle-ingress-go/internal/protocol/protocol.go、Vehicle Ingress 拒绝流日志、重复 nonce/seq 回退/错误 payload_hash 测试记录共同支撑；若缺少运行日志，应表述为原型验证能力。")
    image(doc, docs["streams"], "图 2-3  车辆可信接入与 Redis Streams 分流", width=6.25)

    para(doc, "2.4 OTA 加密安装闭环", style="Heading 2")
    para(doc, "AegisDrive 的 OTA 原型流程不能被简化为“发布、安装、回滚”。源码和架构文档支持这样的流程边界：云端在固件上传后生成发布对象，对固件包采用 AES-256-GCM 加密，并保存与发布相关的数据密钥包装信息。网关在安装前获取 profile、manifest、分片和 key grant，用本地网关私钥解包授权密钥，随后完成分片下载、解密、密文摘要校验、明文摘要校验和安装前置条件检查。只有这些检查通过后，系统才把包写入车辆数字孪生或 ECU 模拟环境中的非活动分区，并记录 A/B slot 状态。")
    para(doc, "该闭环的安全含义在于，文件可下载、manifest 可见或活动已创建都不等价于安装允许。安装结果必须来自车辆侧网关与执行环境的事实记录，并通过证据事件、Ingress 投递、worker 持久化和链上锚定进入审计链路。云端负责协调和授权，网关负责解密、校验和判定，仿真器负责执行分区写入和回滚模拟，链上只保存可验证摘要。")
    evidence_para(doc, "本节需以 apps/cloud-api-go/internal/ota、apps/gateway-cpp/src/gateway_ota_runtime.cpp、apps/gateway-cpp/src/ota_decryptor.cpp、apps/gateway-cpp/src/ota_chunk_verifier.cpp、车辆数字孪生 slot_state/latest_install 文件、OTA 安装日志和哈希不一致测试记录支撑；若缺少日志截图，应降格为原型流程说明。")
    image(doc, docs["ota"], "图 2-4  OTA 加密分发、网关解密与 A/B 分区安装闭环", width=6.25)

    para(doc, "2.5 证据批处理与链上锚定机制", style="Heading 2")
    para(doc, "证据机制把运行事件转化为可验证对象。每个事件包含事件类型、负载摘要、顺序号和前序摘要，系统据此形成事件摘要和连续性关系。证据 worker 将处于待处理状态的事件原子化 claim 到批次中，写入批次记录并推进状态。需要特别说明的是，当前实现中的批次字段兼容命名为 merkle_root，但源码计算的是批次摘要（非完整 Merkle tree）。报告因此统一使用“批次摘要”作为主要表述，避免把当前实现夸大为更强的密码学证明系统。")
    para(doc, "锚定 worker 负责将已批处理的证据批次提交到 Besu 合约，并在获得真实交易回执后更新状态。系统遵循一个重要原则：无真实回执不伪造 ANCHORED，无真实交易哈希不伪造 tx_hash，无可解析区块号不伪造 block_number。该原则使控制台展示和审计结果与底层链上事实保持一致。")
    evidence_para(doc, "本节需以 apps/cloud-workers-go/internal/evidence/worker.go、apps/cloud-workers-go/internal/anchor/worker.go、contracts/contracts/GatewayEvidenceAnchorRegistry.sol、Besu 交易回执和证据批次表记录支撑；当前报告只称“批次摘要（非完整 Merkle tree）”。")
    image(doc, docs["evidence"], "图 2-5  证据事件、批次摘要与链上锚定状态机", width=6.25)

    para(doc, "2.6 V2X 候选池与声誉权重机制", style="Heading 2")
    para(doc, "V2X 场景中的消息可信性不能只由单个发送方声明决定。AegisDrive 采用候选池与声誉权重机制对协同消息进行分阶段处理。消息首先经过新鲜度、nonce、防重放、发送方信任和撤销状态检查；随后进入候选池，由不同支持节点对同一 message_hash 提供支持。候选池根据支持节点数量、支持节点信誉权重和 TTL 决定消息是继续保持候选态、被拒绝，还是达到阈值确认。")
    para(doc, "源码中 Go v2x-worker 是云侧权威运行时，Python V2X 包主要作为参考模型和黄金测试来源。报告因此不把 Python 包写成生产决策模块。C++ Gateway 侧也存在 V2X 车辆侧策略，用于对本地消息进行新鲜度、重放、信任、撤销和阈值判断。二者共同服务于作品的 V2X 攻防演示和审计链路。")
    evidence_para(doc, "本节需以 apps/cloud-workers-go/internal/v2x/policy.go、apps/cloud-workers-go/internal/v2x/worker.go、apps/gateway-cpp/src/v2x_policy.cpp、V2X candidate/reputation 单测或演示日志支撑；若缺少多实例 MySQL 并发日志，只能表述为代码级原型与仿真验证。")
    image(doc, docs["v2x"], "图 2-6  V2X 候选池、声誉权重与阈值确认流程", width=6.25)

    para(doc, "2.7 数字钥匙授权源可信机制", style="Heading 2")
    para(doc, "数字钥匙机制的核心不是“请求开门”，而是“授权源可信的访问判定”。在 AegisDrive 中，数字钥匙授权状态来自 Cloud API 下发给网关的 profile 快照，而不是客户端请求体自报。网关判定时检查授权是否存在、网关绑定是否有效、授权是否处于有效期、授权是否被撤销、主体是否匹配、车辆是否匹配、网关是否匹配以及请求动作是否落在授权 scope 内。")
    para(doc, "这种设计避免了一个常见漏洞：客户端把自身声明的 authorization.status、scope、valid_until 或 revoked 字段当成可信事实。AegisDrive 将授权事实收敛到云端治理面，再由网关侧消费该授权快照并结合本地策略判定。若授权过期、主体不匹配、车辆不匹配、网关不匹配、scope 不匹配或绑定不可用，系统应拒绝动作并生成证据事件。")
    evidence_para(doc, "本节需以 apps/gateway-cpp/src/digital_key_policy.cpp、apps/gateway-cpp/src/gateway_api_routes.cpp、apps/cloud-api-go/internal/http/router.go、digital_key_authorizations 数据记录和授权过期/撤销测试记录支撑；缺少运行证据时仅表述为原型策略。")
    image(doc, docs["key"], "图 2-7  数字钥匙授权源可信与网关判定流程", width=6.25)

    para(doc, "2.8 链上治理与链写边界", style="Heading 2")
    para(doc, "链上治理层保存低频可信对象和证据摘要，主要包括实体身份、固件发布、OTA 授权、数字钥匙、V2X 信任、事件证据和网关证据锚定。前端不能直接调用 Besu JSON-RPC，也不能提交任意链写请求。Cloud API 是链写操作的白名单代理层，负责请求验证、幂等键、操作者审计、签名者隔离、交易 nonce 锁、错误映射和交易回执验证。")
    para(doc, "该边界使链上治理既能提供可信注册和审计证据，又不会替代实时车辆控制。链写失败时系统应返回 pending、retryable 或 failed 状态，而不是为了界面好看伪造锚定成功。合约层访问控制仍是最后防线，Cloud API 的白名单代理不能替代合约权限设计。")
    evidence_para(doc, "本节需以 docs/security/cloud_api_chain_write_boundary.md、apps/cloud-api-go/internal/http/router.go、contracts/contracts/*.sol、Besu RPC 网络配置和 tx receipt 查询日志支撑；Besu dev-clique 或开发链不能写成生产级 QBFT 部署。")

    para(doc, "2.9 控制台与数字孪生展示", style="Heading 2")
    para(doc, "控制台用于聚合展示车队状态、网关状态、OTA、V2X、数字钥匙、证据链和测试报告。它的功能是观察、管理和解释，不承担车辆动作最终判定。车辆数字孪生用于提供可重复场景，例如静止可安装、行驶中阻断、低电量阻断、候选池确认、授权过期或证据断裂。这样的设计适合竞赛答辩和教学实验，因为评审可以从同一界面观察输入、策略、证据和结果之间的关系。")
    image(doc, SCREENSHOTS / "fig-2-dashboard.png", "图 2-8  AegisDrive 控制台总览界面", width=5.9)

    para(doc, "第三章 作品测试与分析", style="Heading 1")
    para(doc, "3.1 测试目标与环境", style="Heading 2")
    para(doc, "测试目标包括五个方面。第一，验证可信接入层能否拒绝结构错误、摘要不一致、认证失败、重放、序号回退、绑定错误和越权消息。第二，验证网关能否在 OTA、数字钥匙、V2X 和证据链场景中给出可解释判定。第三，验证 Redis Streams 与 workers 是否能将不同业务域的消息隔离处理。第四，验证证据批处理和链上锚定是否遵循真实回执原则。第五，明确仿真环境与生产环境之间的差距。")
    para(doc, "当前环境为仿真与演示环境，由 Console Web、Cloud API、Vehicle Ingress、C++ Gateway、Go Workers、车辆仿真器、MySQL、MinIO 和 Besu 开发链共同组成。该环境足以验证机制闭环和作品展示，不等价于真实车辆硬件、真实道路环境、生产 PKI/mTLS、生产 QBFT 联盟链或大规模车队压力环境。")

    para(doc, "3.2 可信接入与分流测试", style="Heading 2")
    para(doc, "可信接入测试围绕消息进入系统之前的安全约束展开。合法消息应被投递到对应业务域流；摘要不一致、认证失败、时间偏移异常、重复 nonce、seq 回退、source_id 与车辆或网关不一致、授权 scope 不匹配或速率超限的消息应被拒绝并进入拒绝流。测试的关键结论不是“业务动作允许”，而是“入口层能够降低下游输入不确定性”。")

    para(doc, "3.3 OTA、数字钥匙与 V2X 测试", style="Heading 2")
    para(doc, "OTA 测试覆盖固件发布、manifest 获取、key grant、分片下载、解密、摘要校验、安装前置条件、非活动分区写入、证据生成和链上锚定。数字钥匙测试覆盖授权有效、授权过期、主体不匹配、车辆不匹配、网关不匹配、scope 不匹配和撤销后访问。V2X 测试覆盖新鲜度失败、重复 nonce、发送方不可信、发送方撤销、候选池未达阈值、权重不足和阈值确认。")
    image(doc, SCREENSHOTS / "fig-5-digital-key.png", "图 3-1  数字钥匙授权状态与访问判定界面", width=5.9)
    image(doc, SCREENSHOTS / "fig-4-v2x.png", "图 3-2  V2X 多源候选确认与异常清理界面", width=5.9)

    para(doc, "3.4 证据链与链上锚定测试", style="Heading 2")
    para(doc, "证据链测试验证事件摘要、前序摘要、顺序号、网关一致性、批次摘要和链上回执之间的关系。若事件负载被篡改，重算摘要应与记录摘要不一致；若中间事件缺失，后续事件的前序摘要应断裂；若序号异常增长，系统应提示潜在缺失；若链上交易尚未获得成功回执，系统不能把状态提升为 ANCHORED。该组测试说明证据链不是普通日志集合，而是面向审计的可验证事件序列。")
    image(doc, SCREENSHOTS / "fig-3-evidence.png", "图 3-3  证据链运行与批次锚定界面", width=5.9)
    image(doc, SCREENSHOTS / "fig-6-besu.png", "图 3-4  Besu 链状态与区块信息界面", width=5.9)

    para(doc, "3.5 实现成熟度分析", style="Heading 2")
    para(doc, "从源码与文档状态看，AegisDrive 已经具备作品赛展示所需的主要原型闭环，但不能把所有接口都表述为生产可用能力。较完整的能力包括 Cloud API、Vehicle Ingress、OTA/evidence/anchor workers、C++ 网关策略和控制台展示。部分完成的能力包括 V2X 多实例真实数据库并发验证、Telemetry 真实 Redis/MySQL 验证、Digital Key legacy 迁移和原生网关端到端联调。计划中的能力包括 Command dispatcher、真实 CAN/SOME/IP/KUKSA/SUMO/QNX 接入、生产级 PKI/mTLS、生产级 QBFT、批次摘要升级为完整 Merkle tree 和 100/500/1000 网关容量测试。")
    image(doc, docs["maturity"], "图 3-5  系统实现成熟度矩阵", width=6.25)
    add_table(doc, "表 3-1  主要能力成熟度与报告表述边界", ["能力域", "成熟度", "报告表述边界"], [
        ["Cloud API、Console、治理查询", "较完整", "可作为竞赛演示与治理编排能力描述"],
        ["Vehicle Ingress 可信入口", "较完整", "可描述认证、反重放、限流与分流"],
        ["OTA、证据、锚定 workers", "较完整", "可描述异步处理与真实回执原则"],
        ["C++ Gateway 策略", "较完整", "可描述策略判定，原生全链路仍需联调"],
        ["V2X、Telemetry、Digital Key workers", "部分完成", "代码级能力存在，真实多实例验证待补"],
        ["Command dispatcher、真实车载总线", "计划中", "不能写成已完成生产路径"],
        ["生产 PKI/mTLS、QBFT、完整 Merkle tree", "计划中", "作为后续工程化方向，当前只称批次摘要"],
    ])

    para(doc, "3.6 测试结论", style="Heading 2")
    para(doc, "综合测试和源码核对结果表明，AegisDrive 能够支撑作品赛所需的安全机制展示。系统可以说明消息如何进入车辆数据面，网关如何作最终判定，worker 如何处理异步事实，证据如何批次化并等待真实链上回执，控制台如何展示而不替代底层决策。当前结论的边界是仿真验证和竞赛原型，不覆盖量产级车辆安全认证。")
    image(doc, SCREENSHOTS / "fig-7-reports.png", "图 3-6  开发测试报告与验收结果界面", width=5.9)

    para(doc, "第四章 创新性说明", style="Heading 1")
    para(doc, "4.1 车端可信网关优先的安全决策", style="Heading 2")
    para(doc, "作品的第一项创新是把安全判定重心放在车辆侧网关。云端可以发起、编排和查询，链上可以注册与审计，控制台可以展示与回放，但 OTA、数字钥匙和 V2X 等关键动作的安全结果必须由网关结合本地状态、授权快照和风险策略给出。该边界符合智能网联汽车对低时延、本地状态和车辆安全责任的要求。")

    para(doc, "4.2 管理平面与车辆运行平面的显式分离", style="Heading 2")
    para(doc, "作品的第二项创新是把管理平面和车辆运行平面显式拆分。管理平面服务治理和审计，车辆运行平面服务高并发消息、网关判定和异步处理。这种分离使系统能够避免把 Cloud API 写成所有事情的中心，也避免把控制台误写成安全执行点。")

    para(doc, "4.3 多域安全机制的统一证据路径", style="Heading 2")
    para(doc, "作品的第三项创新是把 OTA、数字钥匙、V2X、遥测异常和网关证据纳入统一证据路径。不同业务域具有不同语义，但都可以落到事件摘要、前序摘要、顺序号、批次摘要和链上回执。统一证据路径有助于教学、竞赛答辩和后续审计。")

    para(doc, "4.4 链上最小可信注册而非高频上链", style="Heading 2")
    para(doc, "作品的第四项创新是采用链下实时处理与链上最小注册的折中方式。车辆原始高频数据不直接上链，链上主要保存身份、授权、固件、V2X 信任和证据摘要。这一选择既保留了链上审计价值，也避免了把区块链误用为实时控制数据库。")

    para(doc, "4.5 诚实成熟度表达", style="Heading 2")
    para(doc, "作品的第五项创新不是功能堆叠，而是对成熟度边界作明确表达。报告区分较完整、部分完成和计划中能力，不把页面存在、接口存在或仿真成功写成生产级能力。这种表达方式更符合工程伦理，也更容易获得评审信任。")

    para(doc, "第五章 总结", style="Heading 1")
    para(doc, "AegisDrive 面向智能网联汽车安全中的可信接入、车辆侧安全判定、软件更新、数字钥匙、V2X 协同、证据审计和链上注册问题，构建了一套车云协同可信验证平台。作品的核心定位是车端可信网关、云端治理编排、链上可信注册和车辆数字孪生验证的闭环系统。相比上一版报告，改5稿进一步补充了引用核验、证据要求和风险自检，并继续明确法规与安全研究背景、双平面架构、组件权责边界、消息入口分流、OTA 工程闭环、证据状态机、V2X 候选池、数字钥匙授权源可信和成熟度边界。")
    para(doc, "从工程价值看，该作品能够帮助评审和学习者观察一次车辆安全动作如何从请求产生、入口认证、网关判定、消息分流、worker 处理、证据生成到链上锚定逐步完成。它不把区块链、云端或控制台神化为万能安全核心，而是把不同组件放在各自适合的位置：实时决策在网关，治理编排在云端，审计摘要在链上，展示回放在控制台，场景复现在数字孪生。")
    para(doc, "后续工作应重点补充真实 CAN、SOME/IP 或 KUKSA 接入，生产级 PKI 与 mTLS，生产级 QBFT 联盟链，真实 Merkle tree，100/500/1000 网关容量测试，多实例 worker 并发测试，硬件在环 OTA 解密安装路径，以及更完整的可观测性与故障恢复实验。完成这些工作后，AegisDrive 可从竞赛级原型进一步发展为车联网安全工程验证平台。")

    page_break(doc)
    para(doc, "参考文献", style="Heading 1")
    refs = [
        "[1] 全国人民代表大会常务委员会. 中华人民共和国网络安全法[S]. 2016.",
        "[2] 全国人民代表大会常务委员会. 中华人民共和国数据安全法[S]. 2021.",
        "[3] 全国人民代表大会常务委员会. 中华人民共和国个人信息保护法[S]. 2021.",
        "[4] 国家互联网信息办公室等. 汽车数据安全管理若干规定（试行）[S/OL]. 2021.",
        "[5] 中华人民共和国国务院. 网络数据安全管理条例（国务院令第790号）[S/OL]. 2024.",
        "[6] UNECE. UN Regulation No. 155: Cyber security and cyber security management system[S]. 2021.",
        "[7] UNECE. UN Regulation No. 156: Software update and software updates management system[S]. 2021.",
        "[8] ISO. ISO/SAE 21434:2021 Road vehicles, Cybersecurity engineering[S]. 2021.",
        "[9] ISO. ISO 24089:2023 Road vehicles, Software update engineering[S]. 2023.",
        "[10] Kuppusamy T K, DeLong L, Cappos J. Uptane: Security and customizability of software updates for vehicles[J]. IEEE Vehicular Technology Magazine, 2018, 13(1): 66-73.",
        "[11] Uptane Project. Uptane Standard for Design and Implementation 2.1.0[EB/OL]. https://uptane.org/docs/2.1.0/standard/uptane-standard.",
        "[12] Raya M, Hubaux J P. Securing vehicular ad hoc networks[J]. Journal of Computer Security, 2007, 15(1): 39-68.",
        "[13] Kerrache C A, Calafate C T, Cano J C, et al. Trust management for vehicular networks: An adversary-oriented overview[J]. IEEE Access, 2016, 4: 9293-9307.",
        "[14] Yang Z, Yang K, Lei L, et al. Blockchain-based decentralized trust management in vehicular networks[J]. IEEE Internet of Things Journal, 2019, 6(2): 1495-1505.",
        "[15] Dibaei M, Zheng X, Xia Y, et al. Investigating the prospect of leveraging blockchain and machine learning to secure vehicular networks: A survey[J]. IEEE Transactions on Intelligent Transportation Systems, 2022, 23(2): 683-700.",
        "[16] Car Connectivity Consortium. Digital Key Release 3.0 Specification[EB/OL]. https://carconnectivity.org/digital-key/.",
        "[17] Francillon A, Danev B, Capkun S. Relay attacks on passive keyless entry and start systems in modern cars[C]//Network and Distributed System Security Symposium. 2011.",
        "[18] Dworkin M. Recommendation for Block Cipher Modes of Operation: GCM and GMAC[S]. NIST SP 800-38D, 2007.",
        "[19] Hyperledger Besu Documentation. Private networks and QBFT consensus configuration[EB/OL]. https://besu.hyperledger.org/private-networks.",
        "[21] Enaya A, Fernando X, Kashef R. Blockchain-IoT applications: Opportunities and challenges[J]. Applied Sciences, 2025, 15(8): 4562. DOI: https://doi.org/10.3390/app15084562.",
        "[22] Khan I, Majib Y, Ullah R, Rana O. Security, privacy and scalability challenges in the Internet of Things[J]. Internet of Things, 2024, 27: 101254. DOI: https://doi.org/10.1016/j.iot.2024.101254.",
        "[23] Razafimanjato M, Saad M M, Kim D. Trust management in the Internet of Vehicles: A survey[J]. ICT Express, 2025, 11(6): 1265-1285. DOI: https://doi.org/10.1016/j.icte.2025.09.012.",
        "[24] Ahsan M S, Pathan A-S K. Access control in the Internet of Things: A survey and open issues[J]. IoT, 2025, 6(1): 9. DOI: https://doi.org/10.3390/iot6010009.",
    ]
    for ref in refs:
        para(doc, ref, first_indent=False)

    for section in doc.sections:
        add_page_number(section.footer.paragraphs[0])
    doc.save(TARGET)
    FINAL_TARGET.parent.mkdir(parents=True, exist_ok=True)
    shutil.copy2(TARGET, FINAL_TARGET)
    write_review_record()
    write_audit_files()


if __name__ == "__main__":
    build_doc()
