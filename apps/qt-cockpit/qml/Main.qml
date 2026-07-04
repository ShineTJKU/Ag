import QtQuick 2.15
import QtQuick.Controls 2.15
import QtQuick.Layouts 1.15

// =============================================================================
// Main — AegisDrive Vehicle Cockpit (FUNCTION SPLIT: cockpit only)
// Top Header (with Open Test Console button) → Dashboard → Body (Left Control | Center Display | Right Gateway) → Bottom Timeline
// All test triggers moved to TestConsoleWindow.qml
// minimumWidth: 1366, minimumHeight: 768
// =============================================================================
ApplicationWindow {
    id: root
    width: 1440
    height: 960
    minimumWidth: 1366
    minimumHeight: 800
    visible: true
    title: "AegisDrive Vehicle Cockpit"
    color: "#08111f"

    // ---- Theme constants ----
    readonly property color bgBase:        "#08111f"
    readonly property color bgPanel:       "#101c2a"
    readonly property color bgPanelDark:   "#0d1520"
    readonly property color borderColor:   "#284056"
    readonly property color textPrimary:   "#f8fafc"
    readonly property color textSecondary: "#9fb3c8"
    readonly property color colorGreen:    "#22c55e"
    readonly property color colorCyan:     "#2dd4bf"
    readonly property color colorYellow:   "#f59e0b"
    readonly property color colorRed:      "#ef4444"
    readonly property color colorBlue:     "#38bdf8"
    readonly property color colorGray:     "#4a5568"

    function statusColor(s) {
        var v = (s || "").toLowerCase()
        if (v === "healthy"  || v === "running"  || v === "active"         ||
            v === "allow"    || v === "confirmed" || v === "install_success" ||
            v === "applied"  || v === "pass")      return root.colorGreen
        if (v === "degraded" || v === "candidate" || v === "stale_cache"   ||
            v === "partial"  || v === "warning")   return root.colorYellow
        if (v === "fail"     || v === "deny"      || v === "rejected"      ||
            v === "timeout"  || v === "error"     || v === "failed")       return root.colorRed
        return root.colorGray
    }

    Component.onCompleted: {
        apiClient.refresh()
        refreshTimer.start()
    }

    // Test Console window reference (created on demand)
    property var testConsoleWindow: null

    Timer {
        id: refreshTimer
        interval: 2500
        repeat: true
        onTriggered: apiClient.refresh()
    }

    // ===== Main column =====
    ColumnLayout {
        anchors.fill: parent
        anchors.margins: 8
        spacing: 6

        // ---- Header Bar ----
        Rectangle {
            Layout.fillWidth: true
            Layout.preferredHeight: 48
            color: root.bgPanel
            border.color: root.borderColor
            border.width: 1
            radius: 8

            RowLayout {
                anchors.fill: parent
                anchors.leftMargin: 16
                anchors.rightMargin: 16
                anchors.topMargin: 0
                anchors.bottomMargin: 0
                spacing: 0

                Text {
                    text: "AegisDrive Vehicle Cockpit"
                    color: root.textPrimary
                    font.pixelSize: 15
                    font.bold: true
                    Layout.fillWidth: true
                }

                // Status indicators
                Repeater {
                    model: [
                        {
                            key: "Cloud",
                            val: (apiClient.cockpitState.gateway || {}).health || "unknown"
                        },
                        {
                            key: "Gateway",
                            val: (apiClient.cockpitState.gateway || {}).health || "unknown"
                        },
                        {
                            key: "Simulator",
                            val: "running"
                        },
                        {
                            key: "Binding",
                            val: (apiClient.cockpitState.gateway || {}).binding_status || "unknown"
                        }
                    ]

                    delegate: Row {
                        spacing: 5
                        leftPadding: 16

                        Rectangle {
                            width: 7; height: 7; radius: 4
                            anchors.verticalCenter: parent.verticalCenter
                            color: root.statusColor(modelData.val)
                        }
                        Text {
                            text: modelData.key + ": " + modelData.val.toUpperCase()
                            color: root.textSecondary
                            font.pixelSize: 11
                            anchors.verticalCenter: parent.verticalCenter
                        }
                    }
                }

                // Action result flash
                Text {
                    text: apiClient.lastActionResult || ""
                    color: root.colorCyan
                    font.pixelSize: 10
                    font.bold: true
                    visible: (apiClient.lastActionResult || "") !== ""
                    Layout.maximumWidth: 200
                    elide: Text.ElideRight
                    leftPadding: 12
                }

                // Open Test Console button
                Rectangle {
                    id: testConsoleBtn
                    width: 150
                    height: 32
                    radius: 8
                    color: testConsoleMA.containsMouse ? "#1a3a5c" : "#162a40"
                    border.color: testConsoleMA.containsMouse ? root.colorCyan : root.borderColor
                    border.width: 1

                    Row {
                        anchors.centerIn: parent
                        spacing: 6
                        Text {
                            text: "🧪"
                            font.pixelSize: 12
                            anchors.verticalCenter: parent.verticalCenter
                        }
                        Text {
                            text: "Open Test Console"
                            color: testConsoleMA.containsMouse ? root.colorCyan : root.textSecondary
                            font.pixelSize: 11
                            font.bold: true
                            anchors.verticalCenter: parent.verticalCenter
                        }
                    }

                    MouseArea {
                        id: testConsoleMA
                        anchors.fill: parent
                        hoverEnabled: true
                        cursorShape: Qt.PointingHandCursor
                        onClicked: {
                            if (root.testConsoleWindow === null) {
                                var comp = Qt.createComponent(Qt.resolvedUrl("TestConsoleWindow.qml"))
                                if (comp.status === Component.Ready) {
                                    root.testConsoleWindow = comp.createObject(root)
                                    root.testConsoleWindow.show()
                                }
                            } else {
                                root.testConsoleWindow.show()
                                root.testConsoleWindow.requestActivate()
                            }
                        }
                    }
                }
            }
        }

        // ---- Dashboard Overview Strip ----
        Dashboard {
            Layout.fillWidth: true
            Layout.preferredHeight: 200
            Layout.minimumHeight: 180
            cockpitState: apiClient.cockpitState
        }

        // ---- Body: 3 columns ----
        RowLayout {
            Layout.fillWidth: true
            Layout.fillHeight: true
            spacing: 6

            // LEFT: Vehicle Control Console (fixed 300px)
            VehicleControlPanel {
                Layout.preferredWidth: 300
                Layout.minimumWidth: 280
                Layout.maximumWidth: 320
                Layout.fillHeight: true
                cockpitState: apiClient.cockpitState
            }

            // CENTER: Tab-based process panels
            Rectangle {
                Layout.fillWidth: true
                Layout.fillHeight: true
                color: root.bgPanel
                border.color: root.borderColor
                border.width: 1
                radius: 8
                clip: true

                ColumnLayout {
                    anchors.fill: parent
                    spacing: 0

                    // Tab Bar
                    Rectangle {
                        Layout.fillWidth: true
                        Layout.preferredHeight: 40
                        color: root.bgPanelDark
                        radius: 8
                        // bottom corners flat
                        Rectangle {
                            anchors.bottom: parent.bottom
                            anchors.left: parent.left
                            anchors.right: parent.right
                            height: 8
                            color: parent.color
                        }
                        border.color: root.borderColor
                        border.width: 1

                        RowLayout {
                            anchors.fill: parent
                            anchors.margins: 4
                            spacing: 4

                            Repeater {
                                model: ["OTA Runtime", "Digital Key Status", "V2X Status"]
                                Button {
                                    text: modelData
                                    font.pixelSize: 11
                                    font.bold: centerStack.currentIndex === index
                                    Layout.fillWidth: true
                                    Layout.fillHeight: true
                                    onClicked: centerStack.currentIndex = index
                                    background: Rectangle {
                                        color: centerStack.currentIndex === index
                                               ? "#1a2f45"
                                               : (parent.hovered ? "#162030" : "transparent")
                                        radius: 6
                                        border.color: centerStack.currentIndex === index
                                                      ? root.colorCyan : "transparent"
                                        border.width: 1
                                    }
                                    contentItem: Text {
                                        text: parent.text
                                        font: parent.font
                                        color: centerStack.currentIndex === index
                                               ? root.colorCyan : root.textSecondary
                                        horizontalAlignment: Text.AlignHCenter
                                        verticalAlignment: Text.AlignVCenter
                                    }
                                }
                            }
                        }
                    }

                    // Tab Content
                    StackLayout {
                        id: centerStack
                        Layout.fillWidth: true
                        Layout.fillHeight: true
                        currentIndex: 0

                        OtaProcessPanel {
                            cockpitState: apiClient.cockpitState
                        }
                        DigitalKeyProcessPanel {
                            cockpitState: apiClient.cockpitState
                        }
                        V2XProcessPanel {
                            cockpitState: apiClient.cockpitState
                        }
                    }
                }
            }

            // RIGHT: Gateway Decision Panel (fixed 320px)
            GatewayDecisionPanel {
                Layout.preferredWidth: 320
                Layout.minimumWidth: 300
                Layout.maximumWidth: 340
                Layout.fillHeight: true
                cockpitState: apiClient.cockpitState
            }
        }

        // ---- Bottom: Runtime Timeline ----
        RuntimeTimelinePanel {
            Layout.fillWidth: true
            Layout.preferredHeight: 170
            Layout.minimumHeight: 150
            events: apiClient.events
        }
    }
}
