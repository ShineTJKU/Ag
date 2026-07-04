import QtQuick 2.15
import QtQuick.Layouts 1.3

/*
  Speed gauge component extracted from cppqtdev/Tesla Dashboard.qml.
  Displays a large numeric value with a label and unit beneath it.
*/
Rectangle {
    id: gauge
    clip: true
    width: 250
    height: 230

    property color backgroundColor: "#2c2c34"
    property color borderColor: "#68acd9"
    property color fontColor: "#FFFFFF"
    property color secondaryTextColor: "grey"

    property string label: "Speed"
    property real value: 160
    property string unit: "km/h"

    color: backgroundColor
    border.width: 1
    border.color: borderColor
    radius: 20

    ColumnLayout {
        height: parent.height * 0.7
        anchors.verticalCenter: parent.verticalCenter
        anchors.left: parent.left
        anchors.leftMargin: 40

        Label {
            text: gauge.label
            font.pixelSize: 18
            color: gauge.fontColor
            font.family: "Montserrat"
            font.bold: Font.Bold
        }

        Label {
            text: gauge.value.toFixed(0)
            font.pixelSize: 65
            color: gauge.fontColor
            font.family: "Montserrat"
            font.bold: Font.Bold
        }

        Label {
            text: gauge.unit
            font.pixelSize: 18
            color: gauge.secondaryTextColor
            font.family: "Montserrat"
            font.bold: Font.Bold
        }
    }
}
