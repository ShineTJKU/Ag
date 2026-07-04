import QtQuick 2.15
import QtQuick.Layouts 1.3

/*
  General status card component based on the stat panels from
  cppqtdev/Tesla Dashboard.qml (speed stat panel and status icon grid).
  Displays a label, value, and color-coded status indicator dot.
*/
Rectangle {
    id: statusCard
    width: 200
    height: 100

    property color backgroundColor: "#2c2c34"
    property color borderColor: "#68acd9"
    property color fontColor: "#FFFFFF"
    property color secondaryTextColor: "grey"

    property string label: "Status"
    property string value: "--"
    property color statusColor: "#2bbe6d"

    color: backgroundColor
    border.width: 1
    border.color: borderColor
    radius: 12

    RowLayout {
        spacing: 10
        anchors.centerIn: parent
        anchors.margins: 12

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
                font.pixelSize: 12
                color: statusCard.secondaryTextColor
                font.family: "Montserrat"
            }

            Label {
                text: statusCard.value
                font.pixelSize: 22
                color: statusCard.fontColor
                font.family: "Montserrat"
                font.bold: Font.Bold
            }
        }
    }
}
