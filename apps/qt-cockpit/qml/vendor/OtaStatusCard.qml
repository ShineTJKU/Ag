import QtQuick 2.15
import QtQuick.Controls 2.15
import QtQuick.Layouts 1.3

/*
  AegisDrive OTA update status card. Extends the StatusCard concept with
  fields for firmware version, partition slot, and installation state.

  Properties:
    - version:       Firmware version string (e.g., "2.1.0")
    - partition:     Active partition slot (e.g., "A" or "B")
    - installStatus: Current OTA state (e.g., "Idle", "Downloading",
                     "Installing", "Verifying", "Failed")
*/
Rectangle {
    id: otaStatusCard
    implicitWidth: 240
    implicitHeight: 110

    property color backgroundColor: "#121a22"
    property color borderColor: "#263645"
    property color fontColor: "#FFFFFF"
    property color secondaryTextColor: "#8899aa"
    property color accentColor: "#49d3b4"

    property string version: "2.1.0"
    property string partition: "A"
    property string installStatus: "Idle"

    color: backgroundColor
    border.width: 1
    border.color: borderColor
    radius: 10

    ColumnLayout {
        anchors.centerIn: parent
        anchors.margins: 12
        spacing: 5

        Label {
            text: qsTr("OTA Status")
            font.pixelSize: 12
            color: otaStatusCard.secondaryTextColor
            font.family: "Montserrat"
            Layout.alignment: Qt.AlignLeft
        }

        RowLayout {
            spacing: 8
            Layout.fillWidth: true

            Label {
                text: qsTr("Version")
                font.pixelSize: 11
                color: otaStatusCard.secondaryTextColor
                font.family: "Montserrat"
                Layout.preferredWidth: 60
            }

            Label {
                text: otaStatusCard.version
                font.pixelSize: 14
                color: otaStatusCard.fontColor
                font.family: "Montserrat"
                font.bold: Font.Bold
            }
        }

        RowLayout {
            spacing: 8
            Layout.fillWidth: true

            Label {
                text: qsTr("Slot")
                font.pixelSize: 11
                color: otaStatusCard.secondaryTextColor
                font.family: "Montserrat"
                Layout.preferredWidth: 60
            }

            Label {
                text: otaStatusCard.partition
                font.pixelSize: 14
                color: otaStatusCard.fontColor
                font.family: "Montserrat"
                font.bold: Font.Bold
            }
        }

        RowLayout {
            spacing: 8
            Layout.fillWidth: true

            Label {
                text: qsTr("Install")
                font.pixelSize: 11
                color: otaStatusCard.secondaryTextColor
                font.family: "Montserrat"
                Layout.preferredWidth: 60
            }

            Rectangle {
                width: 8
                height: 8
                radius: 4
                color: {
                    if (otaStatusCard.installStatus === "Idle") return otaStatusCard.accentColor
                    if (otaStatusCard.installStatus === "Downloading") return "#f39c12"
                    if (otaStatusCard.installStatus === "Installing") return "#3498db"
                    if (otaStatusCard.installStatus === "Verifying") return "#f39c12"
                    if (otaStatusCard.installStatus === "Failed") return "#e74c3c"
                    return otaStatusCard.accentColor
                }
            }

            Label {
                text: otaStatusCard.installStatus
                font.pixelSize: 14
                color: otaStatusCard.fontColor
                font.family: "Montserrat"
                font.bold: Font.Bold
            }
        }
    }
}
