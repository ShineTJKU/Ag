import QtQuick 2.15
import QtQuick.Controls 2.15
import QtQuick.Layouts 1.15

// =============================================================================
// V2XProcessPanel — V2X communication status display (READ-ONLY)
// Shows: last decision, reason code, support count, sender info
// NO message injection buttons — test triggers moved to Test Console
// =============================================================================
Rectangle {
    id: root
    radius: 8
    color: "#101c2a"
    border.color: "#284056"
    border.width: 1
    clip: true

    property var cockpitState: ({})
    readonly property var v2x: cockpitState.v2x || ({})

    property int activeScenario: -1
    property string lastDecision: (v2x.decision || "")
    property string lastReason:   (v2x.reason_code || "")

    function decisionColor(d) {
        var v = (d || "").toUpperCase()
        if (v === "CONFIRMED") return "#22c55e"
        if (v === "CANDIDATE") return "#f59e0b"
        if (v === "REJECTED")  return "#ef4444"
        return "#9fb3c8"
    }

    function decisionBg(d) {
        var v = (d || "").toUpperCase()
        if (v === "CONFIRMED") return Qt.rgba(0.13,0.77,0.37,0.07)
        if (v === "CANDIDATE") return Qt.rgba(0.96,0.62,0.07,0.07)
        if (v === "REJECTED")  return Qt.rgba(0.94,0.27,0.27,0.07)
        return "transparent"
    }

    ColumnLayout {
        anchors.fill: parent
        anchors.margins: 12
        spacing: 10

        // ── Decision Result Card ───────────────────────────────────────────
        Rectangle {
            Layout.fillWidth: true
            Layout.preferredHeight: 100
            radius: 10
            color: "#0d1520"
            border.color: {
                var d = root.lastDecision.toUpperCase()
                if (d === "CONFIRMED") return "#22c55e"
                if (d === "CANDIDATE") return "#f59e0b"
                if (d === "REJECTED")  return "#ef4444"
                return "#284056"
            }
            border.width: 2

            Rectangle { anchors.fill: parent; radius: parent.radius; color: root.decisionBg(root.lastDecision) }

            RowLayout {
                anchors.fill: parent; anchors.margins: 12; spacing: 12

                // Decision big
                Column {
                    Layout.preferredWidth: 130
                    spacing: 4
                    Text { text: "V2X DECISION"; color: "#9fb3c8"; font.pixelSize: 9; font.bold: true; font.letterSpacing: 1 }
                    Text {
                        text: root.lastDecision === "" ? "—" : root.lastDecision.toUpperCase()
                        color: root.decisionColor(root.lastDecision)
                        font.pixelSize: 26; font.bold: true
                    }
                }

                Rectangle { width: 1; height: 60; color: "#284056" }

                // Details grid
                GridLayout {
                    Layout.fillWidth: true; columns: 2; rowSpacing: 4; columnSpacing: 10
                    Text { text: "Reason Code:"; color: "#9fb3c8"; font.pixelSize: 10 }
                    Text { text: root.lastReason || "—"; color: root.decisionColor(root.lastDecision); font.pixelSize: 10; font.bold: true }

                    Text { text: "Support Count:"; color: "#9fb3c8"; font.pixelSize: 10 }
                    Row {
                        spacing: 4
                        Text { text: String(v2x.support_count || 0); color: "#2dd4bf"; font.pixelSize: 10; font.bold: true }
                        Text { text: "/ " + String(v2x.threshold || 3); color: "#9fb3c8"; font.pixelSize: 10 }
                    }

                    Text { text: "Sender ID:"; color: "#9fb3c8"; font.pixelSize: 10 }
                    Text { text: v2x.sender_id || "—"; color: "#38bdf8"; font.pixelSize: 10; elide: Text.ElideRight; Layout.fillWidth: true }

                    Text { text: "Nonce:"; color: "#9fb3c8"; font.pixelSize: 10 }
                    Text { text: v2x.nonce || "—"; color: "#9fb3c8"; font.pixelSize: 10; elide: Text.ElideRight; Layout.fillWidth: true }
                }
            }
        }

        // ── V2X Status Details (read-only) ────────────────────────────────
        Rectangle {
            Layout.fillWidth: true
            Layout.fillHeight: true
            radius: 8
            color: "#0d1520"
            border.color: "#1e3048"
            border.width: 1
            clip: true

            Column {
                anchors.fill: parent
                anchors.margins: 12
                spacing: 10

                Row {
                    spacing: 8
                    Rectangle { width: 3; height: 18; radius: 2; color: "#38bdf8" }
                    Text { text: "V2X RUNTIME STATUS"; color: "#9fb3c8"; font.pixelSize: 10; font.bold: true; font.letterSpacing: 1; anchors.verticalCenter: parent.verticalCenter }
                }

                // Status grid
                GridLayout {
                    width: parent.width
                    columns: 2
                    rowSpacing: 8
                    columnSpacing: 10

                    Text { text: "Decision"; color: "#9fb3c8"; font.pixelSize: 10 }
                    Text {
                        text: root.lastDecision === "" ? "—" : root.lastDecision.toUpperCase()
                        color: root.decisionColor(root.lastDecision); font.pixelSize: 11; font.bold: true
                    }

                    Text { text: "Reason Code"; color: "#9fb3c8"; font.pixelSize: 10 }
                    Text {
                        text: root.lastReason || "—"
                        color: root.decisionColor(root.lastDecision); font.pixelSize: 10; font.bold: true
                        elide: Text.ElideRight; Layout.fillWidth: true
                    }

                    Text { text: "Support Count"; color: "#9fb3c8"; font.pixelSize: 10 }
                    Text {
                        text: String(v2x.support_count || 0) + " / " + String(v2x.threshold || 3)
                        color: "#2dd4bf"; font.pixelSize: 11; font.bold: true
                    }

                    Text { text: "Sender ID"; color: "#9fb3c8"; font.pixelSize: 10 }
                    Text {
                        text: v2x.sender_id || "—"
                        color: "#38bdf8"; font.pixelSize: 10; elide: Text.ElideRight; Layout.fillWidth: true
                    }

                    Text { text: "Nonce"; color: "#9fb3c8"; font.pixelSize: 10 }
                    Text {
                        text: v2x.nonce || "—"
                        color: "#9fb3c8"; font.pixelSize: 10; elide: Text.ElideRight; Layout.fillWidth: true
                    }

                    Text { text: "Message Type"; color: "#9fb3c8"; font.pixelSize: 10 }
                    Text {
                        text: (v2x.message_type || "BSM").toUpperCase()
                        color: "#9fb3c8"; font.pixelSize: 10
                    }
                }

                // Info banner
                Rectangle {
                    width: parent.width
                    height: 40
                    radius: 8
                    color: Qt.rgba(0.22, 0.74, 0.97, 0.06)
                    border.color: "#38bdf8"; border.width: 1

                    Row {
                        anchors.centerIn: parent
                        spacing: 8
                        Text { text: "ℹ"; color: "#38bdf8"; font.pixelSize: 14 }
                        Text {
                            text: "V2X test scenarios are available in Test Console"
                            color: "#9fb3c8"; font.pixelSize: 10
                        }
                    }
                }

                Item { height: 4 }
            }
        }
    }
}
