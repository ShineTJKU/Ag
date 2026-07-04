# Third-Party Qt UI References — Source Record

## Purpose
This directory records all third-party visual references and any adapted code snippets used in AegisDrive Qt Cockpit UI.

## Projects Referenced

### 1. cppqtdev/Tesla
- URL: https://github.com/cppqtdev/Tesla
- License: MIT
- What we used: Dark theme color palette structure (Theme.qml pattern), card layout inspiration
- What we did NOT use: No source files copied

### 2. zhuzichu520/FluentUI
- URL: https://github.com/zhuzichu520/FluentUI
- License: MIT (https://github.com/zhuzichu520/FluentUI/blob/main/License)
- What we used: Fluent design card style (radius 8-12, border 1, shadow), button hover pattern, badge chip concept
- What we did NOT use: No source files copied — all implementations are original QML

### 3. arunpkio/RadialBarDemo
- URL: https://github.com/arunpkio/RadialBarDemo
- License: MIT (https://github.com/arunpkio/RadialBarDemo/blob/master/LICENSE)
- What we used: Radial progress bar concept (startAngle, spanAngle approach, progressColor)
- What we did NOT use: The C++ radialbar.cpp/h files — our implementation uses pure QML Canvas

## Visual-Only References (No License, No Code Copied)

| Project | URL | Reason |
|---------|-----|--------|
| cppqtdev/Qt-HMI-Display-UI | https://github.com/cppqtdev/Qt-HMI-Display-UI | No LICENSE file — visual reference only |
| cppqtdev/Modern-Car-Dashboard | https://github.com/cppqtdev/Modern-Car-Dashboard | No LICENSE file — visual reference only |
| cppqtdev/Car-HMI-Dashboard-UI | https://github.com/cppqtdev/Car-HMI-Dashboard-UI | No LICENSE file — visual reference only |
| cppqtdev/Racing-Car-Dashboard | https://github.com/cppqtdev/Racing-Car-Dashboard | No LICENSE file — visual reference only |

## Modifications Note
All QML code in `apps/qt-cockpit/qml/` is original work created for AegisDrive.
No external source files have been copied into the codebase.
Visual and architectural patterns have been independently reimplemented.
