import QtQuick 2.15
import QtQuick.Controls 2.15
import QtQuick.Layouts 1.15

// =============================================================================
// DigitalKeyProcessPanel — Digital key status display (READ-ONLY)
// Shows: last decision, key ID, reason code, profile source, door lock state
// NO test scenario cards — test triggers moved to Test Console
// =============================================================================
Rectangle {
    id: root
    radius: 8
    color: "#101c2a"
    border.color: "#284056"
    border.width: 1
    clip: true

    property var cockpitState: ({})
    readonly property var dk: cockpitState.digital_key || ({})

    // Track last result
    property string lastDecision:  (dk.decision   || "")
    property string lastReason:    (dk.reason_code || "")
    property string lastKeyId:     (dk.key_id      || "")
    property int    activeScenario: -1

    function decisionColor(d) {
        var v = (d || "").toUpperCase()
        if (v === "ALLOW" || v === "CONFIRMED") return "#22c55e"
        if (v === "DENY"  || v === "REJECTED")  return "#ef4444"
        return "#9fb3c8"
    }

    function sendKey(keyType, keyId) {
        root.activeScenario = keyType
        root.lastKeyId = keyId
        apiClient.checkDigitalKey(keyId)
    }

    ColumnLayout {
        anchors.fill: parent
        anchors.margins: 12
        spacing: 10

        // ── Result Card ────────────────────────────────────────────────────
        Rectangle {
            Layout.fillWidth: true
            Layout.preferredHeight: 90
            radius: 10
            color: "#0d1520"
            border.color: {
                var d = root.lastDecision.toUpperCase()
                if (d === "ALLOW") return "#22c55e"
                if (d === "DENY")  return "#ef4444"
                return "#284056"
            }
            border.width: 2

            Rectangle {
                anchors.fill: parent; radius: parent.radius
                color: {
                    var d = root.lastDecision.toUpperCase()
                    if (d === "ALLOW") return Qt.rgba(0.13,0.77,0.37,0.07)
                    if (d === "DENY")  return Qt.rgba(0.94,0.27,0.27,0.07)
                    return "transparent"
                }
            }

            RowLayout {
                anchors.fill: parent; anchors.margins: 12; spacing: 14

                Column {
                    Layout.preferredWidth: 100
                    spacing: 4
                    Text { text: "LAST DECISION"; color: "#9fb3c8"; font.pixelSize: 9; font.bold: true; font.letterSpacing: 1 }
                    Text {
                        text: root.lastDecision === "" ? "—" : root.lastDecision.toUpperCase()
                        color: root.decisionColor(root.lastDecision)
                        font.pixelSize: 28; font.bold: true
                    }
                }

                Rectangle { width: 1; height: 60; color: "#284056" }

                Column {
                    Layout.fillWidth: true; spacing: 6
                    Row {
                        spacing: 8
                        Text { text: "Key ID:";     color: "#9fb3c8"; font.pixelSize: 10; width: 70 }
                        Text { text: root.lastKeyId || "—"; color: "#f8fafc"; font.pixelSize: 10; elide: Text.ElideRight; width: 140 }
                    }
                    Row {
                        spacing: 8
                        Text { text: "Reason Code:"; color: "#9fb3c8"; font.pixelSize: 10; width: 70 }
                        Text { text: root.lastReason || "—"; color: root.decisionColor(root.lastDecision); font.pixelSize: 10; font.bold: true }
                    }
                    Row {
                        spacing: 8
                        Text { text: "Profile Src:"; color: "#9fb3c8"; font.pixelSize: 10; width: 70 }
                        Text { text: (dk.profile_source || "—"); color: "#38bdf8"; font.pixelSize: 10 }
                    }
                    Row {
                        spacing: 8
                        Text { text: "Door Lock:"; color: "#9fb3c8"; font.pixelSize: 10; width: 70 }
                        Text { text: (dk.door_locked ? "LOCKED" : "UNLOCKED"); color: dk.door_locked ? "#22c55e" : "#f59e0b"; font.pixelSize: 10; font.bold: true }
                    }
                }
            }
        }

        // Bind result updates
        Connections {
            target: dk !== undefined ? root : null
            function onCockpitStateChanged() {
                var d = cockpitState.digital_key || {}
                if (d.decision) root.lastDecision = d.decision
                if (d.reason_code) root.lastReason = d.reason_code
            }
        }

        // ── DK Status Details (read-only) ─────────────────────────────────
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
                    Rectangle { width: 3; height: 18; radius: 2; color: "#2dd4bf" }
                    Text { text: "DIGITAL KEY RUNTIME STATUS"; color: "#9fb3c8"; font.pixelSize: 10; font.bold: true; font.letterSpacing: 1; anchors.verticalCenter: parent.verticalCenter }
                }

                GridLayout {
                    width: parent.width
                    columns: 2
                    rowSpacing: 8
                    columnSpacing: 10

                    Text { text: "Last Decision"; color: "#9fb3c8"; font.pixelSize: 10 }
                    Text {
                        text: root.lastDecision === "" ? "—" : root.lastDecision.toUpperCase()
                        color: root.decisionColor(root.lastDecision); font.pixelSize: 11; font.bold: true
                    }

                    Text { text: "Key ID"; color: "#9fb3c8"; font.pixelSize: 10 }
                    Text {
                        text: root.lastKeyId || (dk.key_id || "—")
                        color: "#f8fafc"; font.pixelSize: 10; elide: Text.ElideRight; Layout.fillWidth: true
                    }

                    Text { text: "Reason Code"; color: "#9fb3c8"; font.pixelSize: 10 }
                    Text {
                        text: root.lastReason || "—"
                        color: root.decisionColor(root.lastDecision); font.pixelSize: 10; font.bold: true
                    }

                    Text { text: "Profile Source"; color: "#9fb3c8"; font.pixelSize: 10 }
                    Text {
                        text: dk.profile_source || "—"
                        color: "#38bdf8"; font.pixelSize: 10
                    }

                    Text { text: "Door Lock State"; color: "#9fb3c8"; font.pixelSize: 10 }
                    Text {
                        text: dk.door_locked ? "LOCKED" : "UNLOCKED"
                        color: dk.door_locked ? "#22c55e" : "#f59e0b"; font.pixelSize: 10; font.bold: true
                    }

                    Text { text: "Grant Status"; color: "#9fb3c8"; font.pixelSize: 10 }
                    Text {
                        text: (dk.grant_status || "—").toUpperCase()
                        color: root.decisionColor(dk.grant_status); font.pixelSize: 10; font.bold: true
                    }
                }

                // Info banner
                Rectangle {
                    width: parent.width
                    height: 40
                    radius: 8
                    color: Qt.rgba(0.18, 0.83, 0.75, 0.06)
                    border.color: "#2dd4bf"; border.width: 1

                    Row {
                        anchors.centerIn: parent
                        spacing: 8
                        Text { text: "ℹ"; color: "#2dd4bf"; font.pixelSize: 14 }
                        Text {
                            text: "Digital key test scenarios are available in Test Console"
                            color: "#9fb3c8"; font.pixelSize: 10
                        }
                    }
                }

                Item { height: 4 }
            }
        }

        Item { Layout.fillHeight: true }
    }
}
