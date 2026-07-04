# Modifications for AegisDrive

This document describes the high-level modifications applied when adapting
the cppqtdev/Tesla QML dashboard components for the AegisDrive project.

## 1. Dark Theme Color Scheme

The original project supports a dark/light theme toggle via `Theme.qml`.
AegisDrive uses a fixed dark color scheme optimized for in-vehicle displays:

| Token | Original Dark | AegisDrive | Usage |
|-------|---------------|------------|-------|
| Background | `#0E0E0E` | `#0c1117` | Main panel background |
| Card Background | `#1c1d21` / `#2c2c34` | `#121a22` | Card/section backgrounds |
| Border | `grey` | `#263645` | Card borders and separators |
| Accent | various (`#439df3`, `#2bbe6d`, `#489eeb`) | `#49d3b4` | Accent color (teal/cyan) |
| Text | `#FFFFFF` | `#FFFFFF` | Primary text color (unchanged) |
| Secondary Text | `grey` | `#8899aa` | Secondary/label text |

## 2. Removed Features

The following upstream features have been removed as they are not relevant
to the AegisDrive security cockpit:

- **Map/Navigation**: The GeneralMagic MapView, RoutingService, and
  NavigationService have been entirely removed. The right panel of the
  original layout is not included.
- **Music Player**: The music playback UI and QmlInterface C++ backend
  are not included.
- **Weather Display**: The weather widget (BigForecastIcon, etc.) is
  not included.
- **Settings Pages**: All settings dialogs (Autopilot, Display, Driving,
  etc.) are excluded.
- **Theme Toggle**: The light/dark theme switching mechanism is removed;
  only the dark theme colors are used.
- **Footer Controls**: The footer row of HVAC/vehicle control icons is
  excluded.

## 3. Added AegisDrive-Specific Components

New components have been created for the security cockpit use case:

- **OtaStatusCard.qml**: Displays OTA update status including version,
  partition, and installation state.
- **GatewayStatusCard.qml**: Displays gateway security status fields:
  binding_status, identity_status, authorization_status, and last_decision.

## 4. Component Architecture Changes

- All upstream C++ dependencies (QmlInterface, ServicesManager, cSettings,
  AppModel) have been removed.
- Components use pure QML property bindings instead of C++ backend calls.
- `Theme` singleton import has been replaced with inline color constants.
- QtQuick 2.15 import is used throughout for compatibility with qt-cockpit.
- All components are self-contained with no external module dependencies
  beyond standard Qt Quick modules.
