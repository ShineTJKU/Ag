# AegisDrive QML Subset

These QML components provide the dashboard UI for the AegisDrive security cockpit.
They are adapted from the cppqtdev/Tesla open-source project and restyled for
AegisDrive's dark theme.

## Color Scheme

| Token | Value | Usage |
|-------|-------|-------|
| Background | `#0c1117` | Main panel background |
| Card Background | `#121a22` | Card/section backgrounds |
| Border | `#263645` | Borders and separators |
| Accent | `#49d3b4` | Highlight/accent (teal) |
| Text | `#FFFFFF` | Primary text |
| Secondary Text | `#8899aa` | Labels and secondary text |

## Components

### DashboardShell.qml
Integrated cockpit layout combining speed, gear, battery, door locks, OTA status,
and gateway security status.

**Properties:**
- `stateModel` (object): `{ speed, gear, soc, doorFL, doorFR, ota }`
- `gatewayProfile` (object): `{ binding_status, identity_status, authorization_status, last_decision }`

### Gauge.qml
Reusable gauge display with label, value, and unit.

**Properties:** `label`, `value`, `unit`, `gaugeWidth`, `gaugeHeight`

### BatteryIndicator.qml
Battery SOC percentage display with progress bar.

**Properties:** `soc` (float, 0-100)

### DoorLockIndicator.qml
Door lock status for front-left and front-right doors.

**Properties:** `frontLeft` (bool), `frontRight` (bool)

### StatusCard.qml
Generic status display card with indicator dot.

**Properties:** `label`, `value`, `statusColor`

### OtaStatusCard.qml
OTA firmware update status display.

**Properties:** `version`, `partition`, `installStatus`

### GatewayStatusCard.qml
Gateway security status with four attributes.

**Properties:** `bindingStatus`, `identityStatus`, `authorizationStatus`, `lastDecision`

## Usage

Copy the desired component files into your Qt Quick application's QML import path,
then import and use them:

```qml
import QtQuick 2.15

Item {
    DashboardShell {
        anchors.fill: parent
        stateModel: myStateModel
        gatewayProfile: myGatewayProfile
    }
}
```

All components use QtQuick 2.15 imports and have no external dependencies beyond
standard Qt Quick modules (QtQuick, QtQuick.Controls, QtQuick.Layouts).

## License

These components are derived from cppqtdev/Tesla (MIT License).
See `../LICENSE` for the full license text.
