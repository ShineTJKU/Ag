# Qt Cockpit UI Reference — License & Borrow Record

> Last updated: 2026-06-27
> Purpose: Document every external visual/code reference used in AegisDrive Qt Cockpit UI redesign.

---

## Reference Table

| # | Project Name | GitHub URL | License Status | Code Copy Allowed | Visual Reference Only | AegisDrive Component | Specific Borrow Points | SOURCE/LICENSE Kept |
|---|---|---|---|---|---|---|---|---|
| 1 | Qt-HMI-Display-UI | https://github.com/cppqtdev/Qt-HMI-Display-UI | **No clear LICENSE file found** | ❌ NO | ✅ YES | `Dashboard.qml` | Speedometer gauge arc structure, dial tick marks, turn signal visual style | N/A — visual only |
| 2 | Modern-Car-Dashboard | https://github.com/cppqtdev/Modern-Car-Dashboard | **No clear LICENSE file found** | ❌ NO | ✅ YES | `Dashboard.qml` | Half-circle gauge concept, needle angle calculation, speed number centering | N/A — visual only |
| 3 | Car-HMI-Dashboard-UI | https://github.com/cppqtdev/Car-HMI-Dashboard-UI | **No clear LICENSE file found** | ❌ NO | ✅ YES | `Dashboard.qml`, `GatewayDecisionPanel.qml` | radialbar visual style, overall panel composition | N/A — visual only |
| 4 | Tesla (cppqtdev) | https://github.com/cppqtdev/Tesla | **MIT License (confirmed)** | ✅ YES — with attribution | ✅ YES | `Main.qml`, `VehicleControlPanel.qml` | Card layout, dark Theme.qml pattern, status chip style | See `third_party/qt_ui_references/SOURCE.md` |
| 5 | Racing-Car-Dashboard | https://github.com/cppqtdev/Racing-Car-Dashboard | **No clear LICENSE file found** | ❌ NO | ✅ YES | `Dashboard.qml` | RPM arc style, strong visual center concept | N/A — visual only |
| 6 | FluentUI (zhuzichu520) | https://github.com/zhuzichu520/FluentUI | **MIT License (confirmed)** | ✅ YES — with attribution | ✅ YES | All panels | Fluent card radius/shadow style, button hover state pattern, badge chip style | See `third_party/qt_ui_references/SOURCE.md` |
| 7 | awesome-qt-qml | https://github.com/mikalv/awesome-qt-qml | Curated list — no code | ❌ NO | ✅ YES | N/A | Used as index to discover above projects | N/A |
| 8 | Qt Automotive Cluster Demo | https://doc.qt.io/QtForMCUs/quickultralite-automotive-example.html | Qt official example | ❌ NO (MCU specific) | ✅ YES | All panels | Multi-page cluster architecture, QML/C++ separation pattern | N/A — architecture reference |
| 9 | Qt in Automotive (qt.io) | https://www.qt.io/development/qt-in-automotive | Qt official marketing | ❌ NO | ✅ YES | N/A | HMI design direction, software-defined vehicle concept | N/A |
| 10 | RadialBarDemo (arunpkio) | https://github.com/arunpkio/RadialBarDemo | **MIT License (confirmed)** | ✅ YES — with attribution | ✅ YES | `Dashboard.qml` | RadialBar concept: startAngle, spanAngle, progressColor, dialWidth | See `third_party/qt_ui_references/SOURCE.md` |

---

## License Decision Rules Applied

- **No clear license found** → Visual reference only. No code copied. Written: "No clear license found. Visual reference only. No code copied."
- **MIT / Apache-2.0** → Code snippets may be adapted with attribution. Written: "License allows reuse with attribution. Keep LICENSE and SOURCE record."
- **GPL / LGPL** → Do not copy code. Visual reference only unless license compatibility explicitly handled.

---

## What Was Actually Implemented

All QML code in `apps/qt-cockpit/qml/` is **original, newly written** for this session.
The following design concepts were **visually inspired** by (but not copied from) the reference projects:

1. **Speed Gauge arc** — inspired by Qt-HMI-Display-UI and Modern-Car-Dashboard visual structure. Implemented independently using QML `Canvas` and `PathArc`.
2. **Radial battery arc** — inspired by RadialBarDemo. Implemented independently using QML `Canvas`.
3. **Dark card panels** — inspired by FluentUI dark theme card style. Implemented independently.
4. **Tesla-style status chip** — inspired by cppqtdev/Tesla Theme.qml color approach. Implemented independently.
5. **OTA progress steps** — original design based on AegisDrive security flow logic.
6. **Gateway Decision glow border** — original design for security visualization.

No source files from any external project have been copied into `apps/qt-cockpit/`.

---

## Notes

- `cppqtdev` repos (Qt-HMI-Display-UI, Modern-Car-Dashboard, Car-HMI-Dashboard-UI, Racing-Car-Dashboard) have no LICENSE file in their repositories as of 2026-06-27 inspection. Default copyright applies — code NOT copied.
- `cppqtdev/Tesla` has MIT License at https://github.com/cppqtdev/Tesla/blob/main/LICENSE
- `zhuzichu520/FluentUI` has MIT License at https://github.com/zhuzichu520/FluentUI/blob/main/License
- `arunpkio/RadialBarDemo` has MIT License at https://github.com/arunpkio/RadialBarDemo/blob/master/LICENSE
