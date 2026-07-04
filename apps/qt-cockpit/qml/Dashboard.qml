import QtQuick 2.15
import QtQuick.Controls 2.15
import QtQuick.Layouts 1.15

// =============================================================================
// Dashboard — HMI-style instrument cluster strip (~200px height)
// Visual reference: cppqtdev/Modern-Car-Dashboard (visual only, no code copied)
//                  cppqtdev/Qt-HMI-Display-UI (visual only, no code copied)
//                  arunpkio/RadialBarDemo (MIT, canvas arc concept, reimplemented)
//
// Left: Speed Gauge (canvas arc) | Center: Battery ring + Gear big + Steering
// Right: Status chips (Cloud/Gateway/Binding/Simulator) + Door Status
// All text explicitly colored — no black on dark background
// =============================================================================
Rectangle {
    id: root
    radius: 10
    color: "#0b1624"
    border.color: "#284056"
    border.width: 1
    clip: true

    // Visual inspired by: Qt-HMI-Display-UI (visual), Modern-Car-Dashboard (visual)
    // Source: third_party/qt_ui_references/SOURCE.md

    property var cockpitState: ({})
    readonly property var v:  cockpitState.vehicle || ({})
    readonly property var gw: cockpitState.gateway || ({})

    // Derived values
    readonly property real speed:   Math.max(0, Math.min(220, v.speed || 0))
    readonly property real battery: Math.max(0, Math.min(100, v.battery_soc || 80))
    readonly property string gear:  v.gear || "P"
    readonly property bool doorFL:  v.door_fl_open || false
    readonly property bool doorFR:  v.door_fr_open || false
    readonly property real brake:   v.brake_pedal || 0
    readonly property real steering: v.steering_angle || 0

    // Colors
    readonly property color c_green:  "#22c55e"
    readonly property color c_yellow: "#f59e0b"
    readonly property color c_red:    "#ef4444"
    readonly property color c_cyan:   "#2dd4bf"
    readonly property color c_blue:   "#38bdf8"
    readonly property color c_gray:   "#4a5568"
    readonly property color c_text:   "#f8fafc"
    readonly property color c_muted:  "#9fb3c8"
    readonly property color c_bg:     "#0d1829"
    readonly property color c_panel:  "#101c2a"
    readonly property color c_border: "#284056"

    function statusColor(s) {
        var val = (s || "").toLowerCase()
        if (val === "healthy" || val === "running" || val === "active" || val === "allow" ||
            val === "confirmed" || val === "install_success" || val === "cloud_api") return c_green
        if (val === "degraded" || val === "candidate" || val === "stale_cache" || val === "partial") return c_yellow
        if (val === "deny" || val === "rejected" || val === "fail" || val === "unreachable") return c_red
        return c_gray
    }

    RowLayout {
        anchors.fill: parent
        anchors.margins: 12
        spacing: 14

        // ── LEFT: Speed Gauge (Canvas arc) ────────────────────────────────────
        // Visual concept: Modern-Car-Dashboard (visual reference only, no code)
        Item {
            id: speedGaugeItem
            Layout.preferredWidth: 200
            Layout.fillHeight: true

            // Background dial
            Canvas {
                id: bgDial
                anchors.fill: parent
                onPaint: {
                    var ctx = getContext("2d")
                    ctx.clearRect(0, 0, width, height)
                    var cx = width / 2
                    var cy = height * 0.58
                    var r = Math.min(width, height) * 0.82

                    // Outer dark ring
                    ctx.beginPath()
                    ctx.arc(cx, cy, r * 0.95, 0, Math.PI * 2)
                    ctx.strokeStyle = "#162236"
                    ctx.lineWidth = 3
                    ctx.stroke()

                    // Background arc (225° → 315°, 270° sweep)
                    ctx.beginPath()
                    var startAng = 135 * Math.PI / 180
                    var endAng   = 405 * Math.PI / 180
                    ctx.arc(cx, cy, r * 0.78, startAng, endAng)
                    ctx.strokeStyle = "#1a2c3e"
                    ctx.lineWidth = 12
                    ctx.lineCap = "round"
                    ctx.stroke()

                    // Tick marks (11 major ticks: 0, 20, 40, 60, 80, 100, 120, 140, 160, 180, 200)
                    for (var i = 0; i <= 11; i++) {
                        var tickAngle = (135 + i * (270 / 11)) * Math.PI / 180
                        var innerR = (i % 1 === 0) ? r * 0.72 : r * 0.75
                        var outerR = r * 0.78
                        var major = (i % 2 === 0)
                        ctx.beginPath()
                        ctx.moveTo(cx + Math.cos(tickAngle) * (major ? r * 0.64 : r * 0.69),
                                   cy + Math.sin(tickAngle) * (major ? r * 0.64 : r * 0.69))
                        ctx.lineTo(cx + Math.cos(tickAngle) * outerR,
                                   cy + Math.sin(tickAngle) * outerR)
                        ctx.strokeStyle = major ? "#3d6080" : "#2a4060"
                        ctx.lineWidth = major ? 2 : 1
                        ctx.stroke()
                    }
                }
            }

            // Speed progress arc
            Canvas {
                id: speedArc
                anchors.fill: parent

                property real displaySpeed: 0
                Behavior on displaySpeed { NumberAnimation { duration: 400; easing.type: Easing.OutCubic } }

                onDisplaySpeedChanged: requestPaint()

                function updateSpeed(spd) {
                    displaySpeed = spd
                }

                onPaint: {
                    var ctx = getContext("2d")
                    ctx.clearRect(0, 0, width, height)
                    var cx = width / 2
                    var cy = height * 0.58
                    var r = Math.min(width, height) * 0.82

                    if (displaySpeed <= 0) return

                    var frac = displaySpeed / 220.0
                    var startAng = 135 * Math.PI / 180
                    var endAng   = startAng + frac * 270 * Math.PI / 180

                    // Gradient arc (cyan → green at mid → yellow at high → red at max)
                    var grad = ctx.createLinearGradient(
                        cx - r, cy, cx + r, cy)
                    grad.addColorStop(0.0, "#2dd4bf")
                    grad.addColorStop(0.5, "#22c55e")
                    grad.addColorStop(0.8, "#f59e0b")
                    grad.addColorStop(1.0, "#ef4444")

                    ctx.beginPath()
                    ctx.arc(cx, cy, r * 0.78, startAng, endAng)
                    ctx.strokeStyle = grad
                    ctx.lineWidth = 12
                    ctx.lineCap = "round"
                    ctx.stroke()

                    // Glow effect at tip
                    ctx.beginPath()
                    ctx.arc(cx, cy, r * 0.78, endAng - 0.03, endAng)
                    ctx.strokeStyle = "#ffffff"
                    ctx.lineWidth = 14
                    ctx.globalAlpha = 0.3
                    ctx.stroke()
                    ctx.globalAlpha = 1.0
                }

                Component.onCompleted: displaySpeed = root.speed
            }

            // React to speed changes
            Connections {
                target: root
                function onSpeedChanged() {
                    speedArc.updateSpeed(root.speed)
                    bgDial.requestPaint()
                }
            }

            // Speed number overlay
            Column {
                anchors.horizontalCenter: parent.horizontalCenter
                anchors.bottom: parent.bottom
                anchors.bottomMargin: parent.height * 0.1
                spacing: 0

                Text {
                    anchors.horizontalCenter: parent.horizontalCenter
                    text: Math.round(root.speed)
                    color: "#2dd4bf"
                    font.pixelSize: Math.min(parent.parent.width * 0.28, 56)
                    font.bold: true
                    font.letterSpacing: -2
                }
                Text {
                    anchors.horizontalCenter: parent.horizontalCenter
                    text: "km/h"
                    color: "#9fb3c8"
                    font.pixelSize: 11
                }
            }
        }

        // Vertical separator
        Rectangle {
            width: 1
            Layout.fillHeight: true
            color: "#284056"
            opacity: 0.6
        }

        // ── CENTER: Battery arc + Gear + Steering ─────────────────────────────
        Column {
            Layout.preferredWidth: 210
            Layout.fillHeight: true
            spacing: 8

            // Battery ring (RadialBar concept, reimplemented in QML Canvas)
            // Visual concept inspired by arunpkio/RadialBarDemo (MIT) — no code copied
            Item {
                width: parent.width
                height: 90
                anchors.horizontalCenter: parent.horizontalCenter

                Canvas {
                    id: batteryRing
                    anchors.fill: parent

                    property real displayBattery: 80
                    Behavior on displayBattery { NumberAnimation { duration: 600; easing.type: Easing.OutCubic } }

                    function updateBattery(b) { displayBattery = b }
                    onDisplayBatteryChanged: requestPaint()

                    onPaint: {
                        var ctx = getContext("2d")
                        ctx.clearRect(0, 0, width, height)
                        var cx = width / 2
                        var cy = height / 2 + 8
                        var r = Math.min(width, height) * 0.38

                        // bg ring
                        ctx.beginPath()
                        ctx.arc(cx, cy, r, -Math.PI/2, Math.PI * 1.5)
                        ctx.strokeStyle = "#1a2c3e"
                        ctx.lineWidth = 10
                        ctx.stroke()

                        // progress ring
                        var frac = displayBattery / 100.0
                        var bColor = displayBattery > 50 ? "#22c55e"
                                   : displayBattery > 20 ? "#f59e0b"
                                   : "#ef4444"
                        ctx.beginPath()
                        ctx.arc(cx, cy, r, -Math.PI/2, -Math.PI/2 + frac * Math.PI * 2)
                        ctx.strokeStyle = bColor
                        ctx.lineWidth = 10
                        ctx.lineCap = "round"
                        ctx.stroke()
                    }

                    Component.onCompleted: displayBattery = root.battery
                }

                Connections {
                    target: root
                    function onBatteryChanged() { batteryRing.updateBattery(root.battery) }
                }

                Column {
                    anchors.centerIn: parent
                    anchors.verticalCenterOffset: 8
                    spacing: 0
                    Text {
                        anchors.horizontalCenter: parent.horizontalCenter
                        text: Math.round(root.battery) + "%"
                        color: root.battery > 50 ? "#22c55e" : root.battery > 20 ? "#f59e0b" : "#ef4444"
                        font.pixelSize: 18
                        font.bold: true
                    }
                    Text {
                        anchors.horizontalCenter: parent.horizontalCenter
                        text: "BATTERY"
                        color: "#9fb3c8"
                        font.pixelSize: 9
                    }
                }
            }

            // Gear display + Steering row
            RowLayout {
                width: parent.width
                spacing: 8

                // Gear box — large visual
                Rectangle {
                    Layout.preferredWidth: 80
                    height: 70
                    color: "#0d1520"
                    border.color: {
                        var g = root.gear
                        if (g === "D") return "#2dd4bf"
                        if (g === "R") return "#ef4444"
                        if (g === "P") return "#4a5568"
                        return "#284056"
                    }
                    border.width: 2
                    radius: 10

                    Column {
                        anchors.centerIn: parent
                        spacing: 2
                        Text {
                            anchors.horizontalCenter: parent.horizontalCenter
                            text: "GEAR"
                            color: "#9fb3c8"
                            font.pixelSize: 9
                        }
                        Text {
                            anchors.horizontalCenter: parent.horizontalCenter
                            text: root.gear
                            color: {
                                var g = root.gear
                                if (g === "D") return "#2dd4bf"
                                if (g === "R") return "#ef4444"
                                return "#f8fafc"
                            }
                            font.pixelSize: 36
                            font.bold: true
                        }
                    }
                }

                // Steering + Brake mini section
                Column {
                    Layout.fillWidth: true
                    spacing: 6

                    Column {
                        width: parent.width
                        spacing: 3
                        Text {
                            text: "STEERING  " + (root.steering > 0 ? "▶ " : root.steering < 0 ? "◀ " : "──") + Math.abs(root.steering) + "°"
                            color: "#9fb3c8"
                            font.pixelSize: 10
                        }
                        Rectangle {
                            width: parent.width; height: 6; radius: 3; color: "#1a2c3e"
                            Rectangle {
                                width: parent.width / 2 + (root.steering / 30.0) * (parent.width / 2) - 2
                                height: parent.height; radius: 3
                                color: "#38bdf8"
                                x: Math.min(parent.width / 2, parent.width / 2 + (root.steering / 30.0) * (parent.width / 2) - width)
                            }
                            Rectangle {
                                x: parent.width / 2 - 1; width: 2; height: parent.height
                                color: "#284056"
                            }
                        }
                    }

                    Column {
                        width: parent.width
                        spacing: 3
                        Text {
                            text: "BRAKE  " + Math.round(root.brake) + "%"
                            color: "#9fb3c8"
                            font.pixelSize: 10
                        }
                        Rectangle {
                            width: parent.width; height: 6; radius: 3; color: "#1a2c3e"
                            Rectangle {
                                width: Math.max(0, parent.width * root.brake / 100.0)
                                height: parent.height; radius: 3
                                color: root.brake > 60 ? "#ef4444" : root.brake > 20 ? "#f59e0b" : "#22c55e"
                            }
                        }
                    }
                }
            }
        }

        // Vertical separator
        Rectangle {
            width: 1
            Layout.fillHeight: true
            color: "#284056"
            opacity: 0.6
        }

        // ── RIGHT: Status chips + Door ─────────────────────────────────────────
        Column {
            Layout.fillWidth: true
            Layout.fillHeight: true
            spacing: 8

            // Status chips row
            Text {
                text: "SYSTEM STATUS"
                color: "#9fb3c8"
                font.pixelSize: 9
                font.bold: true
                font.letterSpacing: 1
            }

            // Grid of status chips
            GridLayout {
                width: parent.width
                columns: 2
                rowSpacing: 5
                columnSpacing: 6

                Repeater {
                    model: [
                        { label: "Cloud",     val: (gw.health || "unknown") },
                        { label: "Gateway",   val: (gw.health || "unknown") },
                        { label: "Simulator", val: "running" },
                        { label: "Binding",   val: (gw.binding_status || "unknown") }
                    ]
                    Rectangle {
                        Layout.fillWidth: true
                        height: 28
                        radius: 6
                        color: Qt.rgba(
                            root.statusColor(modelData.val).r,
                            root.statusColor(modelData.val).g,
                            root.statusColor(modelData.val).b,
                            0.12)
                        border.color: root.statusColor(modelData.val)
                        border.width: 1

                        Row {
                            anchors.verticalCenter: parent.verticalCenter
                            anchors.left: parent.left
                            anchors.leftMargin: 7
                            spacing: 5
                            Rectangle {
                                width: 6; height: 6; radius: 3
                                anchors.verticalCenter: parent.verticalCenter
                                color: root.statusColor(modelData.val)
                            }
                            Column {
                                anchors.verticalCenter: parent.verticalCenter
                                spacing: 0
                                Text {
                                    text: modelData.label
                                    color: "#9fb3c8"
                                    font.pixelSize: 8
                                }
                                Text {
                                    text: modelData.val.toUpperCase()
                                    color: root.statusColor(modelData.val)
                                    font.pixelSize: 10
                                    font.bold: true
                                }
                            }
                        }
                    }
                }
            }

            // Divider
            Rectangle { width: parent.width; height: 1; color: "#284056"; opacity: 0.5 }

            // Door status (vehicle silhouette style)
            Text {
                text: "DOORS"
                color: "#9fb3c8"
                font.pixelSize: 9
                font.bold: true
                font.letterSpacing: 1
            }

            // Vehicle top-view silhouette with door indicators
            Item {
                width: parent.width
                height: 60

                // Car body outline (simplified rectangle)
                Rectangle {
                    id: carBody
                    anchors.centerIn: parent
                    width: 80; height: 44
                    radius: 8
                    color: "transparent"
                    border.color: "#284056"
                    border.width: 1
                }

                // FL door indicator
                Rectangle {
                    anchors.right: carBody.left; anchors.rightMargin: -2
                    anchors.top: carBody.top; anchors.topMargin: 4
                    width: 8; height: 16; radius: 3
                    color: root.doorFL ? "#f59e0b" : "#22c55e"
                    border.color: root.doorFL ? "#d97706" : "#16a34a"
                    border.width: 1
                }

                // FR door indicator
                Rectangle {
                    anchors.left: carBody.right; anchors.leftMargin: -2
                    anchors.top: carBody.top; anchors.topMargin: 4
                    width: 8; height: 16; radius: 3
                    color: root.doorFR ? "#f59e0b" : "#22c55e"
                    border.color: root.doorFR ? "#d97706" : "#16a34a"
                    border.width: 1
                }

                // Door label texts
                Text {
                    anchors.right: carBody.left; anchors.rightMargin: 12
                    anchors.top: carBody.top; anchors.topMargin: 2
                    text: "FL"
                    color: root.doorFL ? "#f59e0b" : "#9fb3c8"
                    font.pixelSize: 8
                }
                Text {
                    anchors.left: carBody.right; anchors.leftMargin: 12
                    anchors.top: carBody.top; anchors.topMargin: 2
                    text: "FR"
                    color: root.doorFR ? "#f59e0b" : "#9fb3c8"
                    font.pixelSize: 8
                }

                // Center direction arrow
                Text {
                    anchors.centerIn: carBody
                    text: "▲"
                    color: "#2dd4bf"
                    font.pixelSize: 14
                }

                // Status chips under silhouette
                Row {
                    anchors.horizontalCenter: parent.horizontalCenter
                    anchors.bottom: parent.bottom
                    spacing: 6
                    Text {
                        text: "FL: " + (root.doorFL ? "OPEN" : "CLOSED")
                        color: root.doorFL ? "#f59e0b" : "#22c55e"
                        font.pixelSize: 9
                    }
                    Text { text: "·"; color: "#284056"; font.pixelSize: 9 }
                    Text {
                        text: "FR: " + (root.doorFR ? "OPEN" : "CLOSED")
                        color: root.doorFR ? "#f59e0b" : "#22c55e"
                        font.pixelSize: 9
                    }
                }
            }
        }
    }
}
