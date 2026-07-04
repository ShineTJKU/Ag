import QtQuick 2.15
import QtQuick.Controls 2.15
import QtQuick.Layouts 1.3

/*
  AegisDrive gateway security status card. Displays the four key gateway
  security attributes as label-value pairs with status color coding.

  Properties:
    - bindingStatus:        Binding connection state (e.g., "Bound", "Unbound")
    - identityStatus:       Identity validation state (e.g., "Verified", "Pending")
    - authorizationStatus:  Authorization state (e.g., "Authorized", "Denied")
    - lastDecision:         Most recent security decision (e.g., "Allow", "Block")
*/
Rectangle {
    id: gatewayStatusCard
    implicitWidth: 260
    implicitHeight: 150

    property color backgroundColor: "#121a22"
    property color borderColor: "#263645"
    property color fontColor: "#FFFFFF"
    property color secondaryTextColor: "#8899aa"
    property color accentColor: "#49d3b4"

    property string bindingStatus: "Bound"
    property string identityStatus: "Verified"
    property string authorizationStatus: "Authorized"
    property string lastDecision: "Allow"

    color: backgroundColor
    border.width: 1
    border.color: borderColor
    radius: 10

    function statusDotColor(status) {
        switch (status) {
            case "Bound":
            case "Verified":
            case "Authorized":
            case "Allow":
                return accentColor
            case "Pending":
            case "Unbound":
                return "#f39c12"
            case "Denied":
            case "Block":
            case "Revoked":
                return "#e74c3c"
            default:
                return "#8899aa"
        }
    }

    ColumnLayout {
        anchors.centerIn: parent
        anchors.margins: 14
        spacing: 6

        Label {
            text: qsTr("Gateway Status")
            font.pixelSize: 12
            color: gatewayStatusCard.secondaryTextColor
            font.family: "Montserrat"
            Layout.alignment: Qt.AlignLeft
        }

        // Binding Status
        RowLayout {
            spacing: 6
            Layout.fillWidth: true

            Rectangle {
                width: 8
                height: 8
                radius: 4
                color: gatewayStatusCard.statusDotColor(gatewayStatusCard.bindingStatus)
            }

            Label {
                text: qsTr("Binding") + ":"
                font.pixelSize: 11
                color: gatewayStatusCard.secondaryTextColor
                font.family: "Montserrat"
                Layout.preferredWidth: 90
            }

            Label {
                text: gatewayStatusCard.bindingStatus
                font.pixelSize: 12
                color: gatewayStatusCard.fontColor
                font.family: "Montserrat"
                font.bold: Font.Bold
            }
        }

        // Identity Status
        RowLayout {
            spacing: 6
            Layout.fillWidth: true

            Rectangle {
                width: 8
                height: 8
                radius: 4
                color: gatewayStatusCard.statusDotColor(gatewayStatusCard.identityStatus)
            }

            Label {
                text: qsTr("Identity") + ":"
                font.pixelSize: 11
                color: gatewayStatusCard.secondaryTextColor
                font.family: "Montserrat"
                Layout.preferredWidth: 90
            }

            Label {
                text: gatewayStatusCard.identityStatus
                font.pixelSize: 12
                color: gatewayStatusCard.fontColor
                font.family: "Montserrat"
                font.bold: Font.Bold
            }
        }

        // Authorization Status
        RowLayout {
            spacing: 6
            Layout.fillWidth: true

            Rectangle {
                width: 8
                height: 8
                radius: 4
                color: gatewayStatusCard.statusDotColor(gatewayStatusCard.authorizationStatus)
            }

            Label {
                text: qsTr("Auth") + ":"
                font.pixelSize: 11
                color: gatewayStatusCard.secondaryTextColor
                font.family: "Montserrat"
                Layout.preferredWidth: 90
            }

            Label {
                text: gatewayStatusCard.authorizationStatus
                font.pixelSize: 12
                color: gatewayStatusCard.fontColor
                font.family: "Montserrat"
                font.bold: Font.Bold
            }
        }

        // Last Decision
        RowLayout {
            spacing: 6
            Layout.fillWidth: true

            Rectangle {
                width: 8
                height: 8
                radius: 4
                color: gatewayStatusCard.statusDotColor(gatewayStatusCard.lastDecision)
            }

            Label {
                text: qsTr("Decision") + ":"
                font.pixelSize: 11
                color: gatewayStatusCard.secondaryTextColor
                font.family: "Montserrat"
                Layout.preferredWidth: 90
            }

            Label {
                text: gatewayStatusCard.lastDecision
                font.pixelSize: 12
                color: gatewayStatusCard.fontColor
                font.family: "Montserrat"
                font.bold: Font.Bold
            }
        }
    }
}
