import QtQuick 2.15
import QtQuick.Controls 2.15
import QtQuick.Layouts 1.3

/*
  AegisDrive door lock status widget. Shows lock/unlock state for front-left
  and front-right doors with color-coded indicator dots.

  Properties:
    - frontLeft:  Lock state for front-left door (true = locked)
    - frontRight: Lock state for front-right door (true = locked)
*/
Rectangle {
    id: doorLockIndicator
    implicitWidth: 170
    implicitHeight: 100

    property color backgroundColor: "#121a22"
    property color borderColor: "#263645"
    property color fontColor: "#FFFFFF"
    property color secondaryTextColor: "#8899aa"
    property color lockedColor: "#49d3b4"
    property color unlockedColor: "#e74c3c"

    property bool frontLeft: true
    property bool frontRight: true

    color: backgroundColor
    border.width: 1
    border.color: borderColor
    radius: 12

    ColumnLayout {
        anchors.centerIn: parent
        spacing: 5

        Label {
            text: qsTr("Door Lock")
            font.pixelSize: 12
            color: doorLockIndicator.secondaryTextColor
            font.family: "Montserrat"
            Layout.alignment: Qt.AlignHCenter
        }

        RowLayout {
            spacing: 24
            Layout.alignment: Qt.AlignHCenter

            // Front Left
            ColumnLayout {
                spacing: 3
                Layout.alignment: Qt.AlignHCenter

                Rectangle {
                    width: 10
                    height: 10
                    radius: 5
                    color: doorLockIndicator.frontLeft
                           ? doorLockIndicator.lockedColor
                           : doorLockIndicator.unlockedColor
                    Layout.alignment: Qt.AlignHCenter
                }

                Label {
                    text: doorLockIndicator.frontLeft ? qsTr("Locked") : qsTr("Unlocked")
                    font.pixelSize: 11
                    color: doorLockIndicator.fontColor
                    font.family: "Montserrat"
                    Layout.alignment: Qt.AlignHCenter
                }

                Label {
                    text: "FL"
                    font.pixelSize: 9
                    color: doorLockIndicator.secondaryTextColor
                    font.family: "Montserrat"
                    Layout.alignment: Qt.AlignHCenter
                }
            }

            // Front Right
            ColumnLayout {
                spacing: 3
                Layout.alignment: Qt.AlignHCenter

                Rectangle {
                    width: 10
                    height: 10
                    radius: 5
                    color: doorLockIndicator.frontRight
                           ? doorLockIndicator.lockedColor
                           : doorLockIndicator.unlockedColor
                    Layout.alignment: Qt.AlignHCenter
                }

                Label {
                    text: doorLockIndicator.frontRight ? qsTr("Locked") : qsTr("Unlocked")
                    font.pixelSize: 11
                    color: doorLockIndicator.fontColor
                    font.family: "Montserrat"
                    Layout.alignment: Qt.AlignHCenter
                }

                Label {
                    text: "FR"
                    font.pixelSize: 9
                    color: doorLockIndicator.secondaryTextColor
                    font.family: "Montserrat"
                    Layout.alignment: Qt.AlignHCenter
                }
            }
        }
    }
}
