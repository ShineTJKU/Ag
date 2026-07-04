# Detailed Patch Descriptions

This file documents specific line-level differences between the original
cppqtdev/Tesla QML components and the AegisDrive adapted versions.

---

## original/DashboardShell.qml vs cppqtdev/Tesla/main.qml (leftArea)

**Source:** `main.qml` lines 596-883 (left panel layout)

| Change | Description |
|--------|-------------|
| Removed `IconButton` imports | No longer need IconButton; replaced with simple Rectangle items |
| Removed `carModel` Image | The car illustration is not needed in security cockpit |
| Removed `carLabel` Text | "Tesla Model 3" label removed |
| Removed `travelSlider` TSlider | Trip progress slider removed |
| Removed `travelInfo` RowLayout | Trip distance/energy stats removed |
| Simplified speed display | Extracted to standalone Gauge component |
| Removed `Status` icon grid | Replaced by dedicated StatusCard components |
| Removed `LabelSelector` PRND | Extracted as reusable component concept |

---

## original/Gauge.qml vs cppqtdev/Tesla/Dashboard.qml (speed section)

**Source:** `Dashboard.qml` lines 276-298 (speed value + MPH label)

| Change | Description |
|--------|-------------|
| Extracted as standalone component | Original was inline within Dashboard.qml's header |
| Added `label` property | Instead of hardcoded "MPH" label |
| Added `value` property | Instead of hardcoded "160" |
| Added `unit` property | Generic unit display support |
| Added `fontColor` property | Configurable from parent theme |
| Removed `Theme.fontColor` | Replaced with property binding |

---

## original/BatteryIndicator.qml vs cppqtdev/Tesla/Dashboard.qml (battery section)

**Source:** `Dashboard.qml` lines 300-320 (battery percentage + icon)

| Change | Description |
|--------|-------------|
| Extracted as standalone component | Original was inline RowLayout |
| Added `soc` property | Replace hardcoded "90 %" |
| Added `iconSource` property | Configurable battery icon |
| Added `showIcon` property | Allow icon to be toggled |
| Added progress bar option | Visual SOC bar from RoundProgressBar concept |

---

## original/DoorLockIndicator.qml vs cppqtdev/Tesla/main.qml (lock icon)

**Source:** `main.qml` line 657 (lock IconButton in map top header)

| Change | Description |
|--------|-------------|
| Created as new standalone component | Original was single IconButton |
| Added `frontLeft`, `frontRight` properties | Per-door lock state |
| Added text status labels | "Locked" / "Unlocked" text display |
| Added indicator colors | Green for locked, red for unlocked (security context) |

---

## original/StatusCard.qml vs cppqtdev/Tesla/Dashboard.qml (stat panels)

**Source:** `Dashboard.qml` lines 725-775 (speed stat panel) and lines 786-872 (status icon grid)

| Change | Description |
|--------|-------------|
| Generalized as reusable card | Original was specific to speed/status |
| Added `label` property | Card title text |
| Added `value` property | Card main value display |
| Added `statusColor` property | Color-coded status indicator dot |
| Added border styling | Card container with rounded corners |
| Removed icon grid | Original "Status" section had 2-row icon grid |

---

## AegisDrive Adapter Changes (aegisdrive_qml_subset/)

All files in `aegisdrive_qml_subset/` apply the following systematic changes
on top of the `original/` components:

1. **Color scheme**: Replace all color values with AegisDrive dark theme:
   - `#0c1117` for main backgrounds
   - `#121a22` for card/section backgrounds
   - `#263645` for borders and separators
   - `#49d3b4` for accent/highlight elements
   - `#8899aa` for secondary text

2. **Property interfaces**: Add properties for AegisDrive data models:
   - `DashboardShell.qml`: `stateModel` (object), `gatewayProfile` (object)
   - `GatewayStatusCard.qml`: `bindingStatus`, `identityStatus`,
     `authorizationStatus`, `lastDecision` properties
   - `OtaStatusCard.qml`: `version`, `partition`, `installStatus` properties

3. **New components**: `OtaStatusCard.qml` and `GatewayStatusCard.qml` are
   entirely new components with no upstream equivalent, designed specifically
   for AegisDrive security cockpit use cases.
