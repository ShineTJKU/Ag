import QtQuick 2.15
import QtQuick.Controls 2.15
import QtQuick.Layouts 1.3

/*
  AegisDrive status display card. Shows a label, value, and status indicator
  dot in the AegisDrive dark theme.

  Properties:
    - label:       Card title text
    - value:       Card value text
    - statusColor: Color for the indicator dot (e.g., "#49d3b4" for normal,
                   "#f39c12" for warning, "#e74c3c" for error)
*/
Rectangle {
    id: statusCard
    width: 200
    height: 80

    property color backgroundColor: "#121a22"
    property color borderColor: "#263645"
    property color fontColor: "#FFFFFF"
    property color secondaryTextColor: "#8899aa"

    property string label: "Status"
    property string value: "--"
    property color statusColor: "#49d3b4"

    color: backgroundColor
    border.width: 1
    border.color: borderColor
    radius: 10

    RowLayout {
        spacing: 10
        anchors.centerIn: parent
        anchors.margins: 12

        // Status indicator dot
        Rectangle {
            width: 10
            height: 10
            radius: 5
            color: statusCard.statusColor
            Layout.alignment: Qt.AlignVCenter
        }

        ColumnLayout {
            spacing: 2
            Layout.alignment: Qt.AlignVCenter

            Label {
                text: statusCard.label
                font.pixelSize: 11
                color: statusCard.secondaryTextColor
                font.family: "Montserrat"
            }

            Label {
                text: statusCard.value
                font.pixelSize: 20
                color: statusCard.fontColor
                font.family: "Montserrat"
                font.bold: Font.Bold
                elide: Text.ElideRight
                maximumLineCount: 1
            }
        }
    }
}
