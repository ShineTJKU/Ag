import QtQuick 2.15
import QtQuick.Controls 2.15
import QtQuick.Layouts 1.3

/*
  AegisDrive battery SOC indicator with text percentage and progress bar.
  Dark theme styling matching the AegisDrive cockpit color scheme.

  Properties:
    - soc: Battery state of charge (0-100)
*/
Rectangle {
    id: batteryIndicator
    implicitWidth: 160
    implicitHeight: 56

    property color backgroundColor: "#121a22"
    property color fontColor: "#FFFFFF"
    property color secondaryTextColor: "#8899aa"
    property color lowSocColor: "#e74c3c"
    property color mediumSocColor: "#f39c12"
    property color accentColor: "#49d3b4"
    property color progressTrackColor: "#263645"

    property real soc: 90.0

    color: backgroundColor
    radius: 12

    RowLayout {
        spacing: 10
        anchors.centerIn: parent
        anchors.margins: 10

        Label {
            text: batteryIndicator.soc.toFixed(0) + "%"
            font.pixelSize: 20
            font.family: "Montserrat"
            font.bold: Font.Bold
            color: batteryIndicator.soc < 20 ? batteryIndicator.lowSocColor
                 : (batteryIndicator.soc < 50 ? batteryIndicator.mediumSocColor
                 : batteryIndicator.fontColor)
            Layout.alignment: Qt.AlignVCenter
        }

        Label {
            text: qsTr("SOC")
            font.pixelSize: 12
            color: batteryIndicator.secondaryTextColor
            font.family: "Montserrat"
            Layout.alignment: Qt.AlignVCenter
        }
    }

    // Progress bar
    Rectangle {
        anchors {
            left: parent.left
            right: parent.right
            bottom: parent.bottom
            margins: 6
        }
        height: 5
        radius: 3
        color: progressTrackColor

        Rectangle {
            anchors {
                left: parent.left
                top: parent.top
                bottom: parent.bottom
            }
            width: parent.width * Math.min(batteryIndicator.soc / 100.0, 1.0)
            radius: 3
            color: batteryIndicator.accentColor
        }
    }
}
