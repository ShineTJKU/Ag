import QtQuick 2.15
import QtQuick.Controls 2.5
import QtQuick.Layouts 1.3

/*
  AegisDrive dashboard shell - integrates speed gauge, gear indicator,
  battery SOC, door lock status, security status cards, OTA status,
  and gateway status into a unified cockpit layout.

  Dark theme optimized for in-vehicle displays.

  Properties:
    - stateModel:    { speed: real, gear: string, soc: real,
                       doorFL: bool, doorFR: bool }
    - gatewayProfile: { binding_status: string, identity_status: string,
                        authorization_status: string, last_decision: string }
*/
Page {
    id: dashboardShell
    clip: true
    Layout.fillHeight: true

    property color backgroundColor: "#0c1117"
    property color cardBackgroundColor: "#121a22"
    property color borderColor: "#263645"
    property color fontColor: "#FFFFFF"
    property color accentColor: "#49d3b4"
    property color secondaryTextColor: "#8899aa"

    // Data model properties (bind from C++ or QML parent)
    property var stateModel: ({
        speed: 0,
        gear: "P",
        soc: 0.0,
        doorFL: true,
        doorFR: true
    })

    property var gatewayProfile: ({
        binding_status: "Unbound",
        identity_status: "Pending",
        authorization_status: "Pending",
        last_decision: "--"
    })

    background: Rectangle {
        anchors.fill: parent
        color: dashboardShell.backgroundColor
    }

    // --- Scrollable content ---
    Flickable {
        anchors.fill: parent
        anchors.margins: 20
        contentHeight: contentColumn.implicitHeight
        clip: true
        boundsBehavior: Flickable.StopAtBounds

        ColumnLayout {
            id: contentColumn
            width: parent.width
            spacing: 16

            // --- Header: Gear + Speed ---
            RowLayout {
                Layout.fillWidth: true
                spacing: 16

                // PRND Gear selector
                Rectangle {
                    id: gearSelector
                    Layout.preferredWidth: 170
                    implicitHeight: 50

                    property color activeColor: dashboardShell.accentColor
                    property color inactiveColor: dashboardShell.cardBackgroundColor
                    property string currentGear: {
                        var g = (dashboardShell.stateModel || {}).gear || "P"
                        return g
                    }
                    property var gearList: ["P", "R", "N", "D"]

                    color: "transparent"

                    RowLayout {
                        spacing: 0
                        anchors.centerIn: parent

                        Repeater {
                            model: gearSelector.gearList

                            delegate: Rectangle {
                                implicitWidth: 38
                                implicitHeight: 38
                                radius: 8
                                color: modelData === gearSelector.currentGear
                                       ? gearSelector.activeColor
                                       : gearSelector.inactiveColor
                                border.width: modelData === gearSelector.currentGear ? 0 : 1
                                border.color: dashboardShell.borderColor

                                Label {
                                    text: modelData
                                    font.pixelSize: 18
                                    font.family: "Montserrat"
                                    font.bold: Font.Bold
                                    color: dashboardShell.fontColor
                                    anchors.centerIn: parent
                                }
                            }
                        }
                    }
                }

                Item { Layout.fillWidth: true }

                // Speed gauge (compact inline)
                Rectangle {
                    Layout.preferredWidth: 140
                    implicitHeight: 50

                    property real speed: (dashboardShell.stateModel || {}).speed || 0

                    color: dashboardShell.cardBackgroundColor
                    border.width: 1
                    border.color: dashboardShell.borderColor
                    radius: 10

                    RowLayout {
                        anchors.centerIn: parent
                        spacing: 4

                        Label {
                            text: speed.toFixed(0)
                            font.pixelSize: 28
                            font.family: "Montserrat"
                            font.bold: Font.Bold
                            color: dashboardShell.fontColor
                        }

                        Label {
                            text: "km/h"
                            font.pixelSize: 12
                            color: dashboardShell.secondaryTextColor
                            font.family: "Montserrat"
                            Layout.alignment: Qt.AlignBottom
                            Layout.bottomMargin: 4
                        }
                    }
                }
            }

            // --- Top Row: Gauge + Door Lock ---
            RowLayout {
                Layout.fillWidth: true
                spacing: 16

                // Main speed gauge (large)
                Rectangle {
                    Layout.preferredWidth: 220
                    Layout.fillHeight: true

                    property real speed: (dashboardShell.stateModel || {}).speed || 0

                    color: dashboardShell.cardBackgroundColor
                    border.width: 1
                    border.color: dashboardShell.accentColor
                    radius: 16

                    ColumnLayout {
                        height: parent.height * 0.7
                        anchors.verticalCenter: parent.verticalCenter
                        anchors.left: parent.left
                        anchors.leftMargin: 28

                        Label {
                            text: qsTr("Speed")
                            font.pixelSize: 14
                            color: dashboardShell.secondaryTextColor
                            font.family: "Montserrat"
                        }

                        Label {
                            text: speed.toFixed(0)
                            font.pixelSize: 52
                            color: dashboardShell.fontColor
                            font.family: "Montserrat"
                            font.bold: Font.Bold
                        }

                        Label {
                            text: "km/h"
                            font.pixelSize: 14
                            color: dashboardShell.secondaryTextColor
                            font.family: "Montserrat"
                        }
                    }
                }

                // Door lock indicator
                Rectangle {
                    Layout.preferredWidth: 170
                    Layout.fillHeight: true

                    property bool fl: (dashboardShell.stateModel || {}).doorFL !== false
                    property bool fr: (dashboardShell.stateModel || {}).doorFR !== false

                    color: dashboardShell.cardBackgroundColor
                    border.width: 1
                    border.color: dashboardShell.borderColor
                    radius: 12

                    ColumnLayout {
                        anchors.centerIn: parent
                        spacing: 5

                        Label {
                            text: qsTr("Door Lock")
                            font.pixelSize: 12
                            color: dashboardShell.secondaryTextColor
                            font.family: "Montserrat"
                            Layout.alignment: Qt.AlignHCenter
                        }

                        RowLayout {
                            spacing: 24
                            Layout.alignment: Qt.AlignHCenter

                            ColumnLayout {
                                spacing: 3
                                Layout.alignment: Qt.AlignHCenter

                                Rectangle {
                                    width: 10
                                    height: 10
                                    radius: 5
                                    color: fl ? dashboardShell.accentColor : "#e74c3c"
                                    Layout.alignment: Qt.AlignHCenter
                                }

                                Label {
                                    text: fl ? qsTr("Locked") : qsTr("Unlocked")
                                    font.pixelSize: 11
                                    color: dashboardShell.fontColor
                                    font.family: "Montserrat"
                                    Layout.alignment: Qt.AlignHCenter
                                }

                                Label {
                                    text: "FL"
                                    font.pixelSize: 9
                                    color: dashboardShell.secondaryTextColor
                                    font.family: "Montserrat"
                                    Layout.alignment: Qt.AlignHCenter
                                }
                            }

                            ColumnLayout {
                                spacing: 3
                                Layout.alignment: Qt.AlignHCenter

                                Rectangle {
                                    width: 10
                                    height: 10
                                    radius: 5
                                    color: fr ? dashboardShell.accentColor : "#e74c3c"
                                    Layout.alignment: Qt.AlignHCenter
                                }

                                Label {
                                    text: fr ? qsTr("Locked") : qsTr("Unlocked")
                                    font.pixelSize: 11
                                    color: dashboardShell.fontColor
                                    font.family: "Montserrat"
                                    Layout.alignment: Qt.AlignHCenter
                                }

                                Label {
                                    text: "FR"
                                    font.pixelSize: 9
                                    color: dashboardShell.secondaryTextColor
                                    font.family: "Montserrat"
                                    Layout.alignment: Qt.AlignHCenter
                                }
                            }
                        }
                    }
                }
            }

            // --- Battery SOC ---
            Rectangle {
                Layout.fillWidth: true
                implicitHeight: 56

                property real soc: (dashboardShell.stateModel || {}).soc || 0.0

                color: dashboardShell.cardBackgroundColor
                border.width: 1
                border.color: dashboardShell.borderColor
                radius: 12

                RowLayout {
                    spacing: 10
                    anchors.centerIn: parent
                    anchors.margins: 10
                    anchors.leftMargin: 16

                    Label {
                        text: soc.toFixed(0) + "%"
                        font.pixelSize: 20
                        font.family: "Montserrat"
                        font.bold: Font.Bold
                        color: soc < 20 ? "#e74c3c"
                             : (soc < 50 ? "#f39c12"
                             : dashboardShell.fontColor)
                    }

                    Label {
                        text: qsTr("SOC")
                        font.pixelSize: 12
                        color: dashboardShell.secondaryTextColor
                        font.family: "Montserrat"
                    }

                    Item { Layout.fillWidth: true }

                    // SOC progress bar
                    Rectangle {
                        width: 120
                        height: 5
                        radius: 3
                        color: dashboardShell.borderColor

                        Rectangle {
                            anchors {
                                left: parent.left
                                top: parent.top
                                bottom: parent.bottom
                            }
                            width: parent.width * Math.min(soc / 100.0, 1.0)
                            radius: 3
                            color: dashboardShell.accentColor
                        }
                    }
                }
            }

            // --- Status Cards Row ---
            RowLayout {
                Layout.fillWidth: true
                spacing: 12

                // Status card 1
                Rectangle {
                    Layout.fillWidth: true
                    implicitHeight: 60

                    color: dashboardShell.cardBackgroundColor
                    border.width: 1
                    border.color: dashboardShell.borderColor
                    radius: 10

                    RowLayout {
                        spacing: 8
                        anchors.centerIn: parent
                        anchors.margins: 10

                        Rectangle {
                            width: 8
                            height: 8
                            radius: 4
                            color: dashboardShell.accentColor
                        }

                        ColumnLayout {
                            spacing: 1
                            Label {
                                text: qsTr("Security")
                                font.pixelSize: 10
                                color: dashboardShell.secondaryTextColor
                                font.family: "Montserrat"
                            }
                            Label {
                                text: qsTr("Active")
                                font.pixelSize: 16
                                color: dashboardShell.fontColor
                                font.family: "Montserrat"
                                font.bold: Font.Bold
                            }
                        }
                    }
                }

                // Status card 2
                Rectangle {
                    Layout.fillWidth: true
                    implicitHeight: 60

                    color: dashboardShell.cardBackgroundColor
                    border.width: 1
                    border.color: dashboardShell.borderColor
                    radius: 10

                    RowLayout {
                        spacing: 8
                        anchors.centerIn: parent
                        anchors.margins: 10

                        Rectangle {
                            width: 8
                            height: 8
                            radius: 4
                            color: dashboardShell.accentColor
                        }

                        ColumnLayout {
                            spacing: 1
                            Label {
                                text: qsTr("Gateway")
                                font.pixelSize: 10
                                color: dashboardShell.secondaryTextColor
                                font.family: "Montserrat"
                            }
                            Label {
                                text: qsTr("Online")
                                font.pixelSize: 16
                                color: dashboardShell.fontColor
                                font.family: "Montserrat"
                                font.bold: Font.Bold
                            }
                        }
                    }
                }
            }

            // --- OTA Status ---
            Rectangle {
                Layout.fillWidth: true
                implicitHeight: 70

                property var otaModel: (dashboardShell.stateModel || {}).ota || {}
                property string version: otaModel.version || "2.1.0"
                property string partition: otaModel.partition || "A"
                property string installStatus: otaModel.installStatus || "Idle"

                color: dashboardShell.cardBackgroundColor
                border.width: 1
                border.color: dashboardShell.borderColor
                radius: 10

                ColumnLayout {
                    anchors.centerIn: parent
                    anchors.margins: 12
                    spacing: 3

                    Label {
                        text: qsTr("OTA Status")
                        font.pixelSize: 11
                        color: dashboardShell.secondaryTextColor
                        font.family: "Montserrat"
                        Layout.alignment: Qt.AlignLeft
                    }

                    RowLayout {
                        spacing: 12

                        Label {
                            text: qsTr("v") + version + " / " + qsTr("Slot") + " " + partition
                            font.pixelSize: 13
                            color: dashboardShell.fontColor
                            font.family: "Montserrat"
                            font.bold: Font.Bold
                        }

                        Rectangle {
                            width: 6
                            height: 6
                            radius: 3
                            color: {
                                if (installStatus === "Idle") return dashboardShell.accentColor
                                if (installStatus === "Downloading") return "#f39c12"
                                if (installStatus === "Installing") return "#3498db"
                                if (installStatus === "Verifying") return "#f39c12"
                                if (installStatus === "Failed") return "#e74c3c"
                                return dashboardShell.accentColor
                            }
                        }

                        Label {
                            text: installStatus
                            font.pixelSize: 12
                            color: dashboardShell.fontColor
                            font.family: "Montserrat"
                        }
                    }
                }
            }

            // --- Gateway Status ---
            Rectangle {
                Layout.fillWidth: true
                implicitHeight: 130

                property var gw: dashboardShell.gatewayProfile || {}

                color: dashboardShell.cardBackgroundColor
                border.width: 1
                border.color: dashboardShell.borderColor
                radius: 10

                function statusColor(s) {
                    switch (s) {
                        case "Bound": case "Verified":
                        case "Authorized": case "Allow":
                            return dashboardShell.accentColor
                        case "Pending": case "Unbound":
                            return "#f39c12"
                        case "Denied": case "Block": case "Revoked":
                            return "#e74c3c"
                        default:
                            return dashboardShell.secondaryTextColor
                    }
                }

                ColumnLayout {
                    anchors.centerIn: parent
                    anchors.margins: 14
                    spacing: 4

                    Label {
                        text: qsTr("Gateway Status")
                        font.pixelSize: 11
                        color: dashboardShell.secondaryTextColor
                        font.family: "Montserrat"
                        Layout.alignment: Qt.AlignLeft
                    }

                    Repeater {
                        model: [
                            { key: "Binding",  val: gw.binding_status        || "--" },
                            { key: "Identity", val: gw.identity_status        || "--" },
                            { key: "Auth",     val: gw.authorization_status   || "--" },
                            { key: "Decision", val: gw.last_decision          || "--" }
                        ]

                        delegate: RowLayout {
                            spacing: 6
                            Layout.fillWidth: true

                            Rectangle {
                                width: 6
                                height: 6
                                radius: 3
                                color: statusColor(modelData.val)
                            }

                            Label {
                                text: modelData.key + ":"
                                font.pixelSize: 10
                                color: dashboardShell.secondaryTextColor
                                font.family: "Montserrat"
                                Layout.preferredWidth: 60
                            }

                            Label {
                                text: modelData.val
                                font.pixelSize: 11
                                color: dashboardShell.fontColor
                                font.family: "Montserrat"
                                font.bold: Font.Bold
                            }
                        }
                    }
                }
            }

            // Bottom spacer for scroll comfort
            Item {
                Layout.fillWidth: true
                implicitHeight: 20
            }
        }
    }
}
