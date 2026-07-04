import QtQuick 2.15
import QtQuick.Controls 2.5
import QtQuick.Layouts 1.3

/*
  Original dashboard left-panel layout extracted from cppqtdev/Tesla main.qml (leftArea).
  This shell contains the speed gauge, PRND gear selector, battery indicator,
  and status icon grid layout structure.
*/
Page {
    id: dashboardShell
    clip: true
    Layout.fillHeight: true
    Layout.preferredWidth: 580

    property color backgroundColor: "#0E0E0E"
    property color cardBackgroundColor: "#2c2c34"
    property color fontColor: "#FFFFFF"
    property color accentColor: "#439df3"
    property color gearActiveColor: "#439df3"
    property color secondaryTextColor: "grey"

    property int speedValue: 160
    property string speedUnit: "MPH"
    property int batterySoc: 90
    property string currentGear: "D"
    property var gearList: ["N", "D", "P", "R"]

    background: Rectangle {
        anchors.fill: parent
        color: dashboardShell.backgroundColor
    }

    // --- Car model image (top) ---
    Image {
        id: carModel
        anchors.top: parent.top
        anchors.topMargin: 50
        anchors.horizontalCenter: parent.horizontalCenter
        source: "qrc:/Icons/car.png"
    }

    Label {
        id: carLabel
        text: qsTr("Tesla Model 3")
        font.pixelSize: 18
        color: dashboardShell.fontColor
        font.bold: Font.DemiBold
        font.family: "Montserrat"
        anchors {
            horizontalCenter: carModel.horizontalCenter
            top: carModel.bottom
            topMargin: 5
        }
    }

    // --- Speed gauge display ---
    Rectangle {
        id: speedPanel
        clip: true
        anchors {
            left: parent.left
            leftMargin: -20
            top: carLabel.bottom
            topMargin: 80
        }
        width: parent.width * 0.45
        height: 230
        color: dashboardShell.cardBackgroundColor
        border.width: 1
        border.color: dashboardShell.accentColor
        radius: 20

        ColumnLayout {
            height: parent.height * 0.7
            anchors.verticalCenter: parent.verticalCenter
            anchors.left: parent.left
            anchors.leftMargin: 40

            Label {
                text: qsTr("Speed")
                font.pixelSize: 18
                color: dashboardShell.fontColor
                font.family: "Montserrat"
                font.bold: Font.Bold
            }

            Label {
                text: dashboardShell.speedValue
                font.pixelSize: 65
                color: dashboardShell.fontColor
                font.family: "Montserrat"
                font.bold: Font.Bold
            }

            Label {
                text: dashboardShell.speedUnit
                font.pixelSize: 18
                color: dashboardShell.secondaryTextColor
                font.family: "Montserrat"
                font.bold: Font.Bold
            }
        }
    }

    // --- Status icon grid ---
    Item {
        anchors {
            right: parent.right
            rightMargin: 5
            top: carLabel.bottom
            topMargin: 80
        }
        width: parent.width * 0.55
        height: 230

        ColumnLayout {
            height: parent.height * 0.8
            anchors.verticalCenter: parent.verticalCenter
            anchors.left: parent.left
            anchors.leftMargin: 10

            Label {
                text: qsTr("Status")
                font.pixelSize: 18
                color: dashboardShell.fontColor
                font.family: "Montserrat"
                font.bold: Font.Bold
            }

            RowLayout {
                spacing: 15
                Repeater {
                    model: 4
                    Rectangle {
                        implicitWidth: 55
                        implicitHeight: 55
                        radius: 16
                        color: "#2f2f39"
                        border.width: 1
                        border.color: "grey"
                    }
                }
            }

            RowLayout {
                spacing: 15
                width: parent.width
                Repeater {
                    model: 3
                    Rectangle {
                        implicitWidth: 55
                        implicitHeight: 55
                        radius: 16
                        color: "#2f2f39"
                        border.width: 1
                        border.color: "grey"
                    }
                }
            }
        }
    }

    // --- PRND Gear selector (bottom) ---
    Pane {
        id: gearSelector
        padding: 0
        leftInset: 0
        rightInset: 0
        implicitWidth: gearLayout.implicitWidth
        implicitHeight: 60
        anchors {
            horizontalCenter: carModel.horizontalCenter
            bottom: parent.bottom
            bottomMargin: 20
        }

        background: Rectangle {
            implicitHeight: gearSelector.implicitHeight
            implicitWidth: gearSelector.implicitWidth
            color: "#1c1d21"
            radius: 16
        }

        RowLayout {
            id: gearLayout
            spacing: 0
            anchors.verticalCenter: parent.verticalCenter

            Repeater {
                model: dashboardShell.gearList

                delegate: Rectangle {
                    implicitHeight: gearSelector.implicitHeight - 1
                    implicitWidth: gearLabel.implicitWidth + 106
                    radius: 16
                    color: modelData === dashboardShell.currentGear
                           ? dashboardShell.gearActiveColor : "transparent"

                    Label {
                        id: gearLabel
                        text: modelData
                        font.pixelSize: 20
                        font.family: "Montserrat"
                        color: dashboardShell.fontColor
                        anchors.centerIn: parent
                    }
                }
            }
        }
    }
}
