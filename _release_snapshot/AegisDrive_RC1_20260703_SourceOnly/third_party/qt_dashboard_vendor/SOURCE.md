# Upstream Source

**Project:** cppqtdev/Tesla
**Repository:** https://github.com/cppqtdev/Tesla
**License:** MIT
**Clone Date:** 2026-06-26
**Branch/Revision:** HEAD (main)

## Description

The cppqtdev/Tesla project is an open-source Qt/QML-based Tesla vehicle dashboard
simulator. It provides a visually rich instrument cluster UI built with Qt Quick
and the GeneralMagic map/navigation SDK. Key features include:

- Speed gauge display (MPH)
- PRND gear selector (Park, Reverse, Neutral, Drive)
- Battery charge percentage indicator
- Tire pressure and headlight status indicators
- Dark/light theme system (Theme.qml singleton)
- Navigation with GeneralMagic MapView and RoutingService
- Music player with C++ backend (QmlInterface)
- Weather display widget
- Settings pages (Autopilot, Display, Driving, Lights, Lock, etc.)
- Reusable UI components: TButton, TSlider, TSwitch, LabelSelector, IconButton,
  SearchBox, SettingsDialog

The AegisDrive project extracts the dashboard QML concepts (gauge, battery,
PRND selector, door lock status, status cards) from this repository and adapts
them for use in an automotive security cockpit context.

## Original Project Structure (relevant files)

```
Tesla/
├── Dashboard.qml           # Speed, battery, PRND, tire pressure, headlights
├── main.qml                # Application window with left/right panel layout
├── Theme.qml                # Dark/light theme singleton
├── IconButton.qml           # Reusable icon button component
├── Component/
│   ├── TButton.qml          # Themed button with glow effect
│   ├── TSlider.qml          # Themed slider with progress fill
│   ├── TSwitch.qml          # Themed toggle switch
│   └── LabelSelector.qml    # PRND gear selector radio group
├── Music/qml/components/
│   └── RoundProgressBar.qml # Circular progress bar (RadialBar wrapper)
└── whether/components/
    └── BigForecastIcon.qml  # Weather forecast display widget
```
