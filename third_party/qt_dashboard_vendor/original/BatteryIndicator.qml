import QtQuick 2.15
import QtQuick.Layouts 1.3

/*
  Battery charge indicator extracted from cppqtdev/Tesla Dashboard.qml.
  Displays battery SOC percentage with an optional battery icon.
  Includes a progress bar variant inspired by RoundProgressBar.qml.
*/
Rectangle {
    id: batteryIndicator
    implicitWidth: batteryLayout.implicitWidth + 24
    implicitHeight: 50

    property color backgroundColor: "#1c1d21"
    property color fontColor: "#FFFFFF"
    property color secondaryTextColor: "grey"
    property color progressColor: "#2bbe6d"

    property real soc: 90.0
    property bool showIcon: true
    property string iconSource: "qrc:/Icons/battery.svg"
    property bool showProgressBar: false

    color: backgroundColor
    radius: 16

    RowLayout {
        id: batteryLayout
        spacing: 10
        anchors.centerIn: parent
        anchors.margins: 12

        Label {
            text: batteryIndicator.soc.toFixed(0) + " %"
            font.pixelSize: 20
            font.family: "Montserrat"
            color: batteryIndicator.soc < 20 ? "#e74c3c"
                 : (batteryIndicator.soc < 50 ? "#f39c12"
                 : batteryIndicator.fontColor)
            Layout.alignment: Qt.AlignVCenter
        }

        Image {
            visible: batteryIndicator.showIcon
            Layout.alignment: Qt.AlignVCenter
            source: batteryIndicator.iconSource
            width: 32
            height: 32
        }
    }

    // Progress bar overlay (optional)
    Rectangle {
        visible: batteryIndicator.showProgressBar
        anchors {
            left: parent.left
            right: parent.right
            bottom: parent.bottom
            margins: 4
        }
        height: 6
        radius: 3
        color: "#2f2f39"

        Rectangle {
            anchors {
                left: parent.left
                top: parent.top
                bottom: parent.bottom
            }
            width: parent.width * (batteryIndicator.soc / 100.0)
            radius: 3
            color: batteryIndicator.progressColor
        }
    }
}
