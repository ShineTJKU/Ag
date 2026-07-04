import QtQuick 2.15
import QtQuick.Controls 2.15

Rectangle {
    property string label: ""
    property string value: ""
    property color valueColor: "#f7fbff"
    implicitWidth: 150
    implicitHeight: 82
    radius: 8
    color: "#1a2731"
    border.color: "#314453"

    Column {
        anchors.fill: parent
        anchors.margins: 12
        spacing: 8
        Text { text: label; color: "#8da1af"; font.pixelSize: 13; elide: Text.ElideRight; width: parent.width }
        Text { text: value; color: valueColor; font.pixelSize: 24; font.bold: true; elide: Text.ElideRight; width: parent.width }
    }
}
