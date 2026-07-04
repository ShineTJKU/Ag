import QtQuick 2.15
import QtQuick.Controls 2.15
import QtQuick.Layouts 1.15

// =============================================================================
// VehicleControlPanel — Vehicle control console (300px fixed)
// Cockpit-only: Speed/Gear/Battery/Brake/Steering/Door/Network signal inputs
// NO scenario presets, NO test triggers — those moved to Test Console
// =============================================================================
Rectangle {
    id: root
    radius: 10
    color: "#101c2a"
    border.color: "#284056"
    border.width: 1
    clip: true

    property var cockpitState: ({})
    readonly property var v: cockpitState.vehicle || ({})

    // Selected state tracking
    property int  selSpeed:   -1
    property int  selBattery: -1
    property int  selBrake:   -1
    property int  selGear:    -1
    property int  selSteering:-1
    property int  selScenario:-1
    property int  selNetwork: -1

    // ── Helper: capsule button ──────────────────────────────────────────────
    component CapsuleBtn: Rectangle {
        id: capBtn
        property string label: "BTN"
        property bool   active: false
        property color  accentColor: "#2dd4bf"
        property bool   danger: false
        signal clicked

        height: 30
        radius: 15
        color: {
            if (danger)  return capBtn.active ? Qt.rgba(0.94,0.27,0.27,0.25) : Qt.rgba(0.94,0.27,0.27,0.08)
            if (active)  return Qt.rgba(accentColor.r, accentColor.g, accentColor.b, 0.18)
            return ma.containsMouse ? "#162030" : "transparent"
        }
        border.color: {
            if (danger)  return "#ef4444"
            if (active)  return accentColor
            return ma.containsMouse ? "#284056" : "#1e3048"
        }
        border.width: 1

        Text {
            anchors.centerIn: parent
            text: capBtn.label
            color: capBtn.danger ? "#ef4444" : (capBtn.active ? capBtn.accentColor : "#9fb3c8")
            font.pixelSize: 11
            font.bold: capBtn.active
        }

        MouseArea {
            id: ma
            anchors.fill: parent
            hoverEnabled: true
            onClicked: capBtn.clicked()
            cursorShape: Qt.PointingHandCursor
        }
    }

    // ── Section header ──────────────────────────────────────────────────────
    component SectionHeader: Item {
        property string title: "SECTION"
        height: 22

        Row {
            anchors.fill: parent
            spacing: 6
            Rectangle {
                width: 3; height: parent.height; radius: 2
                color: "#2dd4bf"
                anchors.verticalCenter: parent.verticalCenter
            }
            Text {
                text: parent.parent.title
                color: "#9fb3c8"
                font.pixelSize: 10
                font.bold: true
                font.letterSpacing: 1
                anchors.verticalCenter: parent.verticalCenter
            }
        }
    }

    // ── Group card container ────────────────────────────────────────────────
    component GroupCard: Rectangle {
        default property alias children: col.children
        Layout.fillWidth: true
        radius: 8
        color: "#0d1520"
        border.color: "#1e3048"
        border.width: 1
        implicitHeight: col.implicitHeight + 16

        Column {
            id: col
            anchors.fill: parent
            anchors.margins: 8
            spacing: 6
        }
    }

    // ── Current value display ───────────────────────────────────────────────
    component ValueDisplay: Item {
        property string label: "Speed"
        property string value: "---"
        property color  valColor: "#2dd4bf"
        height: 24
        Layout.fillWidth: true

        Row {
            anchors.fill: parent
            Text {
                text: label + ":"
                color: "#9fb3c8"
                font.pixelSize: 11
                width: 80
            }
            Text {
                text: value
                color: valColor
                font.pixelSize: 11
                font.bold: true
            }
        }
    }

    // ══════════════════════════════════════════════════════════════════════
    // Main layout
    ColumnLayout {
        anchors.fill: parent
        spacing: 0

        // Header
        Rectangle {
            Layout.fillWidth: true
            Layout.preferredHeight: 40
            color: "#0d1520"
            radius: 10
            Rectangle { anchors.bottom: parent.bottom; anchors.left: parent.left; anchors.right: parent.right; height: 8; color: parent.color }
            border.color: "#284056"
            border.width: 1

            Row {
                anchors.fill: parent
                anchors.margins: 10
                spacing: 8
                Rectangle { width: 3; height: parent.height; radius: 2; color: "#2dd4bf"; anchors.verticalCenter: parent.verticalCenter }
                Text {
                    text: "Vehicle Control"
                    color: "#f8fafc"; font.pixelSize: 13; font.bold: true
                    anchors.verticalCenter: parent.verticalCenter
                }
            }
        }

        // Scrollable content
        ScrollView {
            id: sv
            Layout.fillWidth: true
            Layout.fillHeight: true
            clip: true
            ScrollBar.horizontal.policy: ScrollBar.AlwaysOff
            ScrollBar.vertical.policy: ScrollBar.AsNeeded

            ColumnLayout {
                width: sv.width > 0 ? sv.width - 18 : 284
                x: 8
                y: 10
                spacing: 6

                // ── Current State Summary ──────────────────────────────
                Rectangle {
                    Layout.fillWidth: true
                    height: 54
                    radius: 8
                    color: "#0b1829"
                    border.color: "#284056"
                    border.width: 1

                    Row {
                        anchors.fill: parent
                        anchors.margins: 8
                        spacing: 0

                        Column {
                            width: parent.width / 3
                            anchors.verticalCenter: parent.verticalCenter
                            spacing: 2
                            Text { text: Math.round(v.speed || 0); color: "#2dd4bf"; font.pixelSize: 22; font.bold: true; anchors.horizontalCenter: parent.horizontalCenter }
                            Text { text: "km/h"; color: "#9fb3c8"; font.pixelSize: 9; anchors.horizontalCenter: parent.horizontalCenter }
                        }
                        Column {
                            width: parent.width / 3
                            anchors.verticalCenter: parent.verticalCenter
                            spacing: 2
                            Text {
                                text: v.gear || "P"
                                color: { var g = v.gear || "P"; return g === "D" ? "#2dd4bf" : g === "R" ? "#ef4444" : "#f8fafc" }
                                font.pixelSize: 22; font.bold: true
                                anchors.horizontalCenter: parent.horizontalCenter
                            }
                            Text { text: "GEAR"; color: "#9fb3c8"; font.pixelSize: 9; anchors.horizontalCenter: parent.horizontalCenter }
                        }
                        Column {
                            width: parent.width / 3
                            anchors.verticalCenter: parent.verticalCenter
                            spacing: 2
                            Text {
                                text: Math.round(v.battery_soc || 80) + "%"
                                color: (v.battery_soc || 80) > 50 ? "#22c55e" : (v.battery_soc || 80) > 20 ? "#f59e0b" : "#ef4444"
                                font.pixelSize: 22; font.bold: true
                                anchors.horizontalCenter: parent.horizontalCenter
                            }
                            Text { text: "BAT"; color: "#9fb3c8"; font.pixelSize: 9; anchors.horizontalCenter: parent.horizontalCenter }
                        }
                    }
                }

                // ── Speed ──────────────────────────────────────────────
                SectionHeader { title: "SPEED (km/h)"; Layout.fillWidth: true }
                Flow {
                    Layout.fillWidth: true
                    spacing: 5
                    Repeater {
                        model: [0, 20, 40, 60, 80, 100, 120]
                        CapsuleBtn {
                            label: String(modelData)
                            width: 38
                            active: root.selSpeed === index
                            accentColor: modelData > 80 ? "#f59e0b" : "#2dd4bf"
                            onClicked: { root.selSpeed = index; apiClient.setVehicleSpeed(modelData) }
                        }
                    }
                }

                // ── Gear ───────────────────────────────────────────────
                SectionHeader { title: "GEAR"; Layout.fillWidth: true }
                Row {
                    spacing: 5
                    Repeater {
                        model: ["P", "R", "N", "D"]
                        CapsuleBtn {
                            label: modelData
                            width: 40
                            active: root.selGear === index
                            accentColor: modelData === "D" ? "#2dd4bf" : modelData === "R" ? "#ef4444" : "#9fb3c8"
                            onClicked: { root.selGear = index; apiClient.setVehicleGear(modelData) }
                        }
                    }
                }

                // ── Battery SOC ────────────────────────────────────────
                SectionHeader { title: "BATTERY SOC (%)"; Layout.fillWidth: true }
                Flow {
                    Layout.fillWidth: true
                    spacing: 5
                    Repeater {
                        model: [5, 15, 30, 50, 70, 80, 95]
                        CapsuleBtn {
                            label: String(modelData) + "%"
                            width: 48
                            active: root.selBattery === index
                            accentColor: modelData > 50 ? "#22c55e" : modelData > 20 ? "#f59e0b" : "#ef4444"
                            onClicked: { root.selBattery = index; apiClient.setVehicleBattery(modelData) }
                        }
                    }
                }

                // ── Brake Pedal ────────────────────────────────────────
                SectionHeader { title: "BRAKE PEDAL (%)"; Layout.fillWidth: true }
                Flow {
                    Layout.fillWidth: true
                    spacing: 5
                    Repeater {
                        model: [0, 25, 50, 75, 100]
                        CapsuleBtn {
                            label: String(modelData) + "%"
                            width: 48
                            active: root.selBrake === index
                            accentColor: modelData > 50 ? "#ef4444" : "#f59e0b"
                            onClicked: { root.selBrake = index; apiClient.setVehicleBrake(modelData) }
                        }
                    }
                }

                // ── Steering ───────────────────────────────────────────
                SectionHeader { title: "STEERING"; Layout.fillWidth: true }
                Flow {
                    Layout.fillWidth: true
                    spacing: 5
                    Repeater {
                        model: [-30, -15, 0, 15, 30]
                        CapsuleBtn {
                            label: {
                                var val = modelData
                                if (val === 0) return "CENTER"
                                if (val > 0)  return "R+" + val + "°"
                                return "L" + val + "°"
                            }
                            width: 52
                            active: root.selSteering === index
                            accentColor: "#38bdf8"
                            onClicked: { root.selSteering = index; apiClient.setVehicleSteering(modelData) }
                        }
                    }
                }

                // ── Door Control ───────────────────────────────────────
                SectionHeader { title: "DOOR CONTROL"; Layout.fillWidth: true }
                GridLayout {
                    Layout.fillWidth: true
                    columns: 2
                    rowSpacing: 5
                    columnSpacing: 5

                    Repeater {
                        model: [
                            { label: "FL OPEN",  action: "fl_open" },
                            { label: "FR OPEN",  action: "fr_open" },
                            { label: "FL CLOSE", action: "fl_close" },
                            { label: "FR CLOSE", action: "fr_close" }
                        ]
                        CapsuleBtn {
                            Layout.fillWidth: true
                            height: 30
                            label: modelData.label
                            accentColor: modelData.action.indexOf("open") >= 0 ? "#f59e0b" : "#22c55e"
                            onClicked: {
                                if      (modelData.action === "fl_open")  apiClient.setDoor("FrontLeft",  true)
                                else if (modelData.action === "fr_open")  apiClient.setDoor("FrontRight", true)
                                else if (modelData.action === "fl_close") apiClient.setDoor("FrontLeft",  false)
                                else if (modelData.action === "fr_close") apiClient.setDoor("FrontRight", false)
                            }
                        }
                    }
                }

                // ── Network Status ─────────────────────────────────────
                SectionHeader { title: "NETWORK STATUS"; Layout.fillWidth: true }
                Row {
                    spacing: 5
                    CapsuleBtn {
                        label: "ONLINE"
                        width: 80
                        active: root.selNetwork === 0
                        accentColor: "#22c55e"
                        onClicked: { root.selNetwork = 0; apiClient.setNetworkStatus("ONLINE") }
                    }
                    CapsuleBtn {
                        label: "OFFLINE"
                        width: 80
                        active: root.selNetwork === 1
                        accentColor: "#ef4444"
                        onClicked: { root.selNetwork = 1; apiClient.setNetworkStatus("OFFLINE") }
                    }
                }

                // ── RESET ALL ─────────────────────────────────────────
                Rectangle {
                    Layout.fillWidth: true
                    height: 36
                    radius: 8
                    color: ma_reset.containsMouse ? Qt.rgba(0.94,0.27,0.27,0.2) : Qt.rgba(0.94,0.27,0.27,0.1)
                    border.color: "#ef4444"
                    border.width: 1

                    Text {
                        anchors.centerIn: parent
                        text: "⚠  RESET ALL"
                        color: "#ef4444"
                        font.pixelSize: 12
                        font.bold: true
                    }

                    MouseArea {
                        id: ma_reset
                        anchors.fill: parent
                        hoverEnabled: true
                        cursorShape: Qt.PointingHandCursor
                        onClicked: {
                            root.selSpeed = -1; root.selGear = -1
                            root.selBattery = -1; root.selBrake = -1
                            root.selSteering = -1; root.selScenario = -1
                            root.selNetwork = -1
                            apiClient.resetVehicle()
                        }
                    }
                }

                Item { height: 4 } // bottom padding
            }
        }
    }
}
