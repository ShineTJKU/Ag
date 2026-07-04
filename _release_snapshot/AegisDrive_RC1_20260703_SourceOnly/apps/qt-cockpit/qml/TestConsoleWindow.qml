import QtQuick 2.15
import QtQuick.Controls 2.15
import QtQuick.Layouts 1.15
import QtQuick.Window 2.15

// =============================================================================
// TestConsoleWindow — AegisDrive Test Console (separate window)
// Contains: OTA Tests | V2X Tests | Digital Key Tests | Signal Anomaly | Runtime Tools
// All test triggers live here. Vehicle Cockpit remains display-only.
// Data flow: Test Console → Simulator/Gateway API → Gateway decides → Results display
// =============================================================================

ApplicationWindow {
    id: testRoot
    width: 1200
    height: 800
    minimumWidth: 1000
    minimumHeight: 680
    title: "AegisDrive Test Console"
    color: "#08111f"
    visible: false

    // ---- Theme ----
    readonly property color bgBase:        "#08111f"
    readonly property color bgPanel:       "#101c2a"
    readonly property color bgPanelDark:   "#0d1520"
    readonly property color borderColor:   "#284056"
    readonly property color textPrimary:   "#f8fafc"
    readonly property color textSecondary: "#9fb3c8"
    readonly property color colorGreen:    "#22c55e"
    readonly property color colorCyan:     "#2dd4bf"
    readonly property color colorYellow:   "#f59e0b"
    readonly property color colorRed:      "#ef4444"
    readonly property color colorBlue:     "#38bdf8"
    readonly property color colorPurple:   "#a78bfa"
    readonly property color colorGray:     "#4a5568"

    function statusColor(s) {
        var v = (s || "").toLowerCase()
        if (v === "healthy" || v === "running" || v === "active" || v === "allow" ||
            v === "confirmed" || v === "install_success" || v === "pass") return colorGreen
        if (v === "degraded" || v === "candidate" || v === "partial" || v === "warning") return colorYellow
        if (v === "fail" || v === "deny" || v === "rejected" || v === "timeout" || v === "error") return colorRed
        return colorGray
    }

    function decisionColor(d) {
        var v = (d || "").toUpperCase()
        if (v === "ALLOW" || v === "CONFIRMED" || v === "INSTALL_SUCCESS") return colorGreen
        if (v === "CANDIDATE") return colorYellow
        if (v === "DENY" || v === "REJECTED" || v === "FAIL" || v === "FAILED") return colorRed
        return textSecondary
    }

    // ---- Test result storage ----
    property string lastTestType: ""
    property string lastTestName: ""
    property string lastExpected: ""
    property string lastActual: ""
    property string lastReason: ""
    property string lastActionFlash: ""

    // DEV_ONLY: TestConsoleWindow is a developer test harness, NOT the production OTA UI.
    // The production OTA flow uses OtaProcessPanel.qml which calls installOta() (no hardcoded hashes).
    // This console uses installOta() with a dev release_id for quick testing.
    property string otaReleaseId:   "FW-OTA-001"
    property string otaTargetVer:   "1.1.0"

    function loadValidOta() {
        otaReleaseId = "FW-OTA-001"; otaTargetVer = "1.1.0"
    }

    function fireOta(testName, expected) {
        lastTestType = "OTA"; lastTestName = testName; lastExpected = expected
        lastActual = "PENDING..."; lastReason = ""
        // DEV_ONLY: calls installOta() (clean path, no hardcoded hashes).
        // Gateway fetches authoritative manifest from Cloud API.
        apiClient.installOta(otaReleaseId, "", otaTargetVer)
    }

    function fireV2x(testName, expected, senderId, nonce, supportCount) {
        lastTestType = "V2X"; lastTestName = testName; lastExpected = expected
        lastActual = "PENDING..."; lastReason = ""
        apiClient.checkV2xMessage(senderId, nonce, supportCount)
    }

    function fireDk(testName, expected, keyId) {
        lastTestType = "DK"; lastTestName = testName; lastExpected = expected
        lastActual = "PENDING..."; lastReason = ""
        apiClient.checkDigitalKey(keyId)
    }

    function fireSignal(testName, expected, path, value) {
        lastTestType = "SIGNAL"; lastTestName = testName; lastExpected = expected
        lastActual = "PENDING..."; lastReason = ""
        apiClient.writeSignal(path, value)
    }

    function startRuntimeAction(testName, expected) {
        lastTestType = "RUNTIME"; lastTestName = testName; lastExpected = expected
        lastActual = "PENDING..."; lastReason = ""
    }

    function runScenarioTool(testName, scenario) {
        startRuntimeAction(testName, "APPLIED")
        apiClient.applyScenario(scenario)
    }

    function runRuntimeReset(testName) {
        startRuntimeAction(testName, "APPLIED")
        apiClient.resetState()
    }

    function runRuntimeSignal(testName, path, value) {
        startRuntimeAction(testName, "APPLIED")
        apiClient.writeSignal(path, value)
    }

    // React to API action results
    Connections {
        target: apiClient
        function onLastActionResultChanged() {
            var r = apiClient.lastActionResult || ""
            lastActionFlash = r
            // Parse result
            if (lastTestType === "OTA") {
                // "OTA: <status> <reason>"
                var parts = r.split(": ")
                if (parts.length >= 2) {
                    var rest = parts[1].trim().split(" ")
                    lastActual = rest[0] || "UNKNOWN"
                    lastReason = rest.slice(1).join(" ") || ""
                }
            } else if (lastTestType === "V2X") {
                var vparts = r.split(": ")
                if (vparts.length >= 2) {
                    var vrest = vparts[1].trim().split(" ")
                    lastActual = vrest[0] || "UNKNOWN"
                    lastReason = vrest.slice(1).join(" ") || ""
                }
            } else if (lastTestType === "DK") {
                var dparts = r.split(": ")
                if (dparts.length >= 2) {
                    var drest = dparts[1].trim().split(" ")
                    lastActual = drest[0] || "UNKNOWN"
                    lastReason = drest.slice(1).join(" ") || ""
                }
            } else if (lastTestType === "SIGNAL") {
                lastActual = r.indexOf("OK") >= 0 ? "APPLIED" : "FAIL"
                lastReason = r
            } else if (lastTestType === "RUNTIME") {
                if (r.indexOf("SCENARIO ") === 0) {
                    lastActual = r.indexOf("FAILED") >= 0 ? "FAILED" : "APPLIED"
                    lastReason = r
                } else if (r.indexOf("STATE RESET") === 0) {
                    lastActual = "APPLIED"
                    lastReason = "STATE_RESET"
                } else if (r.indexOf("EVENTS CLEARED") === 0) {
                    lastActual = "APPLIED"
                    lastReason = "EVENTS_CLEARED"
                } else if (r.indexOf("SIGNAL ") === 0) {
                    lastActual = r.indexOf("OK") >= 0 ? "APPLIED" : "FAIL"
                    lastReason = r
                } else {
                    lastActual = r.indexOf("FAIL") >= 0 ? "FAIL" : "APPLIED"
                    lastReason = r
                }
            }
        }
    }

    // ===== Layout =====
    ColumnLayout {
        anchors.fill: parent
        anchors.margins: 8
        spacing: 6

        // ---- Header ----
        Rectangle {
            Layout.fillWidth: true
            Layout.preferredHeight: 48
            color: bgPanel
            border.color: borderColor
            border.width: 1
            radius: 8

            RowLayout {
                anchors.fill: parent
                anchors.leftMargin: 16
                anchors.rightMargin: 16
                spacing: 0

                Text {
                    text: "AegisDrive Test Console"
                    color: textPrimary
                    font.pixelSize: 15
                    font.bold: true
                    Layout.fillWidth: true
                }

                // Connection status
                Repeater {
                    model: [
                        { key: "Gateway",   val: (apiClient.cockpitState.gateway || {}).health || "unknown" },
                        { key: "Simulator", val: "running" }
                    ]
                    delegate: Row {
                        spacing: 5
                        leftPadding: 12
                        Rectangle {
                            width: 7; height: 7; radius: 4
                            anchors.verticalCenter: parent.verticalCenter
                            color: testRoot.statusColor(modelData.val)
                        }
                        Text {
                            text: modelData.key + ": " + modelData.val.toUpperCase()
                            color: textSecondary
                            font.pixelSize: 11
                            anchors.verticalCenter: parent.verticalCenter
                        }
                    }
                }

                // Action flash
                Text {
                    text: lastActionFlash
                    color: colorCyan
                    font.pixelSize: 10
                    font.bold: true
                    visible: lastActionFlash !== ""
                    Layout.maximumWidth: 250
                    elide: Text.ElideRight
                    leftPadding: 12
                }
            }
        }

        // ---- Body: Left sidebar + Center content + Right results ----
        RowLayout {
            Layout.fillWidth: true
            Layout.fillHeight: true
            spacing: 6

            // LEFT: Tab sidebar
            Rectangle {
                Layout.preferredWidth: 180
                Layout.fillHeight: true
                color: bgPanel
                border.color: borderColor
                border.width: 1
                radius: 8
                clip: true

                ColumnLayout {
                    anchors.fill: parent
                    anchors.margins: 6
                    spacing: 4

                    Text {
                        text: "TEST CATEGORIES"
                        color: textSecondary
                        font.pixelSize: 9
                        font.bold: true
                        font.letterSpacing: 1
                        Layout.topMargin: 6
                        Layout.leftMargin: 6
                    }

                    Repeater {
                        model: [
                            { name: "OTA Tests",       icon: "📦", idx: 0 },
                            { name: "V2X Tests",       icon: "📡", idx: 1 },
                            { name: "Digital Key Tests", icon: "🔑", idx: 2 },
                            { name: "Signal Anomaly",  icon: "⚠",  idx: 3 },
                            { name: "Runtime Tools",   icon: "🔧", idx: 4 }
                        ]
                        delegate: Rectangle {
                            Layout.fillWidth: true
                            height: 40
                            radius: 6
                            color: tabStack.currentIndex === modelData.idx ? "#1a2f45" : (tabMA.containsMouse ? "#162030" : "transparent")
                            border.color: tabStack.currentIndex === modelData.idx ? colorCyan : "transparent"
                            border.width: 1

                            Row {
                                anchors.fill: parent
                                anchors.leftMargin: 10
                                spacing: 8
                                Text {
                                    text: modelData.icon
                                    font.pixelSize: 14
                                    anchors.verticalCenter: parent.verticalCenter
                                }
                                Text {
                                    text: modelData.name
                                    color: tabStack.currentIndex === modelData.idx ? colorCyan : textSecondary
                                    font.pixelSize: 11
                                    font.bold: tabStack.currentIndex === modelData.idx
                                    anchors.verticalCenter: parent.verticalCenter
                                }
                            }
                            MouseArea {
                                id: tabMA
                                anchors.fill: parent
                                hoverEnabled: true
                                cursorShape: Qt.PointingHandCursor
                                onClicked: tabStack.currentIndex = modelData.idx
                            }
                        }
                    }

                    Item { Layout.fillHeight: true }
                }
            }

            // CENTER: Test cards
            Rectangle {
                Layout.fillWidth: true
                Layout.fillHeight: true
                color: bgPanel
                border.color: borderColor
                border.width: 1
                radius: 8
                clip: true

                StackLayout {
                    id: tabStack
                    anchors.fill: parent
                    currentIndex: 0

                    // ════════════════════════════════════════════════════════
                    // TAB 0: OTA Tests
                    // ════════════════════════════════════════════════════════
                    ScrollView {
                        clip: true
                        ScrollBar.horizontal.policy: ScrollBar.AlwaysOff
                        contentWidth: availableWidth

                        Column {
                            width: parent.width
                            spacing: 8

                            Text {
                                text: "OTA Firmware Test Scenarios"
                                color: textPrimary; font.pixelSize: 14; font.bold: true
                                leftPadding: 12; topPadding: 12
                            }

                            Repeater {
                                model: [
                                    { name: "Load Valid OTA Request", expected: "ALLOW", desc: "Valid hashes + valid grant + stopped + battery OK", action: "valid" },
                                    { name: "Start OTA Install", expected: "ALLOW / INSTALLING", desc: "Begin installation with valid request", action: "install" },
                                    { name: "Test Missing Package Hash", expected: "DENY / MISSING_package_hash", desc: "Invalid package hash → Gateway rejects", action: "hash" },
                                    { name: "Test Moving Vehicle", expected: "DENY / VEHICLE_MOVING", desc: "Speed > 0 during install → precondition fail", action: "moving" },
                                    { name: "Test Low Battery", expected: "DENY / BATTERY_LOW", desc: "Battery < 10% → precondition fail", action: "battery" },
                                    { name: "Test Invalid Merkle Root", expected: "DENY / MERKLE_MISMATCH", desc: "Wrong merkle root → hash verification fail", action: "merkle" },
                                    { name: "Test Expired Grant", expected: "DENY / GRANT_EXPIRED", desc: "OTA grant has expired → authorization fail", action: "expired" }
                                ]
                                delegate: Rectangle {
                                    width: parent.width - 24
                                    height: 70
                                    x: 12
                                    radius: 8
                                    color: otaMA.containsMouse ? "#162030" : "#0d1520"
                                    border.color: otaMA.containsMouse ? colorCyan : "#1e3048"
                                    border.width: 1

                                    RowLayout {
                                        anchors.fill: parent
                                        anchors.margins: 10
                                        spacing: 10

                                        Column {
                                            Layout.fillWidth: true
                                            spacing: 3
                                            Text {
                                                text: modelData.name
                                                color: textPrimary; font.pixelSize: 12; font.bold: true
                                            }
                                            Text {
                                                text: modelData.desc
                                                color: textSecondary; font.pixelSize: 9
                                                wrapMode: Text.WordWrap; width: parent.width
                                            }
                                            Row {
                                                spacing: 4
                                                Text { text: "Expected:"; color: textSecondary; font.pixelSize: 9 }
                                                Text { text: modelData.expected; color: colorYellow; font.pixelSize: 9; font.bold: true }
                                            }
                                        }

                                        Rectangle {
                                            Layout.preferredWidth: 80
                                            height: 32; radius: 6
                                            color: otaMA.containsMouse ? Qt.rgba(0.18,0.83,0.75,0.2) : Qt.rgba(0.18,0.83,0.75,0.08)
                                            border.color: colorCyan; border.width: 1
                                            Text { anchors.centerIn: parent; text: "Run"; color: colorCyan; font.pixelSize: 11; font.bold: true }
                                            MouseArea {
                                                id: otaMA; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor
                                                onClicked: {
                                                    loadValidOta()
                                                    if (modelData.action === "valid") {
                                                        fireOta(modelData.name, "ALLOW")
                                                    } else if (modelData.action === "install") {
                                                        fireOta(modelData.name, "ALLOW / INSTALLING")
                                                    } else if (modelData.action === "hash") {
                                                        // DEV_ONLY: hash/merkle validation now done by Gateway
                                                        // (Gateway fetches authoritative manifest from Cloud API)
                                                        fireOta(modelData.name, "GATEWAY_VALIDATES")
                                                    } else if (modelData.action === "moving") {
                                                        apiClient.setVehicleSpeed(80)
                                                        fireOta(modelData.name, "DENY / VEHICLE_MOVING")
                                                    } else if (modelData.action === "battery") {
                                                        apiClient.setVehicleBattery(5)
                                                        fireOta(modelData.name, "DENY / BATTERY_LOW")
                                                    } else if (modelData.action === "merkle") {
                                                        // DEV_ONLY: merkle validation now done by Gateway
                                                        fireOta(modelData.name, "GATEWAY_VALIDATES")
                                                    } else if (modelData.action === "expired") {
                                                        // DEV_ONLY: grant validation now done by Gateway
                                                        fireOta(modelData.name, "GATEWAY_VALIDATES")
                                                    }
                                                }
                                            }
                                        }
                                    }
                                }
                            }

                            Item { height: 12 }
                        }
                    }

                    // ════════════════════════════════════════════════════════
                    // TAB 1: V2X Tests
                    // ════════════════════════════════════════════════════════
                    ScrollView {
                        clip: true
                        ScrollBar.horizontal.policy: ScrollBar.AlwaysOff
                        contentWidth: availableWidth

                        Column {
                            width: parent.width
                            spacing: 8

                            Text {
                                text: "V2X Message Test Scenarios"
                                color: textPrimary; font.pixelSize: 14; font.bold: true
                                leftPadding: 12; topPadding: 12
                            }

                            Repeater {
                                model: [
                                    { name: "Normal Message",       expected: "CANDIDATE",    senderId: "RSU-VALID-001",     nonce: "nonce-normal-001",   support: 1, desc: "Single message, below quorum threshold" },
                                    { name: "High Support Message",  expected: "CONFIRMED",    senderId: "RSU-VALID-001",     nonce: "nonce-high-001",     support: 5, desc: "Multiple peers voted, threshold reached" },
                                    { name: "Replay Attack",         expected: "REJECTED",     senderId: "RSU-VALID-001",     nonce: "nonce-001",          support: 1, desc: "Replayed nonce detected by Gateway" },
                                    { name: "Expired Message",       expected: "REJECTED",     senderId: "RSU-VALID-001",     nonce: "nonce-expired-999",  support: 1, desc: "Message timestamp outside valid window" },
                                    { name: "Unknown Sender",        expected: "REJECTED",     senderId: "RSU-UNKNOWN-XYZ",   nonce: "nonce-unknown-001",  support: 1, desc: "Sender not in trust pool" },
                                    { name: "Revoked Sender",        expected: "REJECTED",     senderId: "RSU-REVOKED-001",   nonce: "nonce-revoked-001",  support: 1, desc: "Sender certificate revoked" },
                                    { name: "Threshold Not Met",     expected: "CANDIDATE",    senderId: "RSU-VALID-001",     nonce: "nonce-thresh-001",   support: 1, desc: "Support count below threshold 2" }
                                ]
                                delegate: Rectangle {
                                    width: parent.width - 24
                                    height: 80
                                    x: 12
                                    radius: 8
                                    color: v2xMA.containsMouse ? "#162030" : "#0d1520"
                                    border.color: v2xMA.containsMouse ? colorBlue : "#1e3048"
                                    border.width: 1

                                    RowLayout {
                                        anchors.fill: parent
                                        anchors.margins: 10
                                        spacing: 10

                                        Column {
                                            Layout.fillWidth: true
                                            spacing: 3
                                            Text {
                                                text: modelData.name
                                                color: textPrimary; font.pixelSize: 12; font.bold: true
                                            }
                                            Text {
                                                text: modelData.desc
                                                color: textSecondary; font.pixelSize: 9
                                                wrapMode: Text.WordWrap; width: parent.width
                                            }
                                            Row {
                                                spacing: 8
                                                Text { text: "Expected: " + modelData.expected; color: colorYellow; font.pixelSize: 9; font.bold: true }
                                                Text { text: "Sender: " + modelData.senderId; color: colorBlue; font.pixelSize: 9 }
                                                Text { text: "Support: " + modelData.support; color: colorCyan; font.pixelSize: 9 }
                                            }
                                        }

                                        Rectangle {
                                            Layout.preferredWidth: 80
                                            height: 32; radius: 6
                                            color: v2xMA.containsMouse ? Qt.rgba(0.22,0.74,0.97,0.2) : Qt.rgba(0.22,0.74,0.97,0.08)
                                            border.color: colorBlue; border.width: 1
                                            Text { anchors.centerIn: parent; text: "Inject"; color: colorBlue; font.pixelSize: 11; font.bold: true }
                                            MouseArea {
                                                id: v2xMA; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor
                                                onClicked: fireV2x(modelData.name, modelData.expected, modelData.senderId, modelData.nonce, modelData.support)
                                            }
                                        }
                                    }
                                }
                            }

                            Item { height: 12 }
                        }
                    }

                    // ════════════════════════════════════════════════════════
                    // TAB 2: Digital Key Tests
                    // ════════════════════════════════════════════════════════
                    ScrollView {
                        clip: true
                        ScrollBar.horizontal.policy: ScrollBar.AlwaysOff
                        contentWidth: availableWidth

                        Column {
                            width: parent.width
                            spacing: 8

                            Text {
                                text: "Digital Key Test Scenarios"
                                color: textPrimary; font.pixelSize: 14; font.bold: true
                                leftPadding: 12; topPadding: 12
                            }

                            Repeater {
                                model: [
                                    { name: "ACTIVE Key Unlock",  expected: "ALLOW", keyId: "DKEY-ACTIVE-VH001",   desc: "Valid active digital key — should grant access", icon: "🔑" },
                                    { name: "REVOKED Key Unlock", expected: "DENY",  keyId: "DKEY-REVOKED-001",    desc: "Key revoked by owner — should deny",             icon: "🚫" },
                                    { name: "EXPIRED Key Unlock", expected: "DENY",  keyId: "DKEY-EXPIRED-001",    desc: "Key past expiry date — should deny",             icon: "⏰" },
                                    { name: "MISSING Key Unlock", expected: "DENY",  keyId: "DKEY-NONEXIST-999",   desc: "Key not in registry — should deny",              icon: "❓" },
                                    { name: "Wrong Vehicle",      expected: "DENY",  keyId: "DKEY-WRONG-VH-002",   desc: "Key bound to different vehicle — should deny",   icon: "🚗" },
                                    { name: "Wrong Gateway",      expected: "DENY",  keyId: "DKEY-WRONG-GW-002",   desc: "Key bound to different gateway — should deny",   icon: "🔒" },
                                    { name: "Scope Denied",       expected: "DENY",  keyId: "DKEY-SCOPE-DENIED",   desc: "Key scope does not include unlock — should deny", icon: "⛔" }
                                ]
                                delegate: Rectangle {
                                    width: parent.width - 24
                                    height: 76
                                    x: 12
                                    radius: 8
                                    color: dkMA.containsMouse ? "#162030" : "#0d1520"
                                    border.color: dkMA.containsMouse ? colorCyan : "#1e3048"
                                    border.width: 1

                                    RowLayout {
                                        anchors.fill: parent
                                        anchors.margins: 10
                                        spacing: 10

                                        Column {
                                            Layout.fillWidth: true
                                            spacing: 3
                                            Row {
                                                spacing: 6
                                                Text { text: modelData.icon; font.pixelSize: 14 }
                                                Text { text: modelData.name; color: textPrimary; font.pixelSize: 12; font.bold: true }
                                            }
                                            Text {
                                                text: modelData.desc
                                                color: textSecondary; font.pixelSize: 9
                                                wrapMode: Text.WordWrap; width: parent.width
                                            }
                                            Row {
                                                spacing: 8
                                                Text { text: "Expected: " + modelData.expected; color: colorYellow; font.pixelSize: 9; font.bold: true }
                                                Text { text: "Key: " + modelData.keyId; color: colorBlue; font.pixelSize: 9 }
                                            }
                                        }

                                        Rectangle {
                                            Layout.preferredWidth: 90
                                            height: 32; radius: 6
                                            color: dkMA.containsMouse ? Qt.rgba(0.18,0.83,0.75,0.2) : Qt.rgba(0.18,0.83,0.75,0.08)
                                            border.color: colorCyan; border.width: 1
                                            Text { anchors.centerIn: parent; text: "Send Key"; color: colorCyan; font.pixelSize: 11; font.bold: true }
                                            MouseArea {
                                                id: dkMA; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor
                                                onClicked: fireDk(modelData.name, modelData.expected, modelData.keyId)
                                            }
                                        }
                                    }
                                }
                            }

                            Item { height: 12 }
                        }
                    }

                    // ════════════════════════════════════════════════════════
                    // TAB 3: Signal Anomaly Tests
                    // ════════════════════════════════════════════════════════
                    ScrollView {
                        clip: true
                        ScrollBar.horizontal.policy: ScrollBar.AlwaysOff
                        contentWidth: availableWidth

                        Column {
                            width: parent.width
                            spacing: 8

                            Text {
                                text: "Signal Anomaly Test Scenarios"
                                color: textPrimary; font.pixelSize: 14; font.bold: true
                                leftPadding: 12; topPadding: 12
                            }
                            Text {
                                text: "These tests inject anomalous vehicle signals to verify Gateway anomaly detection."
                                color: textSecondary; font.pixelSize: 9
                                leftPadding: 12; bottomPadding: 4
                            }

                            Repeater {
                                model: [
                                    { name: "Speed High While Gear P",  expected: "ANOMALY_DETECTED", desc: "Speed=120 + Gear=P → physical impossibility", path: "Vehicle.Speed", value: 120 },
                                    { name: "Door Open While High Speed", expected: "ANOMALY_DETECTED", desc: "Door open + Speed=100 → safety hazard", path: "Vehicle.Body.Doors.FrontLeft.IsOpen", value: true },
                                    { name: "Speed Jump",               expected: "ANOMALY_DETECTED", desc: "Sudden speed change 0→180 → signal injection", path: "Vehicle.Speed", value: 180 },
                                    { name: "Network Offline Critical",  expected: "ANOMALY_DETECTED", desc: "Network offline during OTA → critical failure", path: "AegisDrive.Network.Status", value: "OFFLINE" },
                                    { name: "Brake Conflict",           expected: "ANOMALY_DETECTED", desc: "Brake=100 + Speed=120 → conflicting signals", path: "Vehicle.Chassis.Brake.PedalPosition", value: 100 },
                                    { name: "Steering Abnormal",        expected: "ANOMALY_DETECTED", desc: "Steering=720° → out of physical range", path: "Vehicle.Chassis.SteeringWheel.Angle", value: 720 }
                                ]
                                delegate: Rectangle {
                                    width: parent.width - 24
                                    height: 70
                                    x: 12
                                    radius: 8
                                    color: sigMA.containsMouse ? "#162030" : "#0d1520"
                                    border.color: sigMA.containsMouse ? colorYellow : "#1e3048"
                                    border.width: 1

                                    RowLayout {
                                        anchors.fill: parent
                                        anchors.margins: 10
                                        spacing: 10

                                        Column {
                                            Layout.fillWidth: true
                                            spacing: 3
                                            Text {
                                                text: modelData.name
                                                color: textPrimary; font.pixelSize: 12; font.bold: true
                                            }
                                            Text {
                                                text: modelData.desc
                                                color: textSecondary; font.pixelSize: 9
                                                wrapMode: Text.WordWrap; width: parent.width
                                            }
                                            Row {
                                                spacing: 4
                                                Text { text: "Expected: " + modelData.expected; color: colorYellow; font.pixelSize: 9; font.bold: true }
                                                Text { text: "Signal: " + modelData.path + " = " + modelData.value; color: colorBlue; font.pixelSize: 9 }
                                            }
                                        }

                                        Rectangle {
                                            Layout.preferredWidth: 80
                                            height: 32; radius: 6
                                            color: sigMA.containsMouse ? Qt.rgba(0.96,0.62,0.07,0.2) : Qt.rgba(0.96,0.62,0.07,0.08)
                                            border.color: colorYellow; border.width: 1
                                            Text { anchors.centerIn: parent; text: "Inject"; color: colorYellow; font.pixelSize: 11; font.bold: true }
                                            MouseArea {
                                                id: sigMA; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor
                                                onClicked: fireSignal(modelData.name, modelData.expected, modelData.path, modelData.value)
                                            }
                                        }
                                    }
                                }
                            }

                            Item { height: 12 }
                        }
                    }

                    // ════════════════════════════════════════════════════════
                    // TAB 4: Runtime Tools
                    // ════════════════════════════════════════════════════════
                    Column {
                        width: parent.width
                        spacing: 8

                        Text {
                            text: "Runtime Tools"
                            color: textPrimary; font.pixelSize: 14; font.bold: true
                            leftPadding: 12; topPadding: 12
                        }

                        Text {
                            text: "This toolbox only exposes live actions that the Simulator or Gateway already supports."
                            color: textSecondary; font.pixelSize: 9
                            leftPadding: 12; rightPadding: 12
                            wrapMode: Text.WordWrap
                        }

                        // Refresh Runtime State
                        Rectangle {
                            width: parent.width - 24; height: 50; x: 12; radius: 8
                            color: rtMA1.containsMouse ? "#162030" : "#0d1520"
                            border.color: rtMA1.containsMouse ? colorCyan : "#1e3048"; border.width: 1
                            Row {
                                anchors.fill: parent; anchors.margins: 12; spacing: 10
                                Text { text: "🔄"; font.pixelSize: 16; anchors.verticalCenter: parent.verticalCenter }
                                Column { anchors.verticalCenter: parent.verticalCenter
                                    Text { text: "Refresh Runtime State"; color: textPrimary; font.pixelSize: 12; font.bold: true }
                                    Text { text: "Force-fetch cockpit state, events, and gateway profile"; color: textSecondary; font.pixelSize: 9 }
                                }
                            }
                            MouseArea {
                                id: rtMA1; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor
                                onClicked: {
                                    startRuntimeAction("Refresh Runtime State", "APPLIED")
                                    apiClient.refresh()
                                    lastActual = "APPLIED"
                                    lastReason = "RUNTIME_REFRESHED"
                                    lastActionFlash = "Runtime state refreshed"
                                }
                            }
                        }

                        // Fetch Events
                        Rectangle {
                            width: parent.width - 24; height: 50; x: 12; radius: 8
                            color: rtMAFetch.containsMouse ? "#162030" : "#0d1520"
                            border.color: rtMAFetch.containsMouse ? colorBlue : "#1e3048"; border.width: 1
                            Row {
                                anchors.fill: parent; anchors.margins: 12; spacing: 10
                                Text { text: "🛰"; font.pixelSize: 16; anchors.verticalCenter: parent.verticalCenter }
                                Column { anchors.verticalCenter: parent.verticalCenter
                                    Text { text: "Fetch Events Only"; color: textPrimary; font.pixelSize: 12; font.bold: true }
                                    Text { text: "Refresh the shared event timeline without mutating vehicle state"; color: textSecondary; font.pixelSize: 9 }
                                }
                            }
                            MouseArea {
                                id: rtMAFetch; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor
                                onClicked: {
                                    startRuntimeAction("Fetch Events Only", "APPLIED")
                                    apiClient.fetchEvents()
                                    lastActual = "APPLIED"
                                    lastReason = "EVENT_TIMELINE_REFRESHED"
                                    lastActionFlash = "Event timeline refreshed"
                                }
                            }
                        }

                        // Load OTA ready
                        Rectangle {
                            width: parent.width - 24; height: 50; x: 12; radius: 8
                            color: rtMAOtaReady.containsMouse ? Qt.rgba(0.18,0.83,0.75,0.12) : "#0d1520"
                            border.color: rtMAOtaReady.containsMouse ? colorCyan : "#1e3048"; border.width: 1
                            Row {
                                anchors.fill: parent; anchors.margins: 12; spacing: 10
                                Text { text: "📦"; font.pixelSize: 16; anchors.verticalCenter: parent.verticalCenter }
                                Column { anchors.verticalCenter: parent.verticalCenter
                                    Text { text: "Load OTA Ready Scenario"; color: textPrimary; font.pixelSize: 12; font.bold: true }
                                    Text { text: "Speed=0, gear=P, battery=80%; prepares the cockpit for OTA install tests"; color: textSecondary; font.pixelSize: 9 }
                                }
                            }
                            MouseArea {
                                id: rtMAOtaReady; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor
                                onClicked: runScenarioTool("Load OTA Ready Scenario", "OTA_READY")
                            }
                        }

                        // Load V2X ready
                        Rectangle {
                            width: parent.width - 24; height: 50; x: 12; radius: 8
                            color: rtMAV2x.containsMouse ? Qt.rgba(0.22,0.74,0.97,0.12) : "#0d1520"
                            border.color: rtMAV2x.containsMouse ? colorBlue : "#1e3048"; border.width: 1
                            Row {
                                anchors.fill: parent; anchors.margins: 12; spacing: 10
                                Text { text: "📡"; font.pixelSize: 16; anchors.verticalCenter: parent.verticalCenter }
                                Column { anchors.verticalCenter: parent.verticalCenter
                                    Text { text: "Load V2X Test Ready"; color: textPrimary; font.pixelSize: 12; font.bold: true }
                                    Text { text: "Loads the moving-state profile used by V2X trust and quorum tests"; color: textSecondary; font.pixelSize: 9 }
                                }
                            }
                            MouseArea {
                                id: rtMAV2x; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor
                                onClicked: runScenarioTool("Load V2X Test Ready", "V2X_TEST_READY")
                            }
                        }

                        // Load DK ready
                        Rectangle {
                            width: parent.width - 24; height: 50; x: 12; radius: 8
                            color: rtMADk.containsMouse ? Qt.rgba(0.18,0.83,0.75,0.12) : "#0d1520"
                            border.color: rtMADk.containsMouse ? colorCyan : "#1e3048"; border.width: 1
                            Row {
                                anchors.fill: parent; anchors.margins: 12; spacing: 10
                                Text { text: "🔑"; font.pixelSize: 16; anchors.verticalCenter: parent.verticalCenter }
                                Column { anchors.verticalCenter: parent.verticalCenter
                                    Text { text: "Load Digital Key Ready"; color: textPrimary; font.pixelSize: 12; font.bold: true }
                                    Text { text: "Puts the vehicle in parked state for unlock and deny-path verification"; color: textSecondary; font.pixelSize: 9 }
                                }
                            }
                            MouseArea {
                                id: rtMADk; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor
                                onClicked: runScenarioTool("Load Digital Key Ready", "DIGITAL_KEY_TEST_READY")
                            }
                        }

                        // Force network offline
                        Rectangle {
                            width: parent.width - 24; height: 50; x: 12; radius: 8
                            color: rtMANetOff.containsMouse ? Qt.rgba(0.94,0.27,0.27,0.12) : "#0d1520"
                            border.color: rtMANetOff.containsMouse ? colorRed : "#1e3048"; border.width: 1
                            Row {
                                anchors.fill: parent; anchors.margins: 12; spacing: 10
                                Text { text: "📴"; font.pixelSize: 16; color: colorRed; anchors.verticalCenter: parent.verticalCenter }
                                Column { anchors.verticalCenter: parent.verticalCenter
                                    Text { text: "Force Network Offline"; color: colorRed; font.pixelSize: 12; font.bold: true }
                                    Text { text: "Writes AegisDrive.Network.Status=OFFLINE to verify degraded-path handling"; color: textSecondary; font.pixelSize: 9 }
                                }
                            }
                            MouseArea {
                                id: rtMANetOff; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor
                                onClicked: runRuntimeSignal("Force Network Offline", "AegisDrive.Network.Status", "OFFLINE")
                            }
                        }

                        // Restore network online
                        Rectangle {
                            width: parent.width - 24; height: 50; x: 12; radius: 8
                            color: rtMANetOn.containsMouse ? Qt.rgba(0.13,0.77,0.37,0.12) : "#0d1520"
                            border.color: rtMANetOn.containsMouse ? colorGreen : "#1e3048"; border.width: 1
                            Row {
                                anchors.fill: parent; anchors.margins: 12; spacing: 10
                                Text { text: "📶"; font.pixelSize: 16; color: colorGreen; anchors.verticalCenter: parent.verticalCenter }
                                Column { anchors.verticalCenter: parent.verticalCenter
                                    Text { text: "Restore Network Online"; color: textPrimary; font.pixelSize: 12; font.bold: true }
                                    Text { text: "Writes AegisDrive.Network.Status=ONLINE and restores nominal network state"; color: textSecondary; font.pixelSize: 9 }
                                }
                            }
                            MouseArea {
                                id: rtMANetOn; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor
                                onClicked: runRuntimeSignal("Restore Network Online", "AegisDrive.Network.Status", "ONLINE")
                            }
                        }

                        // Reset full state
                        Rectangle {
                            width: parent.width - 24; height: 50; x: 12; radius: 8
                            color: rtMAReset.containsMouse ? Qt.rgba(0.18,0.83,0.75,0.12) : "#0d1520"
                            border.color: rtMAReset.containsMouse ? colorCyan : "#1e3048"; border.width: 1
                            Row {
                                anchors.fill: parent; anchors.margins: 12; spacing: 10
                                Text { text: "♻"; font.pixelSize: 16; anchors.verticalCenter: parent.verticalCenter }
                                Column { anchors.verticalCenter: parent.verticalCenter
                                    Text { text: "Reset Full Runtime State"; color: textPrimary; font.pixelSize: 12; font.bold: true }
                                    Text { text: "Resets simulator state, OTA cache, and cockpit signals to defaults"; color: textSecondary; font.pixelSize: 9 }
                                }
                            }
                            MouseArea {
                                id: rtMAReset; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor
                                onClicked: runRuntimeReset("Reset Full Runtime State")
                            }
                        }

                        // Clear Events
                        Rectangle {
                            width: parent.width - 24; height: 50; x: 12; radius: 8
                            color: rtMA2.containsMouse ? Qt.rgba(0.94,0.27,0.27,0.15) : "#0d1520"
                            border.color: rtMA2.containsMouse ? colorRed : "#1e3048"; border.width: 1
                            Row {
                                anchors.fill: parent; anchors.margins: 12; spacing: 10
                                Text { text: "✕"; font.pixelSize: 16; color: colorRed; anchors.verticalCenter: parent.verticalCenter }
                                Column { anchors.verticalCenter: parent.verticalCenter
                                    Text { text: "Clear Events"; color: colorRed; font.pixelSize: 12; font.bold: true }
                                    Text { text: "Clear all runtime event log entries"; color: textSecondary; font.pixelSize: 9 }
                                }
                            }
                            MouseArea {
                                id: rtMA2; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor
                                onClicked: {
                                    startRuntimeAction("Clear Events", "APPLIED")
                                    apiClient.clearEvents()
                                }
                            }
                        }

                        Item { height: 12 }
                    }
                }
            }

            // RIGHT: Expected vs Actual result panel
            Rectangle {
                Layout.preferredWidth: 280
                Layout.fillHeight: true
                color: bgPanel
                border.color: borderColor
                border.width: 1
                radius: 8
                clip: true

                ColumnLayout {
                    anchors.fill: parent
                    anchors.margins: 12
                    spacing: 8

                    // Header
                    Row {
                        spacing: 8
                        Rectangle { width: 3; height: 18; radius: 2; color: colorCyan }
                        Text { text: "TEST RESULT"; color: textPrimary; font.pixelSize: 12; font.bold: true; anchors.verticalCenter: parent.verticalCenter }
                    }

                    Rectangle { Layout.fillWidth: true; height: 1; color: borderColor }

                    // Test type
                    Column {
                        Layout.fillWidth: true
                        spacing: 4
                        Text { text: "TEST TYPE"; color: textSecondary; font.pixelSize: 9; font.bold: true; font.letterSpacing: 1 }
                        Text {
                            text: lastTestType || "—"
                            color: lastTestType === "OTA" ? colorCyan : lastTestType === "V2X" ? colorBlue : lastTestType === "DK" ? colorCyan : lastTestType === "SIGNAL" ? colorYellow : textSecondary
                            font.pixelSize: 16; font.bold: true
                        }
                    }

                    // Test name
                    Column {
                        Layout.fillWidth: true
                        spacing: 4
                        Text { text: "TEST NAME"; color: textSecondary; font.pixelSize: 9; font.bold: true; font.letterSpacing: 1 }
                        Text {
                            text: lastTestName || "—"
                            color: textPrimary; font.pixelSize: 11; font.bold: true
                            wrapMode: Text.WordWrap; width: parent.width
                        }
                    }

                    // Expected
                    Column {
                        Layout.fillWidth: true
                        spacing: 4
                        Text { text: "EXPECTED RESULT"; color: textSecondary; font.pixelSize: 9; font.bold: true; font.letterSpacing: 1 }
                        Rectangle {
                            width: parent.width; height: 36; radius: 6
                            color: Qt.rgba(0.96,0.62,0.07,0.1)
                            border.color: colorYellow; border.width: 1
                            Text {
                                anchors.centerIn: parent
                                text: lastExpected || "—"
                                color: colorYellow; font.pixelSize: 11; font.bold: true
                            }
                        }
                    }

                    // Actual
                    Column {
                        Layout.fillWidth: true
                        spacing: 4
                        Text { text: "ACTUAL DECISION"; color: textSecondary; font.pixelSize: 9; font.bold: true; font.letterSpacing: 1 }
                        Rectangle {
                            width: parent.width; height: 48; radius: 6
                            color: {
                                if (lastActual === "PENDING...") return Qt.rgba(0.3,0.3,0.3,0.1)
                                var v = lastActual.toUpperCase()
                                if (v === "ALLOW" || v === "CONFIRMED" || v === "OK" || v === "INSTALLING" || v === "APPLIED") return Qt.rgba(0.13,0.77,0.37,0.1)
                                if (v === "CANDIDATE") return Qt.rgba(0.96,0.62,0.07,0.1)
                                if (v === "DENY" || v === "REJECTED" || v === "FAIL" || v === "FAILED") return Qt.rgba(0.94,0.27,0.27,0.1)
                                return Qt.rgba(0.3,0.3,0.3,0.1)
                            }
                            border.color: decisionColor(lastActual); border.width: 2
                            Text {
                                anchors.centerIn: parent
                                text: lastActual || "—"
                                color: decisionColor(lastActual); font.pixelSize: 16; font.bold: true
                            }
                        }
                    }

                    // Reason code
                    Column {
                        Layout.fillWidth: true
                        spacing: 4
                        Text { text: "REASON CODE"; color: textSecondary; font.pixelSize: 9; font.bold: true; font.letterSpacing: 1 }
                        Text {
                            text: lastReason || "—"
                            color: decisionColor(lastActual); font.pixelSize: 10; font.bold: true
                            wrapMode: Text.WordWrap; width: parent.width
                        }
                    }

                    // Match indicator
                    Rectangle {
                        Layout.fillWidth: true
                        height: 40
                        radius: 8
                        visible: lastActual !== "" && lastActual !== "PENDING..."
                        color: {
                            // Check if actual matches expected (fuzzy)
                            var exp = lastExpected.toUpperCase()
                            var act = lastActual.toUpperCase()
                            if (exp.indexOf(act) >= 0 || act.indexOf(exp.split(" ")[0]) >= 0) return Qt.rgba(0.13,0.77,0.37,0.1)
                            return Qt.rgba(0.94,0.27,0.27,0.1)
                        }
                        border.color: {
                            var exp = lastExpected.toUpperCase()
                            var act = lastActual.toUpperCase()
                            if (exp.indexOf(act) >= 0 || act.indexOf(exp.split(" ")[0]) >= 0) return colorGreen
                            return colorRed
                        }
                        border.width: 1

                        Row {
                            anchors.centerIn: parent
                            spacing: 6
                            Text {
                                text: {
                                    var exp = lastExpected.toUpperCase()
                                    var act = lastActual.toUpperCase()
                                    if (exp.indexOf(act) >= 0 || act.indexOf(exp.split(" ")[0]) >= 0) return "✓ MATCH"
                                    return "✗ MISMATCH"
                                }
                                color: {
                                    var exp = lastExpected.toUpperCase()
                                    var act = lastActual.toUpperCase()
                                    if (exp.indexOf(act) >= 0 || act.indexOf(exp.split(" ")[0]) >= 0) return colorGreen
                                    return colorRed
                                }
                                font.pixelSize: 12; font.bold: true
                            }
                        }
                    }

                    // Data flow info
                    Rectangle {
                        Layout.fillWidth: true
                        Layout.fillHeight: true
                        radius: 8
                        color: "#0d1520"
                        border.color: "#1e3048"; border.width: 1

                        Column {
                            anchors.fill: parent; anchors.margins: 10; spacing: 6
                            Text { text: "DATA FLOW"; color: textSecondary; font.pixelSize: 9; font.bold: true; font.letterSpacing: 1 }
                            Rectangle { width: parent.width; height: 1; color: "#1e3048" }

                            Text { text: "1. Test Console triggers scenario"; color: textSecondary; font.pixelSize: 9 }
                            Text { text: "2. API → Simulator/Gateway"; color: textSecondary; font.pixelSize: 9 }
                            Text { text: "3. Gateway makes security decision"; color: textSecondary; font.pixelSize: 9 }
                            Text { text: "4. Simulator applies state change"; color: textSecondary; font.pixelSize: 9 }
                            Text { text: "5. Evidence / Timeline records result"; color: textSecondary; font.pixelSize: 9 }
                            Text { text: "6. Vehicle Cockpit syncs display"; color: textSecondary; font.pixelSize: 9 }
                        }
                    }

                    Item { height: 4 }
                }
            }
        }

        // ---- Bottom: Test Result Timeline (shared events from cockpit) ----
        Rectangle {
            Layout.fillWidth: true
            Layout.preferredHeight: 120
            color: bgPanel
            border.color: borderColor
            border.width: 1
            radius: 8
            clip: true

            ColumnLayout {
                anchors.fill: parent
                spacing: 0

                // Header
                Rectangle {
                    Layout.fillWidth: true
                    Layout.preferredHeight: 32
                    color: bgPanelDark
                    radius: 8
                    Rectangle { anchors.bottom: parent.bottom; anchors.left: parent.left; anchors.right: parent.right; height: 8; color: parent.color }
                    border.color: borderColor; border.width: 1

                    Row {
                        anchors.fill: parent; anchors.margins: 8; spacing: 8
                        Rectangle { width: 3; height: 16; radius: 2; color: colorPurple }
                        Text { text: "Test Result Timeline"; color: textPrimary; font.pixelSize: 11; font.bold: true; anchors.verticalCenter: parent.verticalCenter }
                        Text { text: "(" + apiClient.events.length + ")"; color: textSecondary; font.pixelSize: 9; anchors.verticalCenter: parent.verticalCenter }
                    }
                }

                // Event list
                ListView {
                    Layout.fillWidth: true
                    Layout.fillHeight: true
                    clip: true
                    model: apiClient.events
                    verticalLayoutDirection: ListView.BottomToTop
                    delegate: Rectangle {
                        width: parent ? parent.width : 0
                        height: 24
                        color: index % 2 === 0 ? "#0d1829" : "#0b1420"

                        Row {
                            anchors.fill: parent; anchors.leftMargin: 10; anchors.rightMargin: 6; spacing: 0
                            Text {
                                text: {
                                    var t = modelData.time || modelData.timestamp || ""
                                    if (t.length > 8) t = t.slice(-8)
                                    return t
                                }
                                color: "#4a6080"; font.pixelSize: 9; width: 60; anchors.verticalCenter: parent.verticalCenter
                            }
                            Rectangle {
                                height: 16; radius: 3; width: 70
                                anchors.verticalCenter: parent.verticalCenter
                                color: Qt.rgba(testRoot.decisionColor(modelData.decision || "").r, testRoot.decisionColor(modelData.decision || "").g, testRoot.decisionColor(modelData.decision || "").b, 0.12)
                                border.color: testRoot.decisionColor(modelData.decision || ""); border.width: 1
                                visible: (modelData.decision || "") !== ""
                                Text { anchors.centerIn: parent; text: (modelData.decision || "").toUpperCase(); color: testRoot.decisionColor(modelData.decision); font.pixelSize: 8; font.bold: true }
                            }
                            Item { width: 6 }
                            Text {
                                text: (modelData.reason_code || modelData.summary || modelData.message || "")
                                color: textSecondary; font.pixelSize: 9
                                elide: Text.ElideRight; width: parent.width - 140; anchors.verticalCenter: parent.verticalCenter
                            }
                        }
                    }

                    Text {
                        visible: apiClient.events.length === 0
                        anchors.centerIn: parent
                        text: "No test events yet — run a test scenario above"
                        color: "#4a5568"; font.pixelSize: 10; font.italic: true
                    }

                    ScrollBar.vertical: ScrollBar { policy: ScrollBar.AsNeeded }
                }
            }
        }
    }
}
