import QtQuick 2.15
import QtQuick.Controls 2.15
import QtQuick.Layouts 1.3

/*
  AegisDrive-themed gauge component. Reusable display of a label, numeric
  value, and unit. Dark theme styling with accent color for the border.

  Properties:
    - label:     Header text (e.g., "Speed")
    - value:     Numeric value to display
    - unit:      Unit text beneath value (e.g., "km/h")
    - gaugeWidth, gaugeHeight: Optional sizing overrides
*/
Rectangle {
    id: gauge
    clip: true
    width: gaugeWidth || 260
    height: gaugeHeight || 230

    property real gaugeWidth: 260
    property real gaugeHeight: 230

    property color backgroundColor: "#121a22"
    property color borderColor: "#49d3b4"
    property color fontColor: "#FFFFFF"
    property color secondaryTextColor: "#8899aa"

    property string label: "Speed"
    property real value: 0
    property string unit: "km/h"

    color: backgroundColor
    border.width: 1
    border.color: borderColor
    radius: 16

    ColumnLayout {
        height: parent.height * 0.7
        anchors.verticalCenter: parent.verticalCenter
        anchors.left: parent.left
        anchors.leftMargin: 36

        Label {
            text: gauge.label
            font.pixelSize: 16
            color: gauge.secondaryTextColor
            font.family: "Montserrat"
            font.bold: Font.DemiBold
        }

        Label {
            text: gauge.value.toFixed(0)
            font.pixelSize: 60
            color: gauge.fontColor
            font.family: "Montserrat"
            font.bold: Font.Bold
        }

        Label {
            text: gauge.unit
            font.pixelSize: 16
            color: gauge.secondaryTextColor
            font.family: "Montserrat"
            font.bold: Font.DemiBold
        }
    }
}
