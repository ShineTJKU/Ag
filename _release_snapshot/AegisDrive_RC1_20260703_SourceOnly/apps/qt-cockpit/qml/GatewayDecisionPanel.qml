import QtQuick 2.15
import QtQuick.Controls 2.15
import QtQuick.Layouts 1.15

// =============================================================================
// GatewayDecisionPanel — Security decision center (320px fixed)
// Visual: Fluent card pattern (MIT — reimplemented), glow border effect
// Features: health status, profile source, binding, identity,
//           last decision glow card, degraded+confirmed explanation
// =============================================================================
Rectangle {
    id: root
    radius: 10
    color: "#101c2a"
    border.color: "#284056"
    border.width: 1
    clip: true

    property var cockpitState: ({})
    readonly property var gw: cockpitState.gateway || ({})

    readonly property string gwDecision: (gw.last_decision || "").toUpperCase()
    readonly property string gwHealth:   (gw.health        || "unknown").toUpperCase()

    function statusColor(s) {
        var v = (s || "").toUpperCase()
        if (v === "ACTIVE"   || v === "HEALTHY"    || v === "ALLOW"      ||
            v === "CONFIRMED"|| v === "CLOUD_API"   || v === "INSTALL_SUCCESS") return "#22c55e"
        if (v === "DEGRADED" || v === "STALE_CACHE" || v === "PARTIAL"   ||
            v === "CANDIDATE") return "#f59e0b"
        if (v === "DENY"     || v === "REJECTED"    || v === "REVOKED"   ||
            v === "UNREACHABLE" || v === "FAIL") return "#ef4444"
        return "#9fb3c8"
    }

    function decisionBorderColor(d) {
        var v = (d || "").toUpperCase()
        if (v === "ALLOW" || v === "CONFIRMED") return "#22c55e"
        if (v === "DENY"  || v === "REJECTED")  return "#ef4444"
        if (v === "CANDIDATE")                  return "#f59e0b"
        return "#284056"
    }

    function decisionBgColor(d) {
        var v = (d || "").toUpperCase()
        if (v === "ALLOW" || v === "CONFIRMED") return Qt.rgba(0.13,0.77,0.37,0.08)
        if (v === "DENY"  || v === "REJECTED")  return Qt.rgba(0.94,0.27,0.27,0.08)
        if (v === "CANDIDATE")                  return Qt.rgba(0.96,0.62,0.07,0.08)
        return "#0d1520"
    }

    // ── Row helper ─────────────────────────────────────────────────────────
    component StatusRow: Item {
        property string label: ""
        property string value: ""
        property color  valColor: "#9fb3c8"
        property bool   showDot: true
        height: 24
        Layout.fillWidth: true

        Row {
            anchors.fill: parent
            spacing: 6

            Rectangle {
                visible: showDot
                width: 6; height: 6; radius: 3
                anchors.verticalCenter: parent.verticalCenter
                color: valColor
            }

            Text {
                text: label
                color: "#9fb3c8"
                font.pixelSize: 11
                width: 100
                anchors.verticalCenter: parent.verticalCenter
            }

            Text {
                text: value
                color: valColor
                font.pixelSize: 11
                font.bold: true
                elide: Text.ElideRight
                width: root.width - 140
                anchors.verticalCenter: parent.verticalCenter
            }
        }
    }

    // ══════════════════════════════════════════════════════════════════════
    ScrollView {
        id: sv
        anchors.fill: parent
        clip: true
        ScrollBar.horizontal.policy: ScrollBar.AlwaysOff
        ScrollBar.vertical.policy: ScrollBar.AsNeeded

        ColumnLayout {
            width: sv.width > 0 ? sv.width - 2 : 316
            spacing: 0

            // ── Header ────────────────────────────────────────────────────
            Rectangle {
                Layout.fillWidth: true
                Layout.preferredHeight: 40
                color: "#0d1520"
                radius: 10
                Rectangle { anchors.bottom: parent.bottom; anchors.left: parent.left; anchors.right: parent.right; height: 8; color: parent.color }
                border.color: "#284056"; border.width: 1

                Row {
                    anchors.fill: parent; anchors.margins: 10; spacing: 8
                    Rectangle { width: 3; height: 22; radius: 2; color: "#ef4444"; anchors.verticalCenter: parent.verticalCenter }
                    Text { text: "Security Decision"; color: "#f8fafc"; font.pixelSize: 13; font.bold: true; anchors.verticalCenter: parent.verticalCenter }
                    Item { Layout.fillWidth: true; width: 10 }
                    Rectangle {
                        anchors.verticalCenter: parent.verticalCenter
                        height: 20; radius: 10
                        color: Qt.rgba(root.statusColor(root.gwHealth).r, root.statusColor(root.gwHealth).g, root.statusColor(root.gwHealth).b, 0.15)
                        border.color: root.statusColor(root.gwHealth); border.width: 1
                        implicitWidth: healthLabel.implicitWidth + 16

                        Text {
                            id: healthLabel
                            anchors.centerIn: parent
                            text: root.gwHealth
                            color: root.statusColor(root.gwHealth)
                            font.pixelSize: 9; font.bold: true
                        }
                    }
                }
            }

            // ── DEGRADED + CONFIRMED explanation ──────────────────────────
            Rectangle {
                Layout.fillWidth: true
                Layout.preferredHeight: 48
                visible: root.gwHealth === "DEGRADED" && (root.gwDecision === "ALLOW" || root.gwDecision === "CONFIRMED")
                color: Qt.rgba(0.96,0.62,0.07,0.1)
                border.color: "#f59e0b"; border.width: 1

                Row {
                    anchors.fill: parent; anchors.margins: 8; spacing: 8
                    Text { text: "⚠"; color: "#f59e0b"; font.pixelSize: 14 }
                    Column {
                        spacing: 2
                        Text { text: "Gateway DEGRADED · Last decision from cache"; color: "#f59e0b"; font.pixelSize: 10; font.bold: true }
                        Text { text: "Profile loaded from stale cache or last successful response"; color: "#9fb3c8"; font.pixelSize: 9 }
                    }
                }
            }

            // ── LAST DECISION CARD ─────────────────────────────────────────
            Rectangle {
                Layout.fillWidth: true
                Layout.preferredHeight: 90
                Layout.margins: 8
                radius: 12
                color: root.decisionBgColor(root.gwDecision)
                border.color: root.decisionBorderColor(root.gwDecision)
                border.width: 2

                // Outer glow simulation (2 nested rectangles)
                Rectangle {
                    anchors.fill: parent; anchors.margins: -3
                    radius: parent.radius + 3
                    color: "transparent"
                    border.color: root.decisionBorderColor(root.gwDecision)
                    border.width: 1
                    opacity: 0.25
                }

                ColumnLayout {
                    anchors.centerIn: parent
                    spacing: 4

                    Text {
                        Layout.alignment: Qt.AlignHCenter
                        text: "LAST DECISION"
                        color: "#9fb3c8"; font.pixelSize: 9; font.bold: true; font.letterSpacing: 2
                    }

                    Text {
                        Layout.alignment: Qt.AlignHCenter
                        text: root.gwDecision === "" ? "NONE" : root.gwDecision
                        color: root.decisionBorderColor(root.gwDecision)
                        font.pixelSize: 30; font.bold: true
                    }
                }

                // Pulse animation on active decision
                SequentialAnimation on opacity {
                    running: root.gwDecision !== "" && root.gwDecision !== "NONE"
                    loops: 3
                    NumberAnimation { to: 0.7; duration: 300 }
                    NumberAnimation { to: 1.0; duration: 300 }
                }
            }

            // ── Status section ────────────────────────────────────────────
            Rectangle {
                Layout.fillWidth: true
                Layout.preferredHeight: statusCol.implicitHeight + 20
                Layout.margins: 8
                radius: 8; color: "#0d1520"; border.color: "#1e3048"; border.width: 1

                ColumnLayout {
                    id: statusCol
                    anchors.fill: parent; anchors.margins: 10; spacing: 2

                    Text { text: "GATEWAY STATUS"; color: "#9fb3c8"; font.pixelSize: 9; font.bold: true; font.letterSpacing: 1 }

                    Rectangle { Layout.fillWidth: true; height: 1; color: "#1e3048"; Layout.topMargin: 2; Layout.bottomMargin: 2 }

                    StatusRow { label: "Gateway Health"; value: root.gwHealth;                        valColor: root.statusColor(root.gwHealth) }
                    StatusRow { label: "Profile Source";  value: (gw.profile_source  || "unknown").toUpperCase(); valColor: root.statusColor(gw.profile_source) }
                    StatusRow { label: "Binding Status";  value: (gw.binding_status  || "unknown").toUpperCase(); valColor: root.statusColor(gw.binding_status) }
                    StatusRow { label: "Identity Status"; value: (gw.identity_status || "unknown").toUpperCase(); valColor: root.statusColor(gw.identity_status) }
                    StatusRow { label: "Authorization";   value: (gw.authorization_status || "unknown").toUpperCase(); valColor: root.statusColor(gw.authorization_status) }
                    StatusRow { label: "Active Grants";   value: String(gw.active_grants || 0); valColor: (gw.active_grants || 0) > 0 ? "#22c55e" : "#9fb3c8" }
                }
            }

            // ── Reason / Domain / Latency ─────────────────────────────────
            Rectangle {
                Layout.fillWidth: true
                Layout.preferredHeight: reasonCol.implicitHeight + 20
                Layout.margins: 8
                Layout.topMargin: 0
                radius: 8; color: "#0d1520"; border.color: "#1e3048"; border.width: 1

                ColumnLayout {
                    id: reasonCol
                    anchors.fill: parent; anchors.margins: 10; spacing: 4

                    Text { text: "DECISION DETAILS"; color: "#9fb3c8"; font.pixelSize: 9; font.bold: true; font.letterSpacing: 1 }

                    Rectangle { Layout.fillWidth: true; height: 1; color: "#1e3048" }

                    Row {
                        spacing: 6; Layout.fillWidth: true
                        Text { text: "Reason Code:"; color: "#9fb3c8"; font.pixelSize: 10; width: 90 }
                        Text { text: (gw.last_reason_code || "—").toUpperCase(); color: root.statusColor(gw.last_decision); font.pixelSize: 10; font.bold: true; elide: Text.ElideRight; width: 160 }
                    }

                    Row {
                        spacing: 6; Layout.fillWidth: true
                        Text { text: "Domain:";      color: "#9fb3c8"; font.pixelSize: 10; width: 90 }
                        Text { text: (gw.domain || "—").toUpperCase(); color: "#38bdf8"; font.pixelSize: 10; font.bold: true }
                    }

                    Row {
                        spacing: 6; Layout.fillWidth: true
                        Text { text: "Latency:";     color: "#9fb3c8"; font.pixelSize: 10; width: 90 }
                        Text { text: gw.latency_ms ? (gw.latency_ms + " ms") : "—"; color: "#2dd4bf"; font.pixelSize: 10; font.bold: true }
                    }

                    Row {
                        spacing: 6; Layout.fillWidth: true
                        Text { text: "Gateway ID:"; color: "#9fb3c8"; font.pixelSize: 10; width: 90 }
                        Text { text: gw.gateway_id || "GW-FLEET-001"; color: "#9fb3c8"; font.pixelSize: 10; elide: Text.ElideRight; width: 160 }
                    }
                }
            }

            // ── Mini Security Score ───────────────────────────────────────
            Rectangle {
                Layout.fillWidth: true
                Layout.preferredHeight: 72
                Layout.margins: 8
                Layout.topMargin: 0
                radius: 8; color: "#0d1520"; border.color: "#1e3048"; border.width: 1

                Column {
                    anchors.fill: parent; anchors.margins: 10; spacing: 6

                    Text { text: "SECURITY ASSESSMENT"; color: "#9fb3c8"; font.pixelSize: 9; font.bold: true; font.letterSpacing: 1 }

                    Row {
                        spacing: 0
                        width: parent.width

                        Repeater {
                            model: [
                                { label: "Identity",    ok: gw.identity_status === "active" || gw.identity_status === "verified" },
                                { label: "Binding",     ok: gw.binding_status === "ACTIVE" || gw.binding_status === "active" },
                                { label: "Profile",     ok: gw.profile_source !== undefined },
                                { label: "Chain",       ok: gw.evidence_anchored || false }
                            ]
                            Column {
                                width: parent.parent.width / 4
                                spacing: 3
                                Rectangle {
                                    anchors.horizontalCenter: parent.horizontalCenter
                                    width: 24; height: 24; radius: 12
                                    color: modelData.ok ? Qt.rgba(0.13,0.77,0.37,0.15) : "#0a1320"
                                    border.color: modelData.ok ? "#22c55e" : "#284056"; border.width: 1
                                    Text { anchors.centerIn: parent; text: modelData.ok ? "✓" : "·"; color: modelData.ok ? "#22c55e" : "#4a5568"; font.pixelSize: 11; font.bold: true }
                                }
                                Text { anchors.horizontalCenter: parent.horizontalCenter; text: modelData.label; color: "#9fb3c8"; font.pixelSize: 8 }
                            }
                        }
                    }
                }
            }

            Item { height: 8 }
        }
    }
}
