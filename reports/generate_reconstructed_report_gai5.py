from __future__ import annotations

import os
import textwrap
from pathlib import Path

import matplotlib.pyplot as plt
from matplotlib import patches
from matplotlib.font_manager import FontProperties
from docx import Document
from docx.enum.section import WD_ORIENT
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.enum.table import WD_TABLE_ALIGNMENT, WD_CELL_VERTICAL_ALIGNMENT
from docx.oxml import OxmlElement
from docx.oxml.ns import qn
from docx.shared import Cm, Inches, Pt, RGBColor


ROOT = Path(r"C:\Users\29170\Desktop\AegisDrive")
REPORTS = ROOT / "reports"
FIG_DIR = REPORTS / "reconstructed_figures_gai5"
SCAN_DIR = REPORTS / "reconstruct_scan"
OUT_DOCX = REPORTS / "AegisDrive_作品报告_改5重构版.docx"
WECHAT_DOCX = Path(
    r"C:\Users\29170\Documents\xwechat_files\wxid_jejyoj6isznh22_9708\msg\file\2026-07\作品报告改5_重构版.docx"
)

FIG_DIR.mkdir(parents=True, exist_ok=True)
REPORTS.mkdir(parents=True, exist_ok=True)


def p(*parts: str) -> str:
    return str(ROOT.joinpath(*parts))


def rel(path: str | Path) -> str:
    try:
        return str(Path(path).resolve().relative_to(ROOT.resolve())).replace("\\", "/")
    except Exception:
        return str(path).replace("\\", "/")


def read_tail(path: Path, n: int = 30) -> str:
    if not path.exists():
        return "日志文件未找到"
    lines = path.read_text(encoding="utf-8", errors="ignore").splitlines()
    return "\n".join(lines[-n:])


FONT_PATHS = [
    r"C:\Windows\Fonts\msyh.ttc",
    r"C:\Windows\Fonts\simhei.ttf",
    r"C:\Windows\Fonts\simsun.ttc",
]
FONT = FontProperties(fname=next((x for x in FONT_PATHS if Path(x).exists()), None))
plt.rcParams["font.sans-serif"] = ["Microsoft YaHei", "SimHei", "SimSun", "DejaVu Sans"]
plt.rcParams["axes.unicode_minus"] = False
plt.rcParams["svg.fonttype"] = "none"
plt.rcParams["pdf.fonttype"] = 42


PALETTE = {
    "admin": "#E8F1FF",
    "vehicle": "#E8F6EF",
    "chain": "#FFF4DA",
    "sim": "#F1ECFF",
    "risk": "#FFE7E4",
    "neutral": "#F6F7F9",
    "edge": "#2D3748",
    "accent": "#356AC3",
    "ok": "#2F855A",
    "warn": "#B7791F",
    "bad": "#C53030",
}


def wrap_label(text: str, width: int = 12) -> str:
    return "\n".join(textwrap.wrap(text, width=width, break_long_words=False, replace_whitespace=False))


def add_box(ax, xy, w, h, text, fc="#F8FAFC", ec="#2D3748", fontsize=9, lw=1.2, radius=0.03):
    box = patches.FancyBboxPatch(
        xy,
        w,
        h,
        boxstyle=f"round,pad=0.02,rounding_size={radius}",
        linewidth=lw,
        edgecolor=ec,
        facecolor=fc,
    )
    ax.add_patch(box)
    ax.text(
        xy[0] + w / 2,
        xy[1] + h / 2,
        text,
        ha="center",
        va="center",
        fontsize=fontsize,
        fontproperties=FONT,
        color="#1A202C",
        linespacing=1.25,
    )
    return box


def add_arrow(ax, start, end, color="#2D3748", lw=1.5, style="-", text=None, text_offset=(0, 0), alpha=1.0):
    ax.annotate(
        "",
        xy=end,
        xytext=start,
        arrowprops=dict(arrowstyle="->", color=color, lw=lw, linestyle=style, shrinkA=3, shrinkB=3, alpha=alpha),
    )
    if text:
        ax.text(
            (start[0] + end[0]) / 2 + text_offset[0],
            (start[1] + end[1]) / 2 + text_offset[1],
            text,
            fontsize=7.5,
            ha="center",
            va="center",
            fontproperties=FONT,
            color=color,
            bbox=dict(facecolor="white", edgecolor="none", alpha=0.85, pad=1.0),
        )


def base_fig(name: str, w=12, h=7):
    fig, ax = plt.subplots(figsize=(w, h), dpi=180)
    ax.set_xlim(0, 1)
    ax.set_ylim(0, 1)
    ax.axis("off")
    return fig, ax


def save_fig(fig, name: str) -> Path:
    png = FIG_DIR / f"{name}.png"
    svg = FIG_DIR / f"{name}.svg"
    pdf = FIG_DIR / f"{name}.pdf"
    fig.savefig(png, dpi=450, bbox_inches="tight", facecolor="white")
    fig.savefig(svg, bbox_inches="tight", facecolor="white")
    fig.savefig(pdf, bbox_inches="tight", facecolor="white")
    plt.close(fig)
    return png


def title(ax, text):
    ax.text(0.02, 0.97, text, ha="left", va="top", fontsize=14, fontproperties=FONT, weight="bold", color="#111827")


def fig_1_1():
    fig, ax = base_fig("fig_1_1", 12, 7)
    title(ax, "研究背景与问题收敛")
    sources = [
        ("法规标准\nGB 44495-2024\n汽车数据安全规定\nUNECE R155/R156", 0.05, 0.75, PALETTE["admin"]),
        ("Blockchain-IoT\n低频可信注册\n访问控制与审计", 0.05, 0.52, PALETTE["chain"]),
        ("IoV 信任管理\n身份、声誉、撤销\n协同确认", 0.05, 0.29, PALETTE["vehicle"]),
        ("工程场景\nOTA、Digital Key\nV2X、Evidence", 0.05, 0.06, PALETTE["sim"]),
    ]
    for text, x, y, color in sources:
        add_box(ax, (x, y), 0.25, 0.16, text, color, fontsize=8.8)
        add_arrow(ax, (x + 0.25, y + 0.08), (0.44, 0.5), color="#4A5568")
    add_box(ax, (0.43, 0.38), 0.20, 0.24, "AegisDrive\n竞赛级原型验证平台", "#FFFFFF", ec=PALETTE["accent"], fontsize=10.5, lw=1.8)
    targets = [
        ("可信接入\n报文认证、反重放、限流", 0.73, 0.72, PALETTE["vehicle"]),
        ("车辆侧判定\nGateway 最终裁决", 0.73, 0.50, PALETTE["admin"]),
        ("链上可信注册\n身份、授权、固件、摘要", 0.73, 0.28, PALETTE["chain"]),
        ("证据审计\n事件、批次、回执、边界", 0.73, 0.06, PALETTE["neutral"]),
    ]
    for text, x, y, color in targets:
        add_arrow(ax, (0.63, 0.5), (x, y + 0.08), color=PALETTE["accent"])
        add_box(ax, (x, y), 0.23, 0.16, text, color, fontsize=8.8)
    ax.text(0.43, 0.30, "核心边界：原型验证，不等同量产车规系统", fontsize=8.5, fontproperties=FONT, color="#4A5568")
    return save_fig(fig, "fig_1_1_context_convergence")


def fig_2_1():
    fig, ax = base_fig("fig_2_1", 12, 7)
    title(ax, "威胁模型与信任边界")
    add_box(ax, (0.04, 0.70), 0.24, 0.18, "不可信输入\n客户端请求体\n前端页面\n外部 V2X 单报文\n未认证遥测", PALETTE["risk"], fontsize=8.5)
    attacks = ["伪造消息", "重放 nonce", "篡改 payload_hash", "伪造授权状态", "绕过 Gateway", "伪造锚定状态"]
    for i, a in enumerate(attacks):
        add_box(ax, (0.05 + (i % 2) * 0.12, 0.48 - (i // 2) * 0.11), 0.11, 0.07, a, "#FFF1F0", ec="#C53030", fontsize=7.6)
        add_arrow(ax, (0.16 + (i % 2) * 0.12, 0.515 - (i // 2) * 0.11), (0.40, 0.54), color="#C53030", style="--")
    trusted = [
        ("Gateway\n本地 profile\n策略判定", 0.40, 0.61, PALETTE["vehicle"]),
        ("Vehicle Ingress\n认证、反重放\n分流", 0.40, 0.39, PALETTE["admin"]),
        ("Cloud API\n链写白名单代理\n幂等与审计", 0.64, 0.61, PALETTE["admin"]),
        ("Besu 合约\n低频可信注册\n回执可查", 0.64, 0.39, PALETTE["chain"]),
    ]
    for text, x, y, color in trusted:
        add_box(ax, (x, y), 0.20, 0.15, text, color, fontsize=8.6, ec=PALETTE["ok"])
    add_arrow(ax, (0.60, 0.685), (0.64, 0.685), color=PALETTE["accent"], text="治理/查询")
    add_arrow(ax, (0.60, 0.465), (0.64, 0.465), color="#6B7280", text="异步证据")
    add_arrow(ax, (0.50, 0.61), (0.50, 0.54), color=PALETTE["accent"], text="签名 envelope")
    add_arrow(ax, (0.74, 0.61), (0.74, 0.54), color=PALETTE["accent"], style="-.", text="链写流")
    add_box(ax, (0.86, 0.50), 0.11, 0.21, "可信边界\n只在受控组件内收敛", "#FFFFFF", ec=PALETTE["ok"], fontsize=8.5, lw=1.8)
    ax.text(0.40, 0.22, "设计原则：前端页面和客户端自报字段不能作为安全事实；无 tx_hash、receipt、block_number 不写锚定成功。", fontsize=8.5, fontproperties=FONT, color="#4A5568")
    return save_fig(fig, "fig_2_1_threat_model")


def fig_3_1():
    fig, ax = base_fig("fig_3_1", 13, 7.5)
    title(ax, "AegisDrive 双平面总体架构")
    add_box(ax, (0.04, 0.79), 0.18, 0.10, "Console Web\n展示/配置", PALETTE["sim"], fontsize=8.5)
    add_box(ax, (0.29, 0.79), 0.18, 0.10, "Cloud API\n治理编排/链写代理", PALETTE["admin"], fontsize=8.5)
    add_box(ax, (0.55, 0.79), 0.12, 0.10, "MySQL\n业务状态", "#F5F5F5", fontsize=8.5)
    add_box(ax, (0.70, 0.79), 0.12, 0.10, "MinIO\n固件对象", "#F5F5F5", fontsize=8.5)
    add_box(ax, (0.85, 0.79), 0.11, 0.10, "Besu\n合约注册", PALETTE["chain"], fontsize=8.5)
    add_box(ax, (0.04, 0.50), 0.18, 0.12, "Simulator / Qt HMI\nVehicle Twin\n仿真验证入口", PALETTE["sim"], fontsize=8.2)
    add_box(ax, (0.29, 0.50), 0.18, 0.12, "C++ Gateway\n车辆侧最终安全判定", PALETTE["vehicle"], ec=PALETTE["ok"], fontsize=8.5, lw=1.8)
    add_box(ax, (0.54, 0.50), 0.17, 0.12, "Vehicle Ingress\n认证/反重放/限流/分流", PALETTE["admin"], fontsize=8.2)
    add_box(ax, (0.76, 0.50), 0.18, 0.12, "Redis Streams\n按业务域分流", "#EDF2F7", fontsize=8.5)
    workers = [("OTA Worker", 0.53), ("Evidence Worker", 0.65), ("V2X/DK/Telemetry", 0.77), ("Anchor Worker", 0.89)]
    for txt, x in workers:
        add_box(ax, (x, 0.25), 0.10, 0.10, txt, "#F8FAFC", fontsize=7.5)
    add_arrow(ax, (0.22, 0.84), (0.29, 0.84), color=PALETTE["accent"], text="控制流")
    add_arrow(ax, (0.47, 0.84), (0.55, 0.84), color=PALETTE["accent"])
    add_arrow(ax, (0.47, 0.82), (0.70, 0.82), color=PALETTE["accent"])
    add_arrow(ax, (0.47, 0.87), (0.85, 0.87), color="#7B341E", style="-.", text="链写流")
    add_arrow(ax, (0.22, 0.56), (0.29, 0.56), color="#2F855A", text="控制/数据")
    add_arrow(ax, (0.47, 0.56), (0.54, 0.56), color="#2F855A", text="签名数据流")
    add_arrow(ax, (0.71, 0.56), (0.76, 0.56), color="#2F855A")
    for txt, x in workers:
        add_arrow(ax, (0.85, 0.50), (x + 0.05, 0.35), color="#2F855A")
    add_arrow(ax, (0.58, 0.25), (0.58, 0.79), color="#6B7280", style="--", text="持久化", text_offset=(-0.03, 0))
    add_arrow(ax, (0.94, 0.25), (0.90, 0.79), color="#7B341E", style="-.", text="锚定")
    ax.text(0.04, 0.93, "管理平面", fontsize=9, fontproperties=FONT, color=PALETTE["accent"], weight="bold")
    ax.text(0.04, 0.66, "车辆运行平面", fontsize=9, fontproperties=FONT, color=PALETTE["ok"], weight="bold")
    ax.plot([0.02, 0.98], [0.71, 0.71], color="#CBD5E0", lw=1.0)
    ax.text(0.04, 0.08, "线型说明：实线为控制/数据流，虚线为证据/持久化流，点划线为链写流。高频原始车辆数据不上链。", fontsize=8, fontproperties=FONT, color="#4A5568")
    return save_fig(fig, "fig_3_1_system_architecture")


def fig_3_2():
    fig, ax = base_fig("fig_3_2", 13, 7)
    title(ax, "组件职责边界矩阵")
    cols = ["组件", "允许职责", "禁止越界", "当前验证边界"]
    widths = [0.18, 0.34, 0.27, 0.17]
    x0, y0, row_h = 0.03, 0.82, 0.095
    x = x0
    for c, w in zip(cols, widths):
        add_box(ax, (x, y0), w, 0.08, c, "#E2E8F0", fontsize=8.5, lw=1)
        x += w
    rows = [
        ("Console", "展示、配置、低频管理操作", "替代安全判定或直连 Besu", "typecheck/build 通过"),
        ("Cloud API", "治理编排、链写代理、查询、审计", "承担车辆动作最终裁决", "Go 测试通过"),
        ("Gateway", "OTA/DK/V2X 最终判定与本地证据", "信任客户端自报授权", "源码级与守护测试"),
        ("Ingress", "HMAC、nonce、seq、限流、分流", "执行业务裁决或伪造结果", "Go 测试通过"),
        ("Workers", "异步持久化、批处理、锚定对账", "无回执写 ANCHORED", "Go 测试通过"),
        ("Besu", "低频注册、授权、摘要与交易索引", "承载所有高频原始数据", "开发链配置；QBFT 未生产验收"),
        ("Simulator/Twin", "场景驱动、演示、测试输入", "作为生产安全服务", "仿真验证"),
    ]
    for i, row in enumerate(rows):
        y = y0 - (i + 1) * row_h
        x = x0
        color = PALETTE["neutral"] if i % 2 == 0 else "#FFFFFF"
        for j, (cell, w) in enumerate(zip(row, widths)):
            add_box(ax, (x, y), w, row_h * 0.82, wrap_label(cell, 17 if j else 9), color, fontsize=7.4, lw=0.8, radius=0.015)
            x += w
    return save_fig(fig, "fig_3_2_responsibility_boundary")


def fig_4_1():
    fig, ax = base_fig("fig_4_1", 13, 7)
    title(ax, "Vehicle Ingress 可信接入与 Redis Streams 分流")
    steps = [
        "schema check", "event_type\n白名单", "payload_hash\n重算", "HMAC\n签名", "timestamp\n窗口",
        "nonce\n反重放", "seq\n单调", "binding\n绑定", "scope\n授权域", "rate limit\n限流", "domain routing\n分流",
    ]
    x_positions = [0.04, 0.16, 0.28, 0.40, 0.52, 0.64, 0.76, 0.04, 0.20, 0.36, 0.52]
    y_positions = [0.66] * 7 + [0.42] * 4
    for i, s in enumerate(steps):
        add_box(ax, (x_positions[i], y_positions[i]), 0.10, 0.11, s, "#F8FAFC", fontsize=7.5)
        if i < 6:
            add_arrow(ax, (x_positions[i] + 0.10, y_positions[i] + 0.055), (x_positions[i + 1], y_positions[i + 1] + 0.055), color=PALETTE["accent"])
    add_arrow(ax, (0.81, 0.66), (0.09, 0.53), color=PALETTE["accent"])
    for i in range(7, 10):
        add_arrow(ax, (x_positions[i] + 0.10, y_positions[i] + 0.055), (x_positions[i + 1], y_positions[i + 1] + 0.055), color=PALETTE["accent"])
    streams = [
        ("vehicle.telemetry.raw", 0.68, 0.57),
        ("vehicle.ota.result", 0.68, 0.46),
        ("vehicle.v2x.decision", 0.68, 0.35),
        ("vehicle.digital_key.audit", 0.68, 0.24),
        ("vehicle.evidence.raw", 0.68, 0.13),
        ("vehicle.ingress.rejected", 0.34, 0.13),
    ]
    for txt, x, y in streams:
        add_box(ax, (x, y), 0.23, 0.075, txt, PALETTE["vehicle"] if "rejected" not in txt else PALETTE["risk"], fontsize=7.2)
    add_arrow(ax, (0.62, 0.475), (0.68, 0.60), color="#2F855A", text="accepted")
    add_arrow(ax, (0.58, 0.42), (0.34, 0.17), color="#C53030", style="--", text="rejected")
    ax.text(0.04, 0.86, "输入：aegisdrive.vehicle.v1 envelope", fontsize=8.5, fontproperties=FONT, color="#4A5568")
    return save_fig(fig, "fig_4_1_ingress_flow")


def fig_4_2():
    fig, ax = base_fig("fig_4_2", 13, 7.5)
    title(ax, "OTA 安全闭环时序")
    actors = ["Console", "Cloud API", "MinIO", "Besu", "Gateway", "Vehicle Twin", "Evidence Worker", "Anchor Worker"]
    xs = [0.05, 0.18, 0.31, 0.44, 0.57, 0.70, 0.83, 0.94]
    for a, x in zip(actors, xs):
        add_box(ax, (x - 0.045, 0.83), 0.09, 0.08, a, PALETTE["neutral"], fontsize=7.2)
        ax.plot([x, x], [0.15, 0.83], color="#CBD5E0", lw=0.9)
    events = [
        (0.05, 0.18, 0.75, "上传固件"),
        (0.18, 0.31, 0.70, "加密封装\nmanifest/chunks"),
        (0.18, 0.44, 0.65, "release 注册"),
        (0.57, 0.18, 0.58, "拉取 manifest/chunks"),
        (0.57, 0.18, 0.52, "key-grant 申请"),
        (0.57, 0.57, 0.46, "AES-GCM 解密\nhash 校验\n安装前置条件"),
        (0.57, 0.70, 0.39, "写入 inactive slot\n仿真安装"),
        (0.57, 0.83, 0.32, "生成 evidence\nIngress/Worker"),
        (0.83, 0.94, 0.26, "批处理锚定"),
        (0.94, 0.44, 0.20, "交易回执\nblock_number"),
    ]
    for x1, x2, y, lab in events:
        add_arrow(ax, (x1, y), (x2, y), color=PALETTE["accent"] if x1 < x2 else "#6B7280", text=lab)
    ax.text(0.08, 0.07, "图注边界：该图表达源码中的竞赛原型流程，不表示 Uptane 完整实现或量产 OTA 能力。", fontsize=8, fontproperties=FONT, color="#4A5568")
    return save_fig(fig, "fig_4_2_ota_sequence")


def fig_4_3():
    fig, ax = base_fig("fig_4_3", 12, 7)
    title(ax, "Digital Key 授权源可信与网关判定")
    add_box(ax, (0.04, 0.65), 0.22, 0.14, "客户端请求\nauthorization.status/scope/\nvalid_until/revoked", PALETTE["risk"], fontsize=8)
    add_box(ax, (0.04, 0.38), 0.22, 0.14, "Cloud API 下发\nGateway profile snapshot\n可信授权来源", PALETTE["admin"], fontsize=8)
    add_box(ax, (0.36, 0.50), 0.20, 0.15, "C++ Gateway\nDigitalKeyPolicy", PALETTE["vehicle"], ec=PALETTE["ok"], fontsize=9)
    checks = ["binding_status", "authorization_status", "revoked", "valid_from/until", "subject_id", "vehicle_id", "gateway_id", "scope/action"]
    for i, c in enumerate(checks):
        add_box(ax, (0.64 + (i % 2) * 0.15, 0.74 - (i // 2) * 0.12), 0.13, 0.075, c, "#F8FAFC", fontsize=7.2)
        add_arrow(ax, (0.56, 0.575), (0.64 + (i % 2) * 0.15, 0.775 - (i // 2) * 0.12), color="#6B7280")
    add_arrow(ax, (0.26, 0.72), (0.36, 0.58), color="#C53030", style="--", text="不作为事实")
    add_arrow(ax, (0.26, 0.45), (0.36, 0.56), color=PALETTE["accent"], text="可信快照")
    add_box(ax, (0.37, 0.18), 0.16, 0.11, "ALLOW\n执行动作", "#E6FFFA", ec=PALETTE["ok"], fontsize=8.5)
    add_box(ax, (0.59, 0.18), 0.16, 0.11, "DENY\n拒绝原因", "#FFF5F5", ec=PALETTE["bad"], fontsize=8.5)
    add_box(ax, (0.81, 0.18), 0.14, 0.11, "Evidence Event\n审计", "#FFF4DA", fontsize=8.2)
    add_arrow(ax, (0.47, 0.50), (0.45, 0.29), color=PALETTE["ok"])
    add_arrow(ax, (0.52, 0.50), (0.67, 0.29), color=PALETTE["bad"])
    add_arrow(ax, (0.67, 0.18), (0.81, 0.235), color="#B7791F")
    return save_fig(fig, "fig_4_3_digital_key_flow")


def fig_4_4():
    fig, ax = base_fig("fig_4_4", 13, 7)
    title(ax, "V2X 候选池、声誉权重与阈值确认")
    pre = ["freshness", "nonce replay", "sender trust", "revoked"]
    for i, c in enumerate(pre):
        add_box(ax, (0.05 + i * 0.16, 0.70), 0.12, 0.09, c, "#F8FAFC", fontsize=7.5)
        if i < len(pre) - 1:
            add_arrow(ax, (0.17 + i * 0.16, 0.745), (0.21 + i * 0.16, 0.745), color=PALETTE["accent"])
    add_box(ax, (0.73, 0.67), 0.18, 0.15, "Candidate Pool\nmessage_hash\nsupport_count\ntotal_weight\nTTL", PALETTE["vehicle"], fontsize=8.2)
    add_arrow(ax, (0.65, 0.745), (0.73, 0.745), color=PALETTE["accent"])
    add_box(ax, (0.13, 0.39), 0.20, 0.13, "权重规则\n支持节点 reputation\nLOW 不参与支持", "#F8FAFC", fontsize=8)
    add_box(ax, (0.42, 0.39), 0.20, 0.13, "阈值规则\nsupport_count ≥ 3\nweight ≥ 150", "#F8FAFC", fontsize=8)
    add_box(ax, (0.72, 0.39), 0.20, 0.13, "状态转移\nCANDIDATE\nCONFIRMED\nDENY/EXPIRED", "#F8FAFC", fontsize=8)
    add_arrow(ax, (0.82, 0.67), (0.82, 0.52), color=PALETTE["accent"])
    add_arrow(ax, (0.33, 0.455), (0.42, 0.455), color=PALETTE["accent"])
    add_arrow(ax, (0.62, 0.455), (0.72, 0.455), color=PALETTE["accent"])
    outputs = [("ALLOW / CONFIRMED", 0.18, "#E6FFFA"), ("CANDIDATE", 0.43, "#FFF4DA"), ("DENY", 0.68, "#FFF5F5")]
    for txt, x, color in outputs:
        add_box(ax, (x, 0.16), 0.17, 0.10, txt, color, fontsize=8.4)
        add_arrow(ax, (0.82, 0.39), (x + 0.085, 0.26), color="#6B7280")
    ax.text(0.05, 0.07, "图注边界：Go v2x-worker 为云侧权威运行时；C++ Gateway 有本地候选池。多实例真实并发验证仍标记为 PARTIAL。", fontsize=8, fontproperties=FONT, color="#4A5568")
    return save_fig(fig, "fig_4_4_v2x_candidate_reputation")


def fig_4_5():
    fig, ax = base_fig("fig_4_5", 13, 7)
    title(ax, "Evidence 事件、批次根与链上锚定状态机")
    states = [
        ("UPLOADED /\nPENDING /\nLOCAL_ONLY", 0.04, 0.58),
        ("BATCHING", 0.22, 0.58),
        ("BATCHED", 0.38, 0.58),
        ("ANCHORING", 0.54, 0.58),
        ("PENDING_RECEIPT", 0.70, 0.58),
        ("ANCHORED", 0.86, 0.70),
        ("RETRYABLE_FAILED /\nFAILED", 0.84, 0.40),
    ]
    for txt, x, y in states:
        add_box(ax, (x, y), 0.12, 0.11, txt, "#F8FAFC" if "FAILED" not in txt else "#FFF5F5", fontsize=7.5)
    for i in range(4):
        add_arrow(ax, (states[i][1] + 0.12, 0.635), (states[i + 1][1], 0.635), color=PALETTE["accent"])
    add_arrow(ax, (0.82, 0.64), (0.86, 0.75), color=PALETTE["ok"], text="receipt success")
    add_arrow(ax, (0.80, 0.60), (0.84, 0.47), color=PALETTE["bad"], text="error/timeout")
    add_box(ax, (0.12, 0.20), 0.30, 0.18, "批次字段\nbatch_root: legacy 线性摘要\nmerkle_root: 新协议根字段\nmerkle_proof: 代码级证明材料", PALETTE["chain"], fontsize=8)
    add_box(ax, (0.49, 0.20), 0.36, 0.18, "保守表述\n已有 Merkle root/proof 源码与单测\n但不写成生产级完整 Merkle 证明系统\n端到端链上证明闭环仍需验收", "#FFFFFF", ec=PALETTE["warn"], fontsize=8)
    ax.text(0.05, 0.09, "锚定规则：无 tx_hash 不伪造 tx_hash；无 receipt 不标 ANCHORED；无 block_number 不伪造 block_number。", fontsize=8.2, fontproperties=FONT, color="#4A5568")
    return save_fig(fig, "fig_4_5_evidence_anchor_state")


def fig_5_1():
    fig, ax = base_fig("fig_5_1", 13, 7)
    title(ax, "工程模块与源码映射")
    groups = [
        ("Cloud API", "apps/cloud-api-go\nrouter.go\nota.go / keygrantsvc\nchain write boundary", 0.05, 0.70, PALETTE["admin"]),
        ("Vehicle Ingress", "apps/vehicle-ingress-go\nprotocol.go\nserver.go\nredis_state.go", 0.37, 0.70, PALETTE["admin"]),
        ("C++ Gateway", "apps/gateway-cpp\n*_policy.cpp\ngateway_ota_runtime.cpp\nprotocol_contract.cpp", 0.69, 0.70, PALETTE["vehicle"]),
        ("Go Workers", "apps/cloud-workers-go\nota/evidence/anchor\nv2x/digitalkey/telemetry", 0.05, 0.40, PALETTE["neutral"]),
        ("Contracts", "contracts/contracts\nFirmwareReleaseRegistry\nGatewayEvidenceAnchorRegistry\nDigitalKeyRegistry\nV2XTrustRegistry", 0.37, 0.40, PALETTE["chain"]),
        ("Console Web", "apps/console-web\nviews/*\nstores/dashboard.store.ts\nvite build", 0.69, 0.40, PALETTE["sim"]),
        ("Infrastructure", "infra/docker\ninfra/besu\nconfigs\n.env.example", 0.21, 0.12, "#F8FAFC"),
        ("Docs/Tests", "docs/architecture\ndocs/security\ntests/\nGo/pytest/build 日志", 0.55, 0.12, "#F8FAFC"),
    ]
    for name, body, x, y, color in groups:
        add_box(ax, (x, y), 0.25, 0.17, f"{name}\n{body}", color, fontsize=7.6)
    add_arrow(ax, (0.30, 0.77), (0.37, 0.77), color=PALETTE["accent"])
    add_arrow(ax, (0.62, 0.77), (0.69, 0.77), color=PALETTE["accent"])
    add_arrow(ax, (0.495, 0.70), (0.18, 0.57), color="#6B7280")
    add_arrow(ax, (0.495, 0.70), (0.50, 0.57), color="#6B7280")
    add_arrow(ax, (0.495, 0.70), (0.82, 0.57), color="#6B7280")
    return save_fig(fig, "fig_5_1_engineering_source_map")


def fig_6_1(test_rows):
    fig, ax = base_fig("fig_6_1", 12, 7)
    title(ax, "测试覆盖矩阵")
    domains = ["Ingress", "OTA", "Digital Key", "V2X", "Evidence/Anchor", "Blockchain/Besu", "Console", "Gateway C++"]
    counts = {d: {"通过": 0, "部分/代码级": 0, "待补验证": 0, "跳过/无测试": 0} for d in domains}
    for r in test_rows:
        d = r["domain"]
        c = r["结论"]
        if "通过" in c:
            key = "通过"
        elif "待补" in c:
            key = "待补验证"
        elif "跳过" in c or "无注册测试" in c:
            key = "跳过/无测试"
        else:
            key = "部分/代码级"
        if d in counts:
            counts[d][key] += 1
    colors = {"通过": "#68D391", "部分/代码级": "#F6E05E", "待补验证": "#FC8181", "跳过/无测试": "#CBD5E0"}
    y = 0.78
    for d in domains:
        add_box(ax, (0.06, y - 0.025), 0.18, 0.06, d, "#FFFFFF", fontsize=8)
        x = 0.28
        total = max(sum(counts[d].values()), 1)
        for k in ["通过", "部分/代码级", "待补验证", "跳过/无测试"]:
            w = 0.55 * counts[d][k] / total
            if w > 0:
                ax.add_patch(patches.Rectangle((x, y - 0.02), w, 0.04, facecolor=colors[k], edgecolor="white"))
                if w > 0.045:
                    ax.text(x + w / 2, y, str(counts[d][k]), ha="center", va="center", fontsize=7, fontproperties=FONT)
            x += w
        ax.text(0.86, y, f"n={total}", ha="left", va="center", fontsize=8, fontproperties=FONT)
        y -= 0.075
    lx = 0.30
    for k in ["通过", "部分/代码级", "待补验证", "跳过/无测试"]:
        ax.add_patch(patches.Rectangle((lx, 0.10), 0.025, 0.025, facecolor=colors[k], edgecolor="none"))
        ax.text(lx + 0.03, 0.112, k, fontsize=8, va="center", fontproperties=FONT)
        lx += 0.15
    ax.text(0.06, 0.05, "矩阵基于本次可运行测试日志与源码状态，不以未运行用例计算通过率。", fontsize=8, fontproperties=FONT, color="#4A5568")
    return save_fig(fig, "fig_6_1_test_coverage_matrix")


def fig_6_2():
    fig, ax = base_fig("fig_6_2", 13, 7)
    title(ax, "端到端演示链路")
    chain = [
        ("请求输入\nSimulator/Qt HMI/Console", 0.04, PALETTE["sim"]),
        ("Gateway\n策略判定", 0.19, PALETTE["vehicle"]),
        ("Ingress\n认证分流", 0.34, PALETTE["admin"]),
        ("Redis Streams\n业务队列", 0.49, "#EDF2F7"),
        ("Workers\n持久化/批处理", 0.64, "#F8FAFC"),
        ("MySQL/MinIO\n状态与对象", 0.79, "#F5F5F5"),
        ("Besu\n摘要/注册", 0.79, PALETTE["chain"]),
        ("Console\n展示查询", 0.64, PALETTE["sim"]),
    ]
    coords = [(x, 0.60 if i < 6 else 0.30) for i, (txt, x, c) in enumerate(chain)]
    for (txt, x, color), (cx, cy) in zip(chain, coords):
        add_box(ax, (cx, cy), 0.12, 0.12, txt, color, fontsize=7.8)
    for i in range(5):
        add_arrow(ax, (coords[i][0] + 0.12, coords[i][1] + 0.06), (coords[i + 1][0], coords[i + 1][1] + 0.06), color=PALETTE["accent"])
    add_arrow(ax, (0.70, 0.60), (0.79, 0.36), color="#7B341E", style="-.", text="anchor")
    add_arrow(ax, (0.79, 0.30), (0.76, 0.60), color="#7B341E", style="-.", text="receipt")
    add_arrow(ax, (0.64, 0.36), (0.69, 0.60), color="#6B7280", style="--", text="query")
    add_arrow(ax, (0.64, 0.42), (0.16, 0.60), color="#6B7280", style="--", text="profile/status")
    ax.text(0.05, 0.16, "该链路用于演示和验证：高频原始数据留在链下，链上保存低频可信对象、证据根和交易索引。", fontsize=8.2, fontproperties=FONT, color="#4A5568")
    return save_fig(fig, "fig_6_2_e2e_demo_chain")


def build_evidence_rows():
    return [
        {
            "功能点": "作品定位",
            "源码文件": "docs/architecture/api_contract.md; docs/architecture/high_concurrency_vehicle_cloud_design.md",
            "配置文件": "infra/docker/docker-compose.yml",
            "测试脚本": "tests/test_p0_no_fake_success.py; tests/test_p0_runtime_closed.py",
            "当前状态": "已验证",
            "允许表述": "AegisDrive 是车端可信网关、云端治理编排、链上可信注册和车辆数字孪生验证构成的竞赛级原型。",
            "禁止表述": "量产级车规系统或真实车辆全量接入已完成。",
        },
        {
            "功能点": "双平面架构",
            "源码文件": "docs/architecture/high_concurrency_vehicle_cloud_design.md",
            "配置文件": "infra/docker/docker-compose.yml",
            "测试脚本": "无单项测试；由部署配置与文档核对",
            "当前状态": "代码级存在",
            "允许表述": "管理平面和车辆运行平面在工程上被分离。",
            "禁止表述": "Cloud API 是车辆高频入口。",
        },
        {
            "功能点": "Vehicle Ingress 可信接入",
            "源码文件": "apps/vehicle-ingress-go/internal/ingress/server.go; apps/vehicle-ingress-go/internal/protocol/protocol.go; apps/vehicle-ingress-go/internal/ingress/redis_state.go",
            "配置文件": "apps/vehicle-ingress-go/internal/config/config.go",
            "测试脚本": "apps/vehicle-ingress-go/internal/ingress/server_test.go; apps/vehicle-ingress-go/internal/ingress/redis_state_test.go",
            "当前状态": "已验证",
            "允许表述": "实现 schema、event_type、payload_hash、HMAC、timestamp、nonce、seq、binding、scope、rate limit、rejected stream 和域分流。",
            "禁止表述": "Ingress 直接执行 OTA、V2X、数字钥匙业务决策。",
        },
        {
            "功能点": "Redis Streams 与 Workers",
            "源码文件": "apps/vehicle-ingress-go/internal/protocol/protocol.go; apps/cloud-workers-go/internal/*",
            "配置文件": "docs/architecture/high_concurrency_vehicle_cloud_design.md",
            "测试脚本": "apps/cloud-workers-go/internal/*/*_test.go",
            "当前状态": "已验证/部分完成",
            "允许表述": "OTA、Evidence、Anchor 等 Workers 已有可运行测试；V2X、Telemetry、Digital Key 的真实多实例或端到端能力仍需补测。",
            "禁止表述": "所有 worker 均已生产级闭环。",
        },
        {
            "功能点": "OTA 加密分发与安装闭环",
            "源码文件": "apps/cloud-api-go/internal/http/handlers/ota.go; apps/cloud-api-go/internal/application/keygrantsvc/service.go; apps/gateway-cpp/src/gateway_ota_runtime.cpp; apps/gateway-cpp/src/ota_decryptor.cpp",
            "配置文件": "docs/architecture/aegisdrive_ota_e2e_interaction_protocol_contract.md",
            "测试脚本": "apps/cloud-api-go/internal/application/keygrantsvc/*_test.go; tests/test_p0_runtime_closed.py",
            "当前状态": "代码级存在/仿真演示",
            "允许表述": "源码包含 manifest/chunk、AES-256-GCM、key-grant、hash 校验、inactive slot 与 evidence 投递路径，当前按原型验证表述。",
            "禁止表述": "达到 Uptane 完整实现或量产 OTA。",
        },
        {
            "功能点": "Digital Key 网关判定",
            "源码文件": "apps/gateway-cpp/src/digital_key_policy.cpp; apps/cloud-api-go/internal/http/handlers/digital_key_authorizations.go; apps/cloud-workers-go/internal/digitalkey/*",
            "配置文件": "docs/audit/authorization_lifecycle_audit.md; docs/architecture/aegisdrive_protocol_contract_v1.md",
            "测试脚本": "apps/cloud-api-go/internal/http/handlers/digital_key_authorizations_test.go; tests/test_p0_no_fake_success.py",
            "当前状态": "部分完成",
            "允许表述": "Gateway 策略检查绑定、状态、有效期、吊销、主体、车辆、网关和 scope；独立授权表与 worker 存在，端到端链路仍需补验。",
            "禁止表述": "达到 CCC Digital Key 生产规范。",
        },
        {
            "功能点": "V2X 候选池与声誉权重",
            "源码文件": "apps/gateway-cpp/src/v2x_policy.cpp; apps/cloud-workers-go/internal/v2x/policy.go",
            "配置文件": "docs/architecture/aegisdrive_v2x_trust_runtime_boundary.md",
            "测试脚本": "apps/cloud-workers-go/internal/v2x/*_test.go",
            "当前状态": "部分完成",
            "允许表述": "候选池、TTL、sender trust/revoked、阈值和声誉权重在源码和单测中存在；真实多实例并发未完成。",
            "禁止表述": "生产级多实例 V2X 信任管理已完成。",
        },
        {
            "功能点": "Evidence / Anchor",
            "源码文件": "apps/cloud-workers-go/internal/evidence/worker.go; apps/cloud-workers-go/internal/anchor/worker.go; apps/cloud-workers-go/internal/protocol/merkle.go; contracts/contracts/GatewayEvidenceAnchorRegistry.sol",
            "配置文件": "docs/architecture/evidence_model.md",
            "测试脚本": "apps/cloud-workers-go/internal/evidence/*_test.go; apps/cloud-workers-go/internal/anchor/*_test.go; apps/cloud-workers-go/internal/protocol/merkle_test.go",
            "当前状态": "已验证/保守表述",
            "允许表述": "批次状态机、交易回执对账和 Merkle root/proof 代码级能力存在；报告不写成生产级完整证明系统。",
            "禁止表述": "无回执也锚定成功或所有证据已生产级链上证明。",
        },
        {
            "功能点": "Besu 与链写边界",
            "源码文件": "apps/cloud-api-go/internal/http/handlers/system.go; contracts/contracts/*.sol",
            "配置文件": "infra/besu/genesis.json; infra/besu/qbft/genesis.json; docs/security/cloud_api_chain_write_boundary.md",
            "测试脚本": "contracts/package.json; 本次 contracts/node_modules 缺失未运行",
            "当前状态": "代码级存在/部分完成",
            "允许表述": "默认可运行开发链采用 clique；QBFT 配置存在但不能等同生产级验收。",
            "禁止表述": "生产级 QBFT 联盟链已完成。",
        },
        {
            "功能点": "Console Web",
            "源码文件": "apps/console-web/src/views/*; apps/console-web/src/stores/dashboard.store.ts",
            "配置文件": "apps/console-web/package.json",
            "测试脚本": "npm run typecheck; npm run build",
            "当前状态": "已验证",
            "允许表述": "控制台提供展示、配置和演示入口，不替代 Gateway 判定。",
            "禁止表述": "前端直接完成安全判定或直连 Besu 写链。",
        },
    ]


def build_test_rows():
    rows = []

    def add(domain, tid, target, attack, expected, actual, evidence, conclusion):
        rows.append(
            {
                "domain": domain,
                "测试编号": tid,
                "测试目标": target,
                "输入/攻击方式": attack,
                "预期结果": expected,
                "实际结果": actual,
                "证据来源": evidence,
                "结论": conclusion,
            }
        )

    ingress_log = "reports/reconstruct_scan/test_vehicle_ingress_go.txt"
    add("Ingress", "ING-01", "合法消息", "签名 envelope + TELEMETRY_BATCH", "进入业务 stream", "Go 测试通过，TestValidEnvelopeIsPublished 覆盖", ingress_log, "通过")
    add("Ingress", "ING-02", "payload_hash 不一致", "篡改 payload_hash", "拒绝并写 rejected stream", "Go 测试通过，TestPayloadHashMismatchIsRejected 覆盖", ingress_log, "通过")
    add("Ingress", "ING-03", "HMAC 错误", "签名与密钥不匹配", "INVALID_SIGNATURE", "server.go 存在 VerifyHMAC；未见独立命名用例", "apps/vehicle-ingress-go/internal/ingress/server.go", "代码级存在，待补验证")
    add("Ingress", "ING-04", "timestamp 过期", "超出 timestamp skew", "REPLAY_DETECTED", "server.go 存在 timestampAllowed；未见独立命名用例", "apps/vehicle-ingress-go/internal/ingress/server.go", "代码级存在，待补验证")
    add("Ingress", "ING-05", "nonce 重放", "重复 nonce", "REPLAY_DETECTED", "Go 测试通过，TestNonceReplayIsRejected 覆盖", ingress_log, "通过")
    add("Ingress", "ING-06", "seq 回退", "后续 seq 小于已接受值", "SEQ_ROLLBACK", "Go 测试通过，TestSeqRollbackIsRejected 覆盖", ingress_log, "通过")
    add("Ingress", "ING-07", "gateway binding 错误", "vehicle_id 与 gateway 绑定不一致", "FORBIDDEN", "server.go 检查 record.VehicleID；需补命名用例", "apps/vehicle-ingress-go/internal/ingress/server.go", "代码级存在，待补验证")
    add("Ingress", "ING-08", "scope 越权", "event_type 超出 auth_scopes", "SCOPE_MISMATCH", "Go 测试通过，TestScopeMismatchIsRejected 覆盖", ingress_log, "通过")
    add("Ingress", "ING-09", "rate limit 超限", "一分钟内超过配置阈值", "RATE_LIMITED", "Go 测试通过，TestRateLimitIsRejected 覆盖", ingress_log, "通过")
    add("Ingress", "ING-10", "rejected stream 写入", "任一拒绝路径", "vehicle.ingress.rejected 有记录", "payload_hash 用例验证 rejected stream 长度", ingress_log, "通过")

    cloud_api_log = "reports/reconstruct_scan/test_cloud_api_go.txt"
    gateway_source = "apps/gateway-cpp/src/gateway_ota_runtime.cpp"
    add("OTA", "OTA-01", "manifest 正常获取", "GET release manifest", "返回 manifest", "Cloud API handler 存在，未运行端到端服务", "apps/cloud-api-go/internal/http/handlers/ota.go", "代码级存在，待补验证")
    add("OTA", "OTA-02", "chunk hash 校验", "chunk hash 与 manifest 不一致", "拒绝安装", "Gateway 源码检查 chunk_hash_mismatch 路径；未运行 C++ 集成测试", gateway_source, "代码级存在，待补验证")
    add("OTA", "OTA-03", "密钥授权失败", "无 scoped authorization", "key-grant 拒绝", "keygrantsvc 测试随 cloud-api go test 通过", cloud_api_log, "通过")
    add("OTA", "OTA-04", "解密失败", "AES-GCM tag 或 key 错误", "aes_gcm_decrypt_failed", "ota_decryptor 源码存在；未运行端到端失败日志", "apps/gateway-cpp/src/ota_decryptor.cpp", "代码级存在，待补验证")
    add("OTA", "OTA-05", "明文 hash 不一致", "expected_plaintext_hash 不匹配", "阻断安装", "Gateway 源码存在 plaintext hash mismatch 路径", gateway_source, "代码级存在，待补验证")
    add("OTA", "OTA-06", "行驶中安装阻断", "车辆速度非安全状态", "安装前置条件失败", "policy guard 与守护测试存在；未运行实车/仿真日志", "tests/test_p0_runtime_closed.py", "部分完成")
    add("OTA", "OTA-07", "低电量安装阻断", "battery 低于阈值", "安装前置条件失败", "源码检索有策略路径；未见独立运行日志", gateway_source, "代码级存在，待补验证")
    add("OTA", "OTA-08", "inactive slot 写入", "下载并校验后写非活动槽", "slot 状态更新", "Gateway 源码存在 slots 目录与 inactive slot 路径", gateway_source, "代码级存在，待补验证")
    add("OTA", "OTA-09", "安装结果 evidence", "OTA_INSTALL_RESULT envelope", "Ingress 投递，worker 持久化", "cloud-workers OTA go test 通过；C++ 到 Ingress 端到端待补", "reports/reconstruct_scan/test_cloud_workers_go.txt", "部分完成")

    add("Digital Key", "DK-01", "有效授权允许", "profile 有 active grant", "ALLOW", "digital_key_policy.cpp 有 ALLOW 路径，pytest 守护通过", "reports/reconstruct_scan/test_root_pytest.txt", "通过")
    add("Digital Key", "DK-02", "过期拒绝", "valid_until < now", "AUTH_EXPIRED", "pytest 守护与源码检查覆盖", "reports/reconstruct_scan/test_root_pytest.txt", "通过")
    add("Digital Key", "DK-03", "revoked 拒绝", "revoked=true", "AUTH_REVOKED", "pytest 守护与源码检查覆盖", "reports/reconstruct_scan/test_root_pytest.txt", "通过")
    add("Digital Key", "DK-04", "subject mismatch 拒绝", "subject_id 不一致", "SUBJECT_MISMATCH", "policy 源码存在；需补端到端日志", "apps/gateway-cpp/src/digital_key_policy.cpp", "代码级存在，待补验证")
    add("Digital Key", "DK-05", "vehicle mismatch 拒绝", "vehicle_id 不一致", "VEHICLE_MISMATCH", "pytest 守护检查源码常量", "reports/reconstruct_scan/test_root_pytest.txt", "通过")
    add("Digital Key", "DK-06", "gateway mismatch 拒绝", "gateway_id 不一致", "GATEWAY_MISMATCH", "pytest 守护检查源码常量", "reports/reconstruct_scan/test_root_pytest.txt", "通过")
    add("Digital Key", "DK-07", "scope mismatch 拒绝", "action 不在 scopes", "SCOPE_DENIED", "pytest 守护检查源码常量", "reports/reconstruct_scan/test_root_pytest.txt", "通过")
    add("Digital Key", "DK-08", "客户端自报授权不可信", "客户端填 ACTIVE/revoked=false", "以 profile snapshot 为准", "当前审计文档仍提示历史反模式；报告降格为待端到端核验", "docs/audit/authorization_lifecycle_audit.md", "部分完成")

    workers_log = "reports/reconstruct_scan/test_cloud_workers_go.txt"
    add("V2X", "V2X-01", "新鲜消息", "timestamp 在窗口内", "进入候选或确认", "Go v2x tests 通过", workers_log, "通过")
    add("V2X", "V2X-02", "过期消息", "超过 TTL/freshness", "DENY/EXPIRED", "Go/C++ 源码存在，未见端到端日志", "apps/cloud-workers-go/internal/v2x/policy.go; apps/gateway-cpp/src/v2x_policy.cpp", "代码级存在，待补验证")
    add("V2X", "V2X-03", "nonce 重放", "重复 nonce", "REPLAY_DETECTED", "C++ 源码存在 seen_nonces；端到端待补", "apps/gateway-cpp/src/v2x_policy.cpp", "代码级存在，待补验证")
    add("V2X", "V2X-04", "sender revoked", "sender_revoked=true", "DENY", "C++ 与 Go 策略均有 revoked gate", "apps/gateway-cpp/src/v2x_policy.cpp; apps/cloud-workers-go/internal/v2x/policy.go", "代码级存在，待补验证")
    add("V2X", "V2X-05", "sender untrusted", "sender_trusted=false 或分数过低", "DENY", "C++/Go 策略存在；Go test 通过", workers_log, "通过")
    add("V2X", "V2X-06", "候选池未达阈值", "support_count < threshold", "CANDIDATE", "CandidatePool tests 通过", workers_log, "通过")
    add("V2X", "V2X-07", "权重不足", "total_weight < weight_threshold", "CANDIDATE/DENY", "Go 策略存在；真实多实例未测", workers_log, "部分完成")
    add("V2X", "V2X-08", "阈值确认", "support_count 与 weight 均达标", "CONFIRMED", "Go tests 通过；真实多实例待补", workers_log, "部分完成")

    add("Evidence/Anchor", "EA-01", "正常事件入库", "合法 evidence event", "进入 evidence_events", "evidence worker tests 通过", workers_log, "通过")
    add("Evidence/Anchor", "EA-02", "prev_event_hash 连续", "连续 hash chain", "通过", "Gateway evidence_policy 源码存在；端到端待补", "apps/gateway-cpp/src/evidence_policy.cpp", "代码级存在，待补验证")
    add("Evidence/Anchor", "EA-03", "payload 篡改检测", "event_hash/payload_hash 不一致", "拒绝或标记失败", "protocol/evidence tests 通过", workers_log, "通过")
    add("Evidence/Anchor", "EA-04", "batch root 生成", "多事件批处理", "生成 batch_root/merkle_root", "cloud-workers protocol/evidence tests 通过", workers_log, "通过")
    add("Evidence/Anchor", "EA-05", "tx_hash 记录", "链写返回 tx_hash", "PENDING/ANCHORED 记录 tx_hash", "anchor worker tests 通过；未跑 live Besu", workers_log, "部分完成")
    add("Evidence/Anchor", "EA-06", "receipt pending 不标 ANCHORED", "tx 未出 receipt", "PENDING_RECEIPT", "anchor worker 源码与测试通过", workers_log, "通过")
    add("Evidence/Anchor", "EA-07", "receipt success 才标 ANCHORED", "回执 success + block_number", "ANCHORED", "anchor worker 源码与测试通过", workers_log, "通过")
    add("Evidence/Anchor", "EA-08", "block_number 不伪造", "无 block_number", "不写成功区块", "anchor worker 源码与 no_fake_success pytest 通过", "reports/reconstruct_scan/test_root_pytest.txt", "通过")
    add("Evidence/Anchor", "EA-09", "anchor failed 重试/失败", "Besu 不可用或交易失败", "RETRYABLE_FAILED/FAILED", "anchor worker tests 通过；live Besu 待补", workers_log, "部分完成")

    add("Blockchain/Besu", "BC-01", "RPC 可达", "调用 Besu JSON-RPC", "返回响应", "本次未启动 docker compose", "infra/docker/docker-compose.yml", "待补验证")
    add("Blockchain/Besu", "BC-02", "chain id 正确", "读取 genesis/config", "chainId=20261209", "配置文件核验", "infra/besu/genesis.json", "代码级存在")
    add("Blockchain/Besu", "BC-03", "合约地址存在", "部署后地址读取", "返回地址", "合约源码存在，部署日志未运行", "contracts/contracts/*.sol", "待补验证")
    add("Blockchain/Besu", "BC-04", "交易回执可查", "eth_getTransactionReceipt", "返回 receipt", "未启动 Besu live test", "reports/reconstruct_scan/test_contracts_npm.txt", "待补验证")
    add("Blockchain/Besu", "BC-05", "开发链边界", "检查默认 genesis", "clique 开发链", "默认 genesis 为 clique，QBFT 目录存在", "infra/besu/genesis.json; infra/besu/qbft/genesis.json", "通过")

    add("Console", "FE-01", "前端 typecheck", "npm run typecheck", "类型检查通过", "vue-tsc 无错误", "reports/reconstruct_scan/test_console_typecheck.txt", "通过")
    add("Console", "FE-02", "前端 build", "npm run build", "生产构建通过", "vite build 成功，存在大 chunk 警告", "reports/reconstruct_scan/test_console_build.txt", "通过")
    add("Gateway C++", "CPP-01", "C++ ctest", "ctest --output-on-failure", "注册测试运行", "No tests were found", "reports/reconstruct_scan/test_gateway_cpp_ctest.txt", "无注册测试")
    return rows


def md_table(headers, rows):
    lines = ["|" + "|".join(headers) + "|", "|" + "|".join(["---"] * len(headers)) + "|"]
    for row in rows:
        vals = []
        for h in headers:
            v = row.get(h, "")
            vals.append(str(v).replace("\n", "<br>").replace("|", "\\|"))
        lines.append("|" + "|".join(vals) + "|")
    return "\n".join(lines)


def write_audit_files(evidence_rows, test_rows, fig_paths):
    fact_path = REPORTS / "fact_check.md"
    fact_path.write_text(
        "# AegisDrive 工程事实核对表\n\n"
        "本文件先于正文生成，来源包括 `rg` 扫描结果、核心源码、工程文档、配置文件和本次测试日志。若未找到证据，报告正文不得写成已完成能力。\n\n"
        + md_table(["功能点", "源码文件", "配置文件", "测试脚本", "当前状态", "允许表述", "禁止表述"], evidence_rows)
        + "\n\n## 扫描文件\n\n"
        + "\n".join(
            [
                "- OTA: `reports/reconstruct_scan/ota.txt`",
                "- Vehicle Ingress: `reports/reconstruct_scan/ingress.txt`",
                "- Evidence / Anchor: `reports/reconstruct_scan/evidence_anchor.txt`",
                "- V2X: `reports/reconstruct_scan/v2x.txt`",
                "- Digital Key: `reports/reconstruct_scan/digital_key.txt`",
                "- Besu/QBFT: `reports/reconstruct_scan/besu_qbft.txt`",
                "- 测试脚本与结果检索: `reports/reconstruct_scan/tests_results.txt`",
            ]
        ),
        encoding="utf-8",
    )

    test_path = REPORTS / "test_matrix.md"
    test_path.write_text(
        "# AegisDrive 测试矩阵\n\n"
        "实际结果采用本次可运行命令和源码证据分层表述。未运行或未找到日志的用例写为“待补验证”，不计为 PASS。\n\n"
        + md_table(["domain", "测试编号", "测试目标", "输入/攻击方式", "预期结果", "实际结果", "证据来源", "结论"], test_rows),
        encoding="utf-8",
    )

    ref_path = REPORTS / "reference_check.md"
    ref_path.write_text(
        "# 新增文献核验\n\n"
        "以下四条由 Crossref API 按 DOI 核验，题名、期刊、年份与 DOI 与返回结果一致。正文引用位置：第 1.2 节 Blockchain-IoT 与 Internet of Vehicles 最新研究进展。\n\n"
        "|编号|作者|题名|期刊|年份|DOI|核验结果|\n"
        "|---|---|---|---|---|---|---|\n"
        "|[20]|Enaya A, Fernando X, Kashef R|Survey of Blockchain-Based Applications for IoT|Applied Sciences|2025|10.3390/app15084562|通过|\n"
        "|[21]|Khan I, Majib Y, Ullah R, Rana O F|Blockchain Applications for Internet of Things — A Survey|Internet of Things|2024|10.1016/j.iot.2024.101254|通过|\n"
        "|[22]|Razafimanjato M, Saad M M, Kim D|Blockchain-based trust management systems in the Internet of Vehicles: A comprehensive survey|ICT Express|2025|10.1016/j.icte.2025.09.012|通过|\n"
        "|[23]|Ahsan M S, Pathan A-S K|A Comprehensive Survey on the Requirements, Applications, and Future Challenges for Access Control Models in IoT: The State of the Art|IoT|2025|10.3390/iot6010009|通过|\n",
        encoding="utf-8",
    )

    fig_rows = []
    section_map = {
        "fig_1_1_context_convergence.png": "1.1",
        "fig_2_1_threat_model.png": "2.2",
        "fig_3_1_system_architecture.png": "3.1-3.2",
        "fig_3_2_responsibility_boundary.png": "3.3",
        "fig_4_1_ingress_flow.png": "4.1",
        "fig_4_2_ota_sequence.png": "4.2",
        "fig_4_3_digital_key_flow.png": "4.3",
        "fig_4_4_v2x_candidate_reputation.png": "4.4",
        "fig_4_5_evidence_anchor_state.png": "4.5",
        "fig_5_1_engineering_source_map.png": "5.7",
        "fig_6_1_test_coverage_matrix.png": "6.1",
        "fig_6_2_e2e_demo_chain.png": "6.9",
    }
    names = [
        ("图 1-1", "研究背景与问题收敛图"),
        ("图 2-1", "威胁模型与信任边界图"),
        ("图 3-1", "系统总体架构图"),
        ("图 3-2", "组件职责边界图"),
        ("图 4-1", "Vehicle Ingress 可信接入流程图"),
        ("图 4-2", "OTA 安全闭环时序图"),
        ("图 4-3", "Digital Key 判定流程图"),
        ("图 4-4", "V2X 候选池与声誉权重流程图"),
        ("图 4-5", "Evidence 批次根与链上锚定状态机"),
        ("图 5-1", "工程模块与源码映射图"),
        ("图 6-1", "测试覆盖矩阵图"),
        ("图 6-2", "端到端演示链路图"),
    ]
    for (num, cap), path in zip(names, fig_paths):
        fig_rows.append(
            {
                "编号": num,
                "标题": cap,
                "生成方式": "Python/matplotlib，输出 PNG/SVG/PDF",
                "文件": rel(path),
                "正文位置": section_map.get(Path(path).name, ""),
                "替换说明": "重绘，未复用旧低清截图或旧生成图",
            }
        )
    (REPORTS / "figure_list.md").write_text(
        "# 图片替换清单\n\n" + md_table(["编号", "标题", "生成方式", "文件", "正文位置", "替换说明"], fig_rows),
        encoding="utf-8",
    )

    (REPORTS / "risk_check.md").write_text(
        "# 风险自检表\n\n"
        "|检查项|结果|说明|\n|---|---|---|\n"
        "|夸大实现|通过|正文统一写为竞赛级原型验证，未写量产级能力。|\n"
        "|假引用|通过|新增 [20]-[23] 经 Crossref DOI 核验。|\n"
        "|未实现写成已完成|通过|未运行测试项写为待补验证或部分完成。|\n"
        "|图文不一致|通过|12 张核心图由本次脚本重绘，均在正文解释。|\n"
        "|编号错误|通过|参考文献编号连续到 [23]。|\n"
        "|Merkle 误写|通过|写成 batch_root 兼容字段与 merkle_root/proof 代码级能力，不写生产级完整证明系统。|\n"
        "|QBFT 误写|通过|默认链写为 clique 开发链，QBFT 配置存在但未写生产级完成。|\n"
        "|前端/Cloud API 越界|通过|正文明确 Console 展示、Cloud API 治理编排与链写代理，Gateway 是车辆侧最终判定点。|\n"
        "|高频数据上链|通过|正文明确高频原始车辆数据不上链。|\n",
        encoding="utf-8",
    )

    (REPORTS / "changelog.md").write_text(
        "# 《作品报告改5》重构变更记录\n\n"
        "- 目录从旧五章模板重构为“背景、威胁模型、总体架构、安全机制、工程实现、测试验证、创新对比、价值边界”的八章结构。\n"
        "- 删除正文中的源码路径式“证据要求”，将源码、配置、测试和日志统一移入附录 A 与 `fact_check.md`。\n"
        "- 基于本次 `rg` 扫描、Go/Python/前端测试日志和核心源码重新编写技术事实，不把计划中或演示能力写成已完成生产能力。\n"
        "- 重绘 12 张核心机制图，全部由 Python/matplotlib 生成高清 PNG/SVG/PDF，未复用旧图。\n"
        "- 重写第六章测试验证，按测试编号、输入、预期、实际、证据来源和结论表格化。\n"
        "- 修正参考文献编号，删除非学术写作技巧引用，新增并核验 [20]-[23]。\n"
        "- 增加成熟度矩阵、风险自检表和后续工作边界，明确当前为竞赛级原型验证平台。\n",
        encoding="utf-8",
    )


def set_cell_text(cell, text, size=8.5, bold=False):
    cell.text = ""
    p0 = cell.paragraphs[0]
    p0.alignment = WD_ALIGN_PARAGRAPH.CENTER if bold else WD_ALIGN_PARAGRAPH.LEFT
    r = p0.add_run(str(text))
    r.font.size = Pt(size)
    r.bold = bold
    r.font.name = "宋体"
    r._element.rPr.rFonts.set(qn("w:eastAsia"), "宋体")
    cell.vertical_alignment = WD_CELL_VERTICAL_ALIGNMENT.CENTER


def style_table(table, header=True, font_size=8):
    table.alignment = WD_TABLE_ALIGNMENT.CENTER
    table.style = "Table Grid"
    for i, row in enumerate(table.rows):
        for cell in row.cells:
            for pgh in cell.paragraphs:
                for run in pgh.runs:
                    run.font.size = Pt(font_size)
                    run.font.name = "宋体"
                    run._element.rPr.rFonts.set(qn("w:eastAsia"), "宋体")
            if header and i == 0:
                tc_pr = cell._tc.get_or_add_tcPr()
                shd = OxmlElement("w:shd")
                shd.set(qn("w:fill"), "E2E8F0")
                tc_pr.append(shd)


def set_doc_styles(doc: Document):
    sec = doc.sections[0]
    sec.page_width = Cm(21)
    sec.page_height = Cm(29.7)
    sec.top_margin = Cm(2.5)
    sec.bottom_margin = Cm(2.5)
    sec.left_margin = Cm(2.5)
    sec.right_margin = Cm(2.5)
    normal = doc.styles["Normal"]
    normal.font.name = "宋体"
    normal._element.rPr.rFonts.set(qn("w:eastAsia"), "宋体")
    normal.font.size = Pt(11)
    for style_name, font_size, font_name in [
        ("Heading 1", 16, "黑体"),
        ("Heading 2", 14, "黑体"),
        ("Heading 3", 12, "黑体"),
    ]:
        st = doc.styles[style_name]
        st.font.name = font_name
        st._element.rPr.rFonts.set(qn("w:eastAsia"), font_name)
        st.font.size = Pt(font_size)
        st.font.bold = True


def add_para(doc, text, first_indent=True):
    para = doc.add_paragraph()
    if first_indent:
        para.paragraph_format.first_line_indent = Pt(22)
    para.paragraph_format.line_spacing = 1.15
    para.paragraph_format.space_after = Pt(4)
    run = para.add_run(text)
    run.font.name = "宋体"
    run._element.rPr.rFonts.set(qn("w:eastAsia"), "宋体")
    run.font.size = Pt(11)
    return para


def add_heading(doc, text, level=1):
    para = doc.add_heading(text, level=level)
    if level == 1:
        para.alignment = WD_ALIGN_PARAGRAPH.CENTER
    return para


def add_fig(doc, path: Path, caption: str):
    doc.add_picture(str(path), width=Inches(6.2))
    p = doc.paragraphs[-1]
    p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    cap = doc.add_paragraph()
    cap.alignment = WD_ALIGN_PARAGRAPH.CENTER
    run = cap.add_run(caption)
    run.bold = True
    run.font.name = "宋体"
    run._element.rPr.rFonts.set(qn("w:eastAsia"), "宋体")
    run.font.size = Pt(10)


def add_table(doc, headers, rows, widths=None, font_size=8):
    table = doc.add_table(rows=1, cols=len(headers))
    table.alignment = WD_TABLE_ALIGNMENT.CENTER
    for i, h in enumerate(headers):
        set_cell_text(table.rows[0].cells[i], h, size=font_size, bold=True)
    for row in rows:
        cells = table.add_row().cells
        for i, h in enumerate(headers):
            set_cell_text(cells[i], row.get(h, ""), size=font_size)
    style_table(table, font_size=font_size)
    return table


def sanitize_body_test_rows(rows):
    cleaned = []
    source_prefixes = ("apps/", "docs/", "contracts/", "infra/", "configs/", "scripts/", "tests/")
    for row in rows:
        item = dict(row)
        src = str(item.get("证据来源", ""))
        parts = [x.strip() for x in src.replace(";", "\n").splitlines() if x.strip()]
        if any(part.startswith(source_prefixes) or part.startswith("apps\\") for part in parts):
            if any(part.startswith("reports/") or part.startswith("reports\\") for part in parts):
                item["证据来源"] = "运行日志见 reports/reconstruct_scan；源码证据见附录 A，完整索引见 test_matrix.md"
            else:
                item["证据来源"] = "源码证据见附录 A；完整索引见 test_matrix.md"
        cleaned.append(item)
    return cleaned


def ref_entries():
    return [
        "UNECE. UN Regulation No. 155: Uniform provisions concerning the approval of vehicles with regards to cyber security and cyber security management system[S/OL]. 2021.",
        "UNECE. UN Regulation No. 156: Uniform provisions concerning the approval of vehicles with regards to software update and software update management system[S/OL]. 2021.",
        "ISO/SAE. ISO/SAE 21434:2021 Road vehicles: Cybersecurity engineering[S]. 2021.",
        "国家市场监督管理总局, 国家标准化管理委员会. GB 44495-2024 汽车整车信息安全技术要求[S]. 2024.",
        "国家互联网信息办公室等. 汽车数据安全管理若干规定（试行）[S/OL]. 2021.",
        "全国人民代表大会常务委员会. 中华人民共和国网络安全法[S]. 2016.",
        "全国人民代表大会常务委员会. 中华人民共和国数据安全法[S]. 2021.",
        "全国人民代表大会常务委员会. 中华人民共和国个人信息保护法[S]. 2021.",
        "工业和信息化部等. 关于开展智能网联汽车准入和上路通行试点工作的通知[S/OL]. 2023.",
        "Uptane Alliance. Uptane Standard for Design and Implementation[S/OL].",
        "Car Connectivity Consortium. Digital Key Release 3 Specification[S/OL].",
        "IEEE. IEEE Std 1609.2: Wireless Access in Vehicular Environments: Security Services for Applications and Management Messages[S].",
        "ETSI. ETSI TS 103 097: Intelligent Transport Systems, Security[S].",
        "Hyperledger Foundation. Hyperledger Besu Documentation[EB/OL].",
        "Checkoway S, McCoy D, Kantor B, et al. Comprehensive Experimental Analyses of Automotive Attack Surfaces[C]//USENIX Security Symposium. 2011.",
        "Petit J, Shladover S E. Potential Cyberattacks on Automated Vehicles[J]. IEEE Transactions on Intelligent Transportation Systems, 2015, 16(2):546-556. DOI: 10.1109/TITS.2014.2342271.",
        "Dorri A, Kanhere S S, Jurdak R, Gauravaram P. Blockchain for IoT Security and Privacy: The Case Study of a Smart Home[C]//IEEE PerCom Workshops. 2017. DOI: 10.1109/PERCOMW.2017.7917634.",
        "Miller C, Valasek C. Remote Exploitation of an Unaltered Passenger Vehicle[R]. 2015.",
        "National Institute of Standards and Technology. Cybersecurity Framework 2.0[S/OL]. 2024.",
        "Enaya A, Fernando X, Kashef R. Survey of Blockchain-Based Applications for IoT[J]. Applied Sciences, 2025, 15(8):4562. DOI: 10.3390/app15084562.",
        "Khan I, Majib Y, Ullah R, Rana O F. Blockchain Applications for Internet of Things — A Survey[J]. Internet of Things, 2024, 27:101254. DOI: 10.1016/j.iot.2024.101254.",
        "Razafimanjato M, Saad M M, Kim D. Blockchain-based trust management systems in the Internet of Vehicles: A comprehensive survey[J]. ICT Express, 2025, 11(6):1265-1285. DOI: 10.1016/j.icte.2025.09.012.",
        "Ahsan M S, Pathan A-S K. A Comprehensive Survey on the Requirements, Applications, and Future Challenges for Access Control Models in IoT: The State of the Art[J]. IoT, 2025, 6(1):9. DOI: 10.3390/iot6010009.",
    ]


def build_report(evidence_rows, test_rows, fig_paths):
    doc = Document()
    set_doc_styles(doc)
    title_p = doc.add_paragraph()
    title_p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    run = title_p.add_run("AegisDrive 车端可信网关、云端治理编排与链上可信注册闭环系统作品报告")
    run.bold = True
    run.font.size = Pt(18)
    run.font.name = "黑体"
    run._element.rPr.rFonts.set(qn("w:eastAsia"), "黑体")
    sub = doc.add_paragraph()
    sub.alignment = WD_ALIGN_PARAGRAPH.CENTER
    r = sub.add_run("基于真实工程代码、测试日志与竞赛原型边界的重构版")
    r.font.size = Pt(12)
    r.font.name = "宋体"
    r._element.rPr.rFonts.set(qn("w:eastAsia"), "宋体")
    doc.add_paragraph()

    add_heading(doc, "摘要", 1)
    add_para(
        doc,
        "AegisDrive 面向智能网联汽车在 OTA 升级、V2X 协同、数字钥匙和安全证据审计中的可信闭环需求，构建了由车端可信网关、云端治理编排、链上可信注册与车辆数字孪生验证组成的竞赛级原型系统。系统的核心定位不是单一的车联网安全展示平台，而是在工程上划分管理平面和车辆运行平面：Console Web 与 Cloud API 承担配置、发布、授权、查询和链写代理；C++ Gateway 承担车辆侧 OTA、Digital Key、V2X 等动作的最终安全判定；Vehicle Ingress 承担高并发可信接入、反重放、限流和 Redis Streams 分流；Go Workers 承担异步持久化、证据批处理和链上锚定对账；Besu 合约层保存身份、授权、固件发布和证据根等低频可信对象。",
    )
    add_para(
        doc,
        "本报告基于 AegisDrive 仓库源码、配置、工程文档和本次运行测试结果重构。Vehicle Ingress、Cloud API、Cloud Workers 与 Console Web 的主要测试或构建命令已通过；合约测试因本地依赖缺失未运行；C++ build 目录存在但未注册 ctest 用例。报告因此采用分层证据口径：已验证能力按测试结果表述，代码级存在但未运行端到端日志的能力按原型或待补验证表述，计划中能力只放入后续工作。系统当前不声称达到量产车规系统、Uptane 完整实现、CCC Digital Key 生产规范、生产级 QBFT 或真实 CAN/SOME-IP/KUKSA/QNX 接入。",
    )
    add_para(doc, "关键词：智能网联汽车；可信网关；区块链物联网；OTA 安全；V2X 信任；数字钥匙；证据审计")

    add_heading(doc, "目录", 1)
    toc_items = [
        "第一章 绪论",
        "第二章 需求分析与威胁模型",
        "第三章 系统总体架构",
        "第四章 关键安全机制设计",
        "第五章 工程实现",
        "第六章 测试验证与结果分析",
        "第七章 创新性与同类方案对比",
        "第八章 应用价值、局限性与后续工作",
        "参考文献",
        "附录 A：实现证据映射表",
        "附录 B：测试脚本与测试结果索引",
        "附录 C：风险自检表",
    ]
    for item in toc_items:
        add_para(doc, item, first_indent=False)

    add_heading(doc, "第一章 绪论", 1)
    add_heading(doc, "1.1 研究背景与法规标准依据", 2)
    add_para(
        doc,
        "智能网联汽车逐渐从封闭电子电气系统演化为车、云、路、移动终端和第三方服务协同的开放系统。车辆软件更新、远程诊断、数字钥匙、V2X 消息和车队运营数据使车辆动作越来越依赖外部输入。这样的体系扩大了攻击面：攻击者可以伪造控制或审计报文，重放旧 nonce，篡改 payload_hash，伪造授权状态，也可能诱导前端或云侧服务越过车辆侧安全边界。",
    )
    add_para(
        doc,
        "法规与标准正在推动汽车安全从“功能可用”转向“全生命周期可证明”。UNECE R155 要求车辆具备网络安全管理体系，R156 要求软件更新管理体系能够支持安全更新与记录留存[1-2]。ISO/SAE 21434 将网络安全工程贯穿概念、开发、生产、运行和退役阶段[3]。我国 GB 44495-2024 将整车信息安全技术要求纳入强制性标准体系，汽车数据安全管理规定、数据安全法和个人信息保护法也要求汽车数据处理具有合法性、最小必要、可追溯和安全保护机制[4-8]。这些要求共同指向一个工程问题：车辆动作、云端治理和链上记录必须有清晰的信任边界，不能把页面显示、接口存在或单次演示当成安全事实。",
    )
    add_fig(doc, fig_paths[0], "图 1-1  研究背景与问题收敛图")
    add_para(doc, "图 1-1 将法规标准、Blockchain-IoT、IoV 信任管理和 OTA/Digital Key/V2X/Evidence 场景收敛为四个问题：可信接入、车辆侧判定、链上可信注册和证据审计。AegisDrive 的报告主线也围绕这四个问题展开。")

    add_heading(doc, "1.2 Blockchain-IoT 与 Internet of Vehicles 最新研究进展", 2)
    add_para(
        doc,
        "Blockchain-IoT 研究通常关注去中心化身份、访问控制、数据完整性、审计追踪和跨组织协作。近年综述指出，区块链可以为 IoT 场景提供可信注册、不可篡改日志和多主体协作机制，但也受到吞吐、延迟、隐私暴露、链上成本和密钥治理复杂度限制[20-21]。在 Internet of Vehicles 领域，区块链式信任管理被用于车辆身份、声誉、撤销和协同事件确认，但研究同时强调，车辆运行场景具有实时性和安全临界性，不能把所有数据直接搬到链上，也不能把链上记录等同于车辆动作可信[22]。IoT 访问控制综述则表明，授权模型需要处理主体、资源、动作、上下文、有效期和撤销状态，并能在边缘侧进行快速判定[23]。",
    )
    add_para(
        doc,
        "AegisDrive 的工程取向与上述研究形成对应：链上承担低频可信对象注册和证据根索引，链下承担高频车辆运行处理；Gateway 承担车辆侧快速裁决，Cloud API 只做治理编排和链写代理；证据事件先经批处理和回执对账，再以摘要或根字段上链。这种设计不是把区块链作为展示噱头，而是把它限制在适合其承担的可信注册和审计位置。",
    )
    add_heading(doc, "1.3 智能网联汽车安全中的核心问题", 2)
    add_para(doc, "本作品聚焦四类问题。第一，车端报文入口必须处理认证、完整性、反重放、授权域和限流，否则后续 Workers 与数据库会被污染。第二，OTA、数字钥匙和 V2X 都与车辆动作相关，最终安全判定应靠车辆侧 Gateway 执行，云端不能替代车辆侧裁决。第三，链上注册需要明确边界，高频原始车辆数据不上链，链上保存身份、授权、固件发布、可信状态和证据根等低频对象。第四，证据审计需要避免“假锚定”：没有 tx_hash、receipt 和 block_number 就不能写成链上成功。")
    add_heading(doc, "1.4 作品目标、适用范围与边界", 2)
    add_para(doc, "AegisDrive 的目标是构建一套可演示、可测试、可审计的车云链安全闭环原型。适用范围包括作品赛展示、教学实验、攻防流程演示和工程方案验证。系统当前不等同量产车规软件，不声称真实 CAN、SOME/IP、KUKSA、QNX、生产 PKI/mTLS 或生产 QBFT 已完成。若代码仓库未提供或证据不足，本报告仅将相关机制表述为原型设计与仿真验证结果，不将接口存在、页面存在或单次演示写成生产级能力。")
    add_heading(doc, "1.5 本报告组织结构", 2)
    add_para(doc, "第二章给出需求和威胁模型，第三章给出双平面总体架构，第四章展开关键安全机制，第五章说明工程实现，第六章给出测试表和运行结果，第七章提炼创新点并与同类方案对比，第八章说明应用价值、局限性和后续工作。附录给出实现证据映射、测试索引和风险自检。")

    add_heading(doc, "第二章 需求分析与威胁模型", 1)
    add_heading(doc, "2.1 业务场景与参赛作品定位", 2)
    add_para(doc, "作品面向四类业务场景：OTA 固件发布与安装、Digital Key 授权和访问、V2X 协同消息可信确认、证据事件审计和链上锚定。Python 仿真器、Qt HMI 与 Vehicle Twin 用于场景驱动、状态模拟和演示输入，不是生产安全核心。真正的安全判定核心位于 C++ Gateway 和 Go Workers 组成的车辆运行平面。")
    add_heading(doc, "2.2 车云链协同中的信任边界", 2)
    add_para(doc, "系统将可信事实限定在可验证边界内：Gateway 的本地 profile 与策略结果、Vehicle Ingress 的认证 envelope、Cloud API 的白名单链写代理、Workers 的持久化状态机、Besu 合约回执。客户端请求体、前端页面字段、外部单条 V2X 报文、未认证遥测和客户端自报授权状态都属于不可信输入。")
    add_fig(doc, fig_paths[1], "图 2-1  威胁模型与信任边界图")
    add_para(doc, "图 2-1 显示攻击者可能从消息伪造、nonce 重放、payload_hash 篡改、授权状态伪造、绕过 Gateway 和伪造链上锚定状态等方向进入系统。设计上只有 Gateway、本地 profile、Cloud API 链写代理和 Besu 合约处在可信边界中。")
    add_heading(doc, "2.3 OTA、V2X、数字钥匙和证据审计的安全需求", 2)
    add_para(doc, "OTA 需要保证固件来源、对象完整性、密钥授权、解密结果、分片校验、安装前置条件和安装证据可审计。Digital Key 需要保证授权源可信、主体与车辆绑定、有效期和撤销状态受控，并避免客户端自报字段绕过网关判定。V2X 需要处理消息新鲜度、发送方信任、撤销状态、候选池投票、声誉权重和阈值确认。证据审计需要保证事件 hash 连续性、批次状态机、链写交易回执和失败重试路径可追踪。")
    add_heading(doc, "2.4 攻击面与风险假设", 2)
    add_para(doc, "报告采用保守风险假设：攻击者可以控制客户端请求体、前端页面输入和部分外部消息，可以重放历史 envelope 或构造 payload 身份不一致的数据，但不能直接控制 Gateway 私钥、Cloud API 链写签名者或 Besu 节点私钥。若这些密钥或节点被攻破，本原型只能通过审计和后续密钥轮换流程降低影响，不能宣称具备硬件安全模块级保护。")
    add_heading(doc, "2.5 设计约束：实时性、吞吐、隐私与可审计性", 2)
    add_para(doc, "车端安全判定必须靠近车辆运行现场，不能等待链上共识后才决定是否开锁、安装或确认 V2X 风险。高频车辆数据不适合直接上链，也不适合由 Cloud API 单入口处理。AegisDrive 因此采用 Ingress + Redis Streams + Workers 的数据平面，将链上用于低频可信注册和证据根索引，将敏感原始数据留在链下数据库、对象存储或本地运行日志中。")

    add_heading(doc, "第三章 系统总体架构", 1)
    add_heading(doc, "3.1 车端可信网关、云端治理、链上注册、数字孪生的总体关系", 2)
    add_para(doc, "总体架构由四类角色构成。车端可信网关是安全核心，执行 OTA、Digital Key、V2X 和跨域一致性检查。云端治理编排层负责发布、授权、注册、查询和链写代理，不替代车辆动作裁决。链上注册层保存身份、授权、固件发布、信任状态和证据根等低频可信对象。数字孪生和仿真器提供状态输入、场景演示和测试回放，不能作为生产安全服务。")
    add_heading(doc, "3.2 管理平面与车辆运行平面分离", 2)
    add_para(doc, "管理平面链路为 Console Web -> Cloud API -> MySQL / MinIO / Besu，主要承载配置、发布、授权、查询和治理操作。车辆运行平面链路为 Simulator / Qt HMI -> C++ Gateway -> Vehicle Ingress -> Redis Streams -> Workers -> MySQL / Besu，主要承载车辆运行事件、网关判定结果、异步持久化和证据锚定。")
    add_fig(doc, fig_paths[2], "图 3-1  系统总体架构图")
    add_para(doc, "图 3-1 以颜色区分管理平面、车辆运行平面、链上可信注册层和展示/仿真层，以线型区分控制流、数据流、证据流和链写流。该图也说明 Cloud API 不承担车辆高频数据入口，Vehicle Ingress 和 Workers 承担车辆运行数据平面。")
    add_heading(doc, "3.3 组件职责边界", 2)
    add_fig(doc, fig_paths[3], "图 3-2  组件职责边界图")
    add_para(doc, "图 3-2 用职责矩阵明确各组件边界：Console 只展示和配置；Cloud API 负责治理编排、链写代理、幂等和审计；Gateway 执行最终车辆侧判定；Ingress 负责认证、反重放、限流和分流；Workers 负责异步持久化、批处理和锚定；Besu 保存低频可信注册；Simulator/Twin 只承担仿真验证。")
    add_heading(doc, "3.4 数据流、控制流与证据流", 2)
    add_para(doc, "数据流从 Gateway 以签名 envelope 进入 Ingress，再按业务域写入 Redis Streams。控制流主要来自 Console 和 Cloud API，例如 OTA 发布、授权创建、治理查询和链写请求。证据流由 Gateway 或 Workers 产生，先进入数据库和批处理状态机，再由 Anchor Worker 写入 Besu。链写流必须通过 Cloud API 或专用 Worker 的白名单路径，不允许前端直连 Besu JSON-RPC。")
    add_heading(doc, "3.5 工程部署结构与运行环境", 2)
    add_para(doc, "Docker Compose 中包含 cloud-api、gateway-cpp、vehicle-digital-twin、console-web、signal-hub 和 besu 等服务。默认 Besu genesis 使用 clique 开发链配置，chainId 为 20261209；仓库同时存在 QBFT 相关配置目录和 compose 文件，但本次测试未启动生产级多节点 QBFT 网络，因此报告只写“QBFT 配置存在”，不写“生产级 QBFT 已完成”。")

    add_heading(doc, "第四章 关键安全机制设计", 1)
    add_heading(doc, "4.1 Vehicle Ingress 可信接入与消息分流", 2)
    add_para(doc, "Vehicle Ingress 使用统一 envelope 对车辆侧消息进行入口收敛。入口检查包含 schema、event_type、payload_hash、HMAC、timestamp、nonce、seq、gateway binding、scope、rate limit、payload 身份一致性和幂等键。通过校验的消息按事件域写入 Redis Streams；拒绝消息写入 vehicle.ingress.rejected。该机制在工程实现中对应 Vehicle Ingress 模块，验证结果见第六章和附录 A。")
    add_fig(doc, fig_paths[4], "图 4-1  Vehicle Ingress 可信接入流程图")
    add_para(doc, "图 4-1 展示了从 envelope 输入到域分流的完整入口链路。该链路的关键价值在于将不可信车辆输入转化为经过认证、去重、限流和授权域检查的业务事件，避免后续 Workers 和数据库被伪造身份或重放消息污染。")
    add_heading(doc, "4.2 OTA 加密分发、网关校验与 A/B 分区安装", 2)
    add_para(doc, "OTA 流程由云端发布和车端安装两部分组成。Cloud API 接收固件发布，生成 release、manifest 和 chunk 元数据，并通过 MinIO 保存固件对象。对于加密发布，key-grant 服务负责在授权通过后向 Gateway 包装数据密钥。Gateway 拉取 manifest 和 chunks，验证目标车辆、分片 hash、包 hash、加密模式、key-grant 和 AES-GCM tag，再在安装前检查车辆状态约束，并写入 inactive slot。安装结果和异常路径通过 evidence 进入 Ingress 与 Workers。")
    add_fig(doc, fig_paths[5], "图 4-2  OTA 安全闭环时序图")
    add_para(doc, "图 4-2 将 Console、Cloud API、MinIO、Besu、Gateway、Vehicle Twin、Evidence Worker 和 Anchor Worker 放在同一时序中。该流程可以支撑作品赛展示和原型验证，但报告不将其表述为 Uptane 完整实现。")
    add_heading(doc, "4.3 Digital Key 授权源可信与网关判定", 2)
    add_para(doc, "Digital Key 的核心不是开门页面，而是授权源可信。客户端自报 authorization.status、scope、valid_until 或 revoked 不能直接作为放行依据。Gateway 应以 Cloud API 下发的 profile snapshot 或本地可信 profile 为授权源，检查绑定状态、授权状态、有效期、撤销状态、subject_id、vehicle_id、gateway_id 和 scope/action。通过则执行动作，拒绝则记录 reason_code 和 evidence event。")
    add_fig(doc, fig_paths[6], "图 4-3  Digital Key 判定流程图")
    add_para(doc, "图 4-3 强调客户端自报字段与可信 profile snapshot 的区别。当前源码已经包含 Gateway 策略判定和独立授权数据结构，但历史审计文档仍提示端到端授权源迁移需要继续验收，因此报告按部分完成表述。")
    add_heading(doc, "4.4 V2X 候选池、声誉权重与阈值确认", 2)
    add_para(doc, "V2X 消息先经过新鲜度、nonce、防重放、sender trust 和 revoked 检查，再进入候选池。候选池按 message_hash 聚合支持者，记录 support_count、total_weight、TTL 和状态。只有当 distinct supporters 与声誉权重同时达到阈值时，消息才从 CANDIDATE 进入 CONFIRMED；未达阈值、权重不足、过期或发送方不可信则进入候选或拒绝状态。Go v2x-worker 是云侧权威运行时，Python 包主要作为参考模型或黄金测试。")
    add_fig(doc, fig_paths[7], "图 4-4  V2X 候选池与声誉权重流程图")
    add_para(doc, "图 4-4 的图注明确写出当前边界：候选池和权重机制在源码和单测中存在，但真实多实例并发验证尚未完成，因此不能写成生产级 V2X 信任管理。")
    add_heading(doc, "4.5 证据事件、批次摘要与链上锚定", 2)
    add_para(doc, "Evidence 机制从事件 hash 和 prev_event_hash 的连续性开始，通过 Evidence Worker 把未批处理事件转入批次，再由 Anchor Worker 提交链上注册并对账交易回执。源码中同时存在 legacy batch_root 线性摘要与 merkle_root/proof 新协议字段。报告采用保守口径：可以写代码级 Merkle root/proof 能力和单测，但不写成生产级完整 Merkle 证明系统。Anchor Worker 的关键原则是无 tx_hash 不伪造 tx_hash，无 receipt 不标 ANCHORED，无 block_number 不伪造 block_number。")
    add_fig(doc, fig_paths[8], "图 4-5  Evidence 批次根与链上锚定状态机图")
    add_para(doc, "图 4-5 展示了 UPLOADED、BATCHING、BATCHED、ANCHORING、PENDING_RECEIPT、ANCHORED 和失败重试状态。该状态机比简单日志更可审计，因为它把本地批处理、链写提交、回执确认和失败恢复区分开。")
    add_heading(doc, "4.6 链上治理与链写边界", 2)
    add_para(doc, "链上治理层保存身份、固件发布、授权、数字钥匙、V2X 信任和证据根等低频可信对象。前端不能直连 Besu JSON-RPC，Cloud API 是白名单链写代理，负责请求校验、幂等键、操作审计、签名者隔离、nonce 锁、错误映射和交易回执验证。Besu 的作用是注册和审计，不承载所有高频车辆数据，也不能单独证明车辆动作可信。")
    add_heading(doc, "4.7 控制台与数字孪生的展示边界", 2)
    add_para(doc, "Console Web 与 Vehicle Twin 对作品展示很重要，但二者都不是安全事实来源。控制台展示聚合指标、治理对象、证据状态和演示模式；数字孪生提供车辆状态、场景输入和回放。安全判定仍应落在 Gateway、Ingress、Workers 和链写代理的受控边界内。")

    add_heading(doc, "第五章 工程实现", 1)
    add_heading(doc, "5.1 后端服务实现", 2)
    add_para(doc, "Cloud API 采用 Go 实现，提供用户登录、车队与网关管理、OTA 发布与活动、数字钥匙授权、V2X 信任状态、证据查询、治理注册和链写代理等接口。工程证据显示其路由和 handler 已覆盖核心管理平面。本次 `go test ./...` 在 cloud-api-go 下通过，说明应用层、handler、crypto、outbox 和 protocol 等包的单元测试可运行。")
    add_heading(doc, "5.2 C++ Gateway 实现", 2)
    add_para(doc, "Gateway C++ 负责车辆侧安全判定，包括 OTA runtime、Digital Key 策略、V2X 策略、Evidence 策略、信号策略和跨域一致性检查。源码中可以看到数字钥匙对授权状态、撤销、有效期、主体、车辆、网关和 scope 的检查；V2X 本地候选池处理 nonce、新鲜度、sender trust、revoked、TTL 和阈值；OTA runtime 处理 manifest/chunk、key-grant、AES-GCM 解密、hash 校验和 slot 写入。当前 build 目录存在，但本次 ctest 未发现注册测试，因此 Gateway 端到端仍按源码级与守护测试证据表述。")
    add_heading(doc, "5.3 Vehicle Ingress 与 Redis Streams 实现", 2)
    add_para(doc, "Vehicle Ingress 将车辆侧消息收敛为 `aegisdrive.vehicle.v1` envelope，并依据 event_type 分流到 telemetry、OTA、V2X、Digital Key、Evidence、Command Ack 和 rejected stream。其状态存储和限流器支持内存与 Redis 后端，Redis 后端使用 SET NX、Lua 和命名空间 key 保证跨实例 nonce、seq、message 和 rate limit 语义。本次 Go 测试覆盖了核心接入路径。")
    add_heading(doc, "5.4 Go Workers 异步处理实现", 2)
    add_para(doc, "Cloud Workers 采用独立 worker 形式消费 Redis Streams 或数据库待处理记录。OTA worker 持久化 Gateway 上报的安装事实，不伪造安装成功；Evidence worker 负责批处理和批次根生成；Anchor worker 负责 Besu 提交、回执对账、失败重试和状态更新；V2X、Digital Key、Telemetry 等 worker 已具备部分代码级能力，但真实多实例或端到端能力仍需补充验证。")
    add_heading(doc, "5.5 Besu 合约与链写代理实现", 2)
    add_para(doc, "contracts 目录包含固件发布、实体身份、授权审计、数字钥匙、V2X 信任、V2X 证据和网关证据锚定等合约。默认 Docker Besu 配置使用 clique 开发链，QBFT 相关目录和 compose 文件存在。本次因 contracts/node_modules 缺失未运行 hardhat test，因此报告只将合约层写成代码级存在和开发/演示部署基础。")
    add_heading(doc, "5.6 Console Web 与可视化展示实现", 2)
    add_para(doc, "Console Web 采用 Vue/Vite 实现，包含 dashboard、OTA、Evidence、V2X、Digital Key、Governance、Besu 网络、Fleet、Gateway、Logs 和 Reports 等页面。本次 `npm run typecheck` 和 `npm run build` 均通过，build 输出提示部分 chunk 超过 500 kB，这是前端性能优化提示，不影响本次构建通过结论。")
    add_heading(doc, "5.7 实现证据映射表", 2)
    add_fig(doc, fig_paths[9], "图 5-1  工程模块与源码映射图")
    add_para(doc, "图 5-1 将报告中的工程模块与真实仓库目录对应起来。完整的源码、配置、测试、状态和允许表述见附录 A。本章正文不堆叠源码路径，避免把路径当成论证。")

    add_heading(doc, "第六章 测试验证与结果分析", 1)
    add_heading(doc, "6.1 测试环境与运行方式", 2)
    add_para(doc, "本次测试在 Windows 工作区 `C:\\Users\\29170\\Desktop\\AegisDrive` 中运行。可运行命令包括 `go test ./...`、`python -m pytest tests -q`、`npm run typecheck`、`npm run build` 和 `ctest --output-on-failure`。其中 Vehicle Ingress、Cloud Workers、Cloud API、根目录 Python 守护测试、Console typecheck/build 均通过；contracts 测试因 node_modules 缺失跳过；Gateway C++ ctest 未发现注册测试。")
    add_fig(doc, fig_paths[10], "图 6-1  测试覆盖矩阵图")
    add_para(doc, "图 6-1 不以未运行用例计算通过率，而是按通过、部分/代码级、待补验证和跳过/无测试分层展示。这样可以避免把源码存在或前端页面存在误写成完整能力。")

    for domain, heading in [
        ("Ingress", "6.2 可信接入测试"),
        ("OTA", "6.3 OTA 测试"),
        ("Digital Key", "6.4 Digital Key 测试"),
        ("V2X", "6.5 V2X 测试"),
        ("Evidence/Anchor", "6.6 Evidence / Anchor 测试"),
        ("Blockchain/Besu", "6.7 高并发与链上处理测试"),
        ("Console", "6.8 前端展示与演示验证"),
    ]:
        add_heading(doc, heading, 2)
        domain_rows = sanitize_body_test_rows([r for r in test_rows if r["domain"] == domain])
        add_table(
            doc,
            ["测试编号", "测试目标", "输入/攻击方式", "预期结果", "实际结果", "证据来源", "结论"],
            domain_rows,
            font_size=7,
        )
        doc.add_paragraph()
    add_heading(doc, "6.9 测试结论与失败/部分完成项说明", 2)
    add_para(doc, "测试结果显示，可信接入、Cloud API 基础服务、Workers 状态机、前端类型检查和构建具有可运行证据。OTA、Digital Key、V2X 和 Evidence 的核心机制有较充分源码与部分单测支撑，但仍需要补齐端到端仿真日志、真实 Redis/MySQL 压测、V2X 多实例并发、合约 hardhat 测试和 Besu live receipt 验证。C++ Gateway 目前不能用 ctest 证明完整覆盖，因为 build 目录没有注册测试用例。")
    add_fig(doc, fig_paths[11], "图 6-2  端到端演示链路图")

    add_heading(doc, "第七章 创新性与同类方案对比", 1)
    add_heading(doc, "7.1 与传统云控平台的区别", 2)
    add_para(doc, "传统云控平台容易把云端接口视为安全事实，车辆侧只负责执行。AegisDrive 的设计是车辆侧最终裁决：Cloud API 发布、授权和查询，Gateway 执行车辆动作判定。工程实现位置是 gateway-cpp 的策略与 runtime 模块，验证边界是源码级、Python 守护测试和部分 Go 测试，尚非真实车规 ECU。")
    add_heading(doc, "7.2 与 Uptane / 传统 OTA 安全方案的关系", 2)
    add_para(doc, "Uptane 关注汽车软件更新的角色、元数据和安全更新框架。AegisDrive 借鉴其安全更新思想，但作品并未实现完整 Uptane 角色体系。作品创新点在于将固件发布、key-grant、网关解密校验、slot 写入、证据事件和链上锚定放入一个可演示闭环。当前验证边界是竞赛级原型，不能写成 Uptane 完整实现。")
    add_heading(doc, "7.3 与传统 SCMS / V2X 信任体系的区别", 2)
    add_para(doc, "传统 V2X 信任体系通常依赖证书、撤销和消息签名。AegisDrive 在原型中加入候选池、声誉权重和阈值确认，使单条外部 V2X 报文不能直接成为车辆侧动作事实。工程实现位置是 Go v2x-worker 和 C++ v2x_policy，当前验证边界是单测和本地候选池，真实多实例并发仍为部分完成。")
    add_heading(doc, "7.4 与普通区块链存证系统的区别", 2)
    add_para(doc, "普通区块链存证系统容易把“上链”作为目标本身。AegisDrive 采用链下实时处理、链上最小可信注册：高频原始车辆数据不上链，链上保存身份、授权、固件、信任状态和证据根/交易索引。工程实现位置是 Cloud API 链写边界、Anchor Worker 和 Besu 合约。验证边界是开发链与部分单测，生产级 QBFT 与大规模链写未验收。")
    add_heading(doc, "7.5 AegisDrive 的创新点总结", 2)
    add_para(doc, "第一，车辆侧最终裁决，而非云端集中控制。第二，链下实时处理、链上最小可信注册，而非高频数据上链。第三，多域安全事件统一证据路径，而非孤立日志。第四，Ingress + Workers 形成高并发可信数据平面，而非 Cloud API 承担所有入口。第五，面向 Blockchain-IoT 与 IoV 研究问题给出工程化原型，而非单纯区块链存证。第六，报告用成熟度矩阵诚实说明已完成、部分完成和计划中能力。")

    add_heading(doc, "第八章 应用价值、局限性与后续工作", 1)
    add_heading(doc, "8.1 竞赛展示价值", 2)
    add_para(doc, "AegisDrive 能在同一作品中展示 OTA、Digital Key、V2X、证据审计和链上治理之间的闭环关系。它把前端可见、后端可测、链上可查和边界可解释结合起来，适合作品赛答辩中说明架构、机制、测试和成熟度。")
    add_heading(doc, "8.2 教学实验价值", 2)
    add_para(doc, "作品把车联网安全拆成可重复实验单元：报文认证、反重放、授权状态、候选池、批处理、链写回执和失败恢复。教师可以通过仿真器和测试脚本让学生理解安全机制如何从单点校验进入系统级闭环。")
    add_heading(doc, "8.3 工程验证价值", 2)
    add_para(doc, "工程价值在于明确边界和路径：Gateway 承担车辆侧裁决，Ingress 承担数据平面入口，Workers 承担异步处理，Cloud API 承担治理和链写代理，Besu 承担低频可信注册。这种分工可以作为后续接入真实总线、生产 PKI、硬件安全模块和容量测试的原型基础。")
    add_heading(doc, "8.4 当前局限性", 2)
    add_para(doc, "当前系统仍有明确局限：真实 CAN/SOME-IP/KUKSA/QNX 未接入；生产级 PKI/mTLS 未完成；生产 QBFT 未完成验收；合约测试本次因依赖缺失未运行；C++ ctest 未注册测试；V2X 多实例真实并发、Telemetry 真实 Redis/MySQL 压测和 Digital Key legacy 迁移仍需补验；完整大规模 100/500/1000 gateway 容量测试尚未执行。")
    add_heading(doc, "8.5 后续工作", 2)
    add_para(doc, "后续工作应围绕四条线推进：一是补齐真实端到端测试，包括 OTA 安装日志、Digital Key 授权源迁移、V2X 多实例并发和 Evidence live receipt；二是接入真实车辆总线和车规运行环境；三是建设生产 PKI/mTLS、硬件密钥保护和生产 QBFT；四是完善可观测性、容量压测和合约权限模型。")

    add_heading(doc, "参考文献", 1)
    for i, entry in enumerate(ref_entries(), 1):
        para = doc.add_paragraph()
        para.paragraph_format.left_indent = Pt(18)
        para.paragraph_format.first_line_indent = Pt(-18)
        run = para.add_run(f"[{i}] {entry}")
        run.font.size = Pt(9)
        run.font.name = "宋体"
        run._element.rPr.rFonts.set(qn("w:eastAsia"), "宋体")

    add_heading(doc, "附录 A：实现证据映射表", 1)
    add_table(doc, ["功能点", "源码文件", "配置文件", "测试脚本", "当前状态", "允许表述", "禁止表述"], evidence_rows, font_size=6.3)
    add_heading(doc, "附录 B：测试脚本与测试结果索引", 1)
    idx_rows = [
        {"测试命令": "go test ./...", "目录": "apps/vehicle-ingress-go", "结果": "通过", "日志": "reports/reconstruct_scan/test_vehicle_ingress_go.txt"},
        {"测试命令": "go test ./...", "目录": "apps/cloud-workers-go", "结果": "通过", "日志": "reports/reconstruct_scan/test_cloud_workers_go.txt"},
        {"测试命令": "go test ./...", "目录": "apps/cloud-api-go", "结果": "通过", "日志": "reports/reconstruct_scan/test_cloud_api_go.txt"},
        {"测试命令": "python -m pytest tests -q", "目录": "仓库根目录", "结果": "18 passed", "日志": "reports/reconstruct_scan/test_root_pytest.txt"},
        {"测试命令": "npm run typecheck", "目录": "apps/console-web", "结果": "通过", "日志": "reports/reconstruct_scan/test_console_typecheck.txt"},
        {"测试命令": "npm run build", "目录": "apps/console-web", "结果": "通过，有大 chunk 警告", "日志": "reports/reconstruct_scan/test_console_build.txt"},
        {"测试命令": "npm test", "目录": "contracts", "结果": "跳过，node_modules 缺失", "日志": "reports/reconstruct_scan/test_contracts_npm.txt"},
        {"测试命令": "ctest --output-on-failure", "目录": "apps/gateway-cpp/build", "结果": "无注册测试", "日志": "reports/reconstruct_scan/test_gateway_cpp_ctest.txt"},
    ]
    add_table(doc, ["测试命令", "目录", "结果", "日志"], idx_rows, font_size=7.5)

    add_heading(doc, "附录 C：风险自检表", 1)
    risk_rows = [
        {"检查项": "是否把原型写成量产", "结论": "否", "说明": "摘要、第一章和第八章均明确竞赛级原型验证。"},
        {"检查项": "是否把 Cloud API 写成最终裁决者", "结论": "否", "说明": "第三、四、七章均写 Gateway 为车辆侧最终判定点。"},
        {"检查项": "是否把前端写成安全判定", "结论": "否", "说明": "控制台只展示和配置。"},
        {"检查项": "是否写所有数据上链", "结论": "否", "说明": "明确高频原始车辆数据不上链。"},
        {"检查项": "是否写生产级 QBFT 完成", "结论": "否", "说明": "默认 clique 开发链，QBFT 配置存在但未验收。"},
        {"检查项": "是否写完整生产级 Merkle 证明系统", "结论": "否", "说明": "写为 batch_root 兼容字段与 merkle_root/proof 代码级能力，端到端证明闭环待验收。"},
        {"检查项": "参考文献是否连续", "结论": "是", "说明": "编号 [1]-[23] 连续。"},
        {"检查项": "新增文献是否核验", "结论": "是", "说明": "[20]-[23] 已按 Crossref DOI 核验。"},
    ]
    add_table(doc, ["检查项", "结论", "说明"], risk_rows, font_size=7.5)

    doc.save(OUT_DOCX)
    WECHAT_DOCX.parent.mkdir(parents=True, exist_ok=True)
    doc.save(WECHAT_DOCX)


def main():
    evidence_rows = build_evidence_rows()
    test_rows = build_test_rows()
    fig_paths = [
        fig_1_1(),
        fig_2_1(),
        fig_3_1(),
        fig_3_2(),
        fig_4_1(),
        fig_4_2(),
        fig_4_3(),
        fig_4_4(),
        fig_4_5(),
        fig_5_1(),
    ]
    fig_paths.append(fig_6_1(test_rows))
    fig_paths.append(fig_6_2())
    write_audit_files(evidence_rows, test_rows, fig_paths)
    build_report(evidence_rows, test_rows, fig_paths)
    print(f"DOCX={OUT_DOCX}")
    print(f"WECHAT_DOCX={WECHAT_DOCX}")
    print(f"FIGURES={FIG_DIR}")


if __name__ == "__main__":
    main()
