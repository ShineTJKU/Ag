import QtQuick 2.15
import QtQuick.Controls 2.15
import QtQuick.Layouts 1.15

// =============================================================================
// RuntimeTimelinePanel — Security event stream (READ-ONLY display)
// Left: time | Center: type badge | Right: decision badge + reason + summary
// Latest event on top, max 100 entries
// NO Clear button — moved to Test Console Runtime Tools
// =============================================================================
Rectangle {
    id: root
    radius: 10
    color: "#101c2a"
    border.color: "#284056"
    border.width: 1
    clip: true

    property var events: []

    function typeColor(t) {
        var v = (t || "").toUpperCase()
        if (v === "OTA" || v === "INSTALL")        return "#2dd4bf"
        if (v === "DIGITAL_KEY" || v === "DK")     return "#38bdf8"
        if (v === "V2X")                           return "#a78bfa"
        if (v === "GATEWAY" || v === "SECURITY")   return "#f59e0b"
        if (v === "SIGNAL"  || v === "INFO")       return "#64748b"
        return "#9fb3c8"
    }

    function decisionColor(d) {
        var v = (d || "").toUpperCase()
        if (v === "ALLOW" || v === "CONFIRMED" || v === "INSTALL_SUCCESS") return "#22c55e"
        if (v === "CANDIDATE" || v === "THRESHOLD_NOT_MET") return "#f59e0b"
        if (v === "DENY" || v === "REJECTED" || v === "FAIL" || v === "FAILED") return "#ef4444"
        return "#9fb3c8"
    }

    function decisionBg(d) {
        var v = (d || "").toUpperCase()
        if (v === "ALLOW" || v === "CONFIRMED" || v === "INSTALL_SUCCESS") return Qt.rgba(0.13,0.77,0.37,0.12)
        if (v === "CANDIDATE") return Qt.rgba(0.96,0.62,0.07,0.12)
        if (v === "DENY" || v === "REJECTED" || v === "FAIL" || v === "FAILED") return Qt.rgba(0.94,0.27,0.27,0.12)
        return Qt.rgba(0.3,0.3,0.3,0.1)
    }

    ColumnLayout {
        anchors.fill: parent
        spacing: 0

        // ── Header bar ─────────────────────────────────────────────────────
        Rectangle {
            Layout.fillWidth: true
            Layout.preferredHeight: 36
            color: "#0d1520"
            radius: 10
            Rectangle { anchors.bottom: parent.bottom; anchors.left: parent.left; anchors.right: parent.right; height: 8; color: parent.color }
            border.color: "#284056"; border.width: 1

            RowLayout {
                anchors.fill: parent; anchors.margins: 8; spacing: 8

                Rectangle { width: 3; height: 18; radius: 2; color: "#38bdf8" }
                Text { text: "Runtime Events"; color: "#f8fafc"; font.pixelSize: 12; font.bold: true }
                Text { text: "(" + root.events.length + ")"; color: "#9fb3c8"; font.pixelSize: 10 }

                Item { Layout.fillWidth: true }

                // Refresh btn (read-only operation)
                Rectangle {
                    height: 24; width: 70; radius: 6
                    color: maRefresh.containsMouse ? "#162030" : "transparent"
                    border.color: "#284056"; border.width: 1
                    Text { anchors.centerIn: parent; text: "⟳ Refresh"; color: "#9fb3c8"; font.pixelSize: 10 }
                    MouseArea { id: maRefresh; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor; onClicked: apiClient.refresh() }
                }
            }
        }

        // ── Column headers ─────────────────────────────────────────────────
        Rectangle {
            Layout.fillWidth: true
            height: 22
            color: "#0b1420"
            border.color: "#1e3048"; border.width: 0

            Row {
                anchors.fill: parent; anchors.leftMargin: 8; anchors.rightMargin: 8
                spacing: 0

                Text { text: "TIME";     color: "#4a5568"; font.pixelSize: 9; font.bold: true; width: 68 }
                Text { text: "TYPE";     color: "#4a5568"; font.pixelSize: 9; font.bold: true; width: 90 }
                Text { text: "DECISION"; color: "#4a5568"; font.pixelSize: 9; font.bold: true; width: 110 }
                Text { text: "REASON / SUMMARY"; color: "#4a5568"; font.pixelSize: 9; font.bold: true }
            }
        }

        // ── Event list ─────────────────────────────────────────────────────
        ListView {
            id: eventList
            Layout.fillWidth: true
            Layout.fillHeight: true
            clip: true
            model: root.events
            verticalLayoutDirection: ListView.BottomToTop  // newest visible at bottom, but we actually want top
            delegate: eventDelegate

            // Empty state
            Text {
                visible: root.events.length === 0
                anchors.centerIn: parent
                text: "No events yet — start an OTA / Digital Key / V2X operation"
                color: "#4a5568"; font.pixelSize: 11; font.italic: true
            }

            ScrollBar.vertical: ScrollBar {
                policy: ScrollBar.AsNeeded
                contentItem: Rectangle { radius: 4; color: "#284056" }
                background: Rectangle { color: "transparent" }
            }
        }

        Component {
            id: eventDelegate

            Rectangle {
                width: eventList.width
                height: 28
                color: index % 2 === 0 ? "#0d1829" : "#0b1420"

                // Highlight newest
                Rectangle {
                    visible: index === root.events.length - 1
                    anchors.left: parent.left; width: 2; height: parent.height
                    color: root.decisionColor(modelData.decision || "")
                }

                Row {
                    anchors.fill: parent; anchors.leftMargin: 10; anchors.rightMargin: 6
                    spacing: 0

                    // Time
                    Text {
                        text: {
                            var t = modelData.time || modelData.timestamp || ""
                            if (t.length > 8) t = t.slice(-8)
                            return t
                        }
                        color: "#4a6080"; font.pixelSize: 10; width: 68
                        anchors.verticalCenter: parent.verticalCenter
                    }

                    // Type badge
                    Rectangle {
                        height: 18; radius: 4; width: 82
                        anchors.verticalCenter: parent.verticalCenter
                        color: Qt.rgba(root.typeColor(modelData.type).r, root.typeColor(modelData.type).g, root.typeColor(modelData.type).b, 0.12)
                        border.color: root.typeColor(modelData.type); border.width: 1

                        Text {
                            anchors.centerIn: parent
                            text: (modelData.type || "EVENT").toUpperCase()
                            color: root.typeColor(modelData.type); font.pixelSize: 9; font.bold: true
                        }
                    }

                    Item { width: 8 }

                    // Decision badge
                    Rectangle {
                        height: 18; radius: 4; width: 100
                        anchors.verticalCenter: parent.verticalCenter
                        color: root.decisionBg(modelData.decision)
                        visible: (modelData.decision || "") !== ""

                        Text {
                            anchors.centerIn: parent
                            text: (modelData.decision || "").toUpperCase()
                            color: root.decisionColor(modelData.decision); font.pixelSize: 9; font.bold: true
                        }
                    }

                    Item { width: 8 }

                    // Reason + Summary
                    Text {
                        text: {
                            var r = modelData.reason_code || ""
                            var s = modelData.summary || modelData.message || ""
                            return r ? (r + (s ? "  ·  " + s : "")) : s
                        }
                        color: "#9fb3c8"; font.pixelSize: 10
                        elide: Text.ElideRight
                        width: parent.width - 280
                        anchors.verticalCenter: parent.verticalCenter
                    }
                }
            }
        }
    }
}
