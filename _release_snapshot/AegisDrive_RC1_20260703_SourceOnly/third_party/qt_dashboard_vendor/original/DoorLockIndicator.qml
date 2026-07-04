import QtQuick 2.15
import QtQuick.Layouts 1.3

/*
  Door lock status indicator extracted from the lock icon concept
  in cppqtdev/Tesla main.qml (topHeader lock IconButton).
  Shows per-door lock/unlock status with colored indicators.
*/
Rectangle {
    id: doorLockIndicator
    implicitWidth: 180
    implicitHeight: 90

    property color backgroundColor: "#1c1d21"
    property color fontColor: "#FFFFFF"
    property color lockedColor: "#2bbe6d"
    property color unlockedColor: "#e74c3c"
    property color secondaryTextColor: "grey"

    property bool frontLeft: true
    property bool frontRight: true

    color: backgroundColor
    radius: 16

    ColumnLayout {
        anchors.centerIn: parent
        spacing: 6

        Label {
            text: qsTr("Door Lock")
            font.pixelSize: 14
            color: doorLockIndicator.secondaryTextColor
            font.family: "Montserrat"
            Layout.alignment: Qt.AlignHCenter
        }

        RowLayout {
            spacing: 20
            Layout.alignment: Qt.AlignHCenter

            ColumnLayout {
                spacing: 2
                Layout.alignment: Qt.AlignHCenter

                Rectangle {
                    width: 12
                    height: 12
                    radius: 6
                    color: doorLockIndicator.frontLeft
                           ? doorLockIndicator.lockedColor
                           : doorLockIndicator.unlockedColor
                    Layout.alignment: Qt.AlignHCenter
                }

                Label {
                    text: doorLockIndicator.frontLeft ? qsTr("Locked") : qsTr("Unlocked")
                    font.pixelSize: 12
                    color: doorLockIndicator.fontColor
                    font.family: "Montserrat"
                    Layout.alignment: Qt.AlignHCenter
                }

                Label {
                    text: "FL"
                    font.pixelSize: 10
                    color: doorLockIndicator.secondaryTextColor
                    font.family: "Montserrat"
                    Layout.alignment: Qt.AlignHCenter
                }
            }

            ColumnLayout {
                spacing: 2
                Layout.alignment: Qt.AlignHCenter

                Rectangle {
                    width: 12
                    height: 12
                    radius: 6
                    color: doorLockIndicator.frontRight
                           ? doorLockIndicator.lockedColor
                           : doorLockIndicator.unlockedColor
                    Layout.alignment: Qt.AlignHCenter
                }

                Label {
                    text: doorLockIndicator.frontRight ? qsTr("Locked") : qsTr("Unlocked")
                    font.pixelSize: 12
                    color: doorLockIndicator.fontColor
                    font.family: "Montserrat"
                    Layout.alignment: Qt.AlignHCenter
                }

                Label {
                    text: "FR"
                    font.pixelSize: 10
                    color: doorLockIndicator.secondaryTextColor
                    font.family: "Montserrat"
                    Layout.alignment: Qt.AlignHCenter
                }
            }
        }
    }
}
