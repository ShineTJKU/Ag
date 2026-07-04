import QtQuick 2.15
import QtQuick.Controls 2.15
import QtQuick.Layouts 1.15

// =============================================================================
// OtaProcessPanel — OTA firmware runtime display + real Gateway triggers
// Triggers: Fetch Releases → Select Release → Install → Poll Progress
// Display is driven ENTIRELY by what the Gateway reports (ota_progress.json).
// NO hardcoded INSTALL_SUCCESS or fake animation — Qt only triggers & displays.
// =============================================================================
Rectangle {
    id: root
    radius: 8
    color: "#101c2a"
    border.color: "#284056"
    border.width: 1
    clip: true

    property var cockpitState: ({})
    readonly property var ota: cockpitState.ota || ({})

    // Gateway-reported live progress + status (authoritative)
    property var otaProgress: apiClient ? apiClient.otaProgress : ({})
    property var otaStatus:   apiClient ? apiClient.otaStatus   : ({})
    property var availableReleases: apiClient ? apiClient.availableReleases : ([])

    property string selectedReleaseId: ""
    property string selectedTargetVersion: ""

    // Phase ordering for step-state derivation
    readonly property var phaseOrder: ({
        "IDLE": 0, "MANIFEST_FETCH": 1, "CHUNK_DOWNLOAD": 2, "CHUNK_VERIFY": 3,
        "PACKAGE_REASSEMBLY": 4, "KEY_GRANT": 5, "DECRYPT": 6, "PACKAGE_VERIFY": 7,
        "INSTALL": 8, "EVIDENCE": 9, "DONE": 10, "FAILED": -1
    })

    readonly property string currentPhase: (otaProgress.phase || "IDLE").toUpperCase()
    readonly property int phaseIndex: phaseOrder[currentPhase] !== undefined ? phaseOrder[currentPhase] : 0
    readonly property bool installActive: currentPhase !== "IDLE" && currentPhase !== "DONE" && currentPhase !== "FAILED"
    readonly property bool installFailed: currentPhase === "FAILED"
    readonly property bool installDone: currentPhase === "DONE"

    // Chunk progress numbers
    readonly property int chunkTotal:      otaProgress.chunk_total || 0
    readonly property int chunkDownloaded: otaProgress.chunk_downloaded || 0
    readonly property int chunkVerified:   otaProgress.chunk_verified || 0
    readonly property int progressPercent: otaProgress.progress_percent || 0

    function phaseColor(phase) {
        var p = (phase || "").toUpperCase()
        if (p === "DONE")                 return "#22c55e"
        if (p === "FAILED")               return "#ef4444"
        if (p === "IDLE")                 return "#4a5568"
        return "#2dd4bf"  // active phase
    }

    function stepState(stepIdx) {
        // Map the 6 display steps onto the real phase index.
        // step thresholds (in phase-order terms): 1=triggered, 5=key grant,
        // 7=hash verify, 8=install, 9=evidence, 10=done
        if (installFailed) {
            if (stepIdx <= phaseIndex) return "PASS"
            return "PENDING"
        }
        if (currentPhase === "IDLE") return "PENDING"
        var thresholds = [1, 5, 7, 8, 10, 10]
        if (phaseIndex >= thresholds[stepIdx]) return "PASS"
        if (phaseIndex === thresholds[stepIdx] - 1) return "ACTIVE"
        // step 5 (Installed) and 6 (Evidence) share threshold 10; mark step 5 active during EVIDENCE
        if (stepIdx === 4 && phaseIndex >= 8) return "ACTIVE"
        if (stepIdx === 5 && phaseIndex >= 9) return "ACTIVE"
        return "PENDING"
    }

    function stepColor(state) {
        if (state === "PASS")    return "#22c55e"
        if (state === "FAIL")    return "#ef4444"
        if (state === "ACTIVE")  return "#2dd4bf"
        if (state === "SKIPPED") return "#f59e0b"
        return "#4a5568"
    }

    function shortValue(v) {
        var text = (v === undefined || v === null || v === "") ? "—" : String(v)
        if (text.length <= 30) return text
        return text.slice(0, 14) + "…" + text.slice(text.length - 10)
    }

    function releaseLabel(release) {
        if (!release) return "—"
        var rid = release.release_id || release.id || ""
        var ver = release.version || release.target_version || ""
        return rid + (ver ? "  v" + ver : "")
    }

    // ---- Progress polling timer (2s while install is active) ----
    Timer {
        interval: 2000
        repeat: true
        running: installActive
        onTriggered: apiClient.getOtaProgress()
    }

    ColumnLayout {
        anchors.fill: parent
        anchors.margins: 12
        spacing: 10

        // ── Action Bar: Fetch / Select / Install ────────────────────────
        Rectangle {
            Layout.fillWidth: true
            Layout.preferredHeight: 44
            radius: 8
            color: "#0d1520"
            border.color: "#1e3048"; border.width: 1

            RowLayout {
                anchors.fill: parent
                anchors.margins: 8
                spacing: 8

                Button {
                    text: "Fetch Releases"
                    enabled: !installActive
                    Layout.preferredHeight: 28
                    background: Rectangle {
                        color: parent.enabled ? "#1e3a5f" : "#1a2433"
                        radius: 4
                        border.color: parent.enabled ? "#2dd4bf" : "#284056"
                        border.width: 1
                    }
                    contentItem: Text {
                        text: parent.text
                        color: parent.enabled ? "#2dd4bf" : "#4a5568"
                        font.pixelSize: 10
                        font.bold: true
                        horizontalAlignment: Text.AlignHCenter
                        verticalAlignment: Text.AlignVCenter
                    }
                    onClicked: apiClient.fetchOtaReleases()
                }

                ComboBox {
                    id: releaseCombo
                    Layout.fillWidth: true
                    Layout.preferredHeight: 28
                    model: availableReleases
                    textRole: "release_id"
                    enabled: !installActive && availableReleases.length > 0
                    displayText: selectedReleaseId ? releaseLabel(currentRelease()) : (availableReleases.length > 0 ? "Select release…" : "No releases")
                    function currentRelease() {
                        var idx = currentIndex
                        if (idx < 0 || idx >= availableReleases.length) return null
                        return availableReleases[idx]
                    }
                    onActivated: {
                        var r = currentRelease()
                        if (r) {
                            selectedReleaseId = r.release_id || r.id || ""
                            selectedTargetVersion = r.version || r.target_version || ""
                        }
                    }
                    background: Rectangle {
                        color: "#0d1520"
                        radius: 4
                        border.color: releaseCombo.enabled ? "#284056" : "#1a2433"
                        border.width: 1
                    }
                    contentItem: Text {
                        text: releaseCombo.displayText
                        color: releaseCombo.enabled ? "#f8fafc" : "#4a5568"
                        font.pixelSize: 10
                        verticalAlignment: Text.AlignVCenter
                        leftPadding: 6
                    }
                }

                Button {
                    text: "Install"
                    enabled: !installActive && selectedReleaseId !== ""
                    Layout.preferredHeight: 28
                    Layout.preferredWidth: 70
                    background: Rectangle {
                        color: parent.enabled ? "#16a34a" : "#1a2433"
                        radius: 4
                        border.color: parent.enabled ? "#22c55e" : "#284056"
                        border.width: 1
                    }
                    contentItem: Text {
                        text: parent.text
                        color: parent.enabled ? "#ffffff" : "#4a5568"
                        font.pixelSize: 10
                        font.bold: true
                        horizontalAlignment: Text.AlignHCenter
                        verticalAlignment: Text.AlignVCenter
                    }
                    onClicked: {
                        apiClient.installOta(selectedReleaseId, "", selectedTargetVersion)
                        pollKick.start()
                    }
                }
            }
        }

        // ── OTA Status Card ───────────────────────────────────────────
        Rectangle {
            Layout.fillWidth: true
            Layout.preferredHeight: 78
            radius: 10
            color: "#0d1520"
            border.color: {
                if (installFailed) return "#ef4444"
                if (installDone) return "#22c55e"
                if (installActive) return "#2dd4bf"
                return "#284056"
            }
            border.width: 2

            Rectangle {
                anchors.fill: parent
                radius: parent.radius
                color: {
                    if (installFailed) return Qt.rgba(0.94, 0.27, 0.27, 0.07)
                    if (installDone)   return Qt.rgba(0.13, 0.77, 0.37, 0.07)
                    if (installActive) return Qt.rgba(0.18, 0.83, 0.75, 0.07)
                    return "transparent"
                }
            }

            RowLayout {
                anchors.fill: parent
                anchors.margins: 12
                spacing: 12

                // Phase big text
                Column {
                    Layout.preferredWidth: 130
                    spacing: 4
                    Text {
                        text: "PHASE"
                        color: "#9fb3c8"; font.pixelSize: 9; font.bold: true; font.letterSpacing: 1
                    }
                    Text {
                        text: currentPhase
                        color: root.phaseColor(currentPhase)
                        font.pixelSize: 18; font.bold: true
                    }
                }

                Rectangle { width: 1; height: 54; color: "#284056" }

                GridLayout {
                    Layout.fillWidth: true
                    columns: 2
                    rowSpacing: 4
                    columnSpacing: 10

                    Text { text: "Release"; color: "#9fb3c8"; font.pixelSize: 10 }
                    Text {
                        text: otaProgress.release_id || "—"
                        color: "#f8fafc"; font.pixelSize: 11; font.bold: true
                        elide: Text.ElideRight
                        Layout.fillWidth: true
                    }
                    Text { text: "Target Ver"; color: "#9fb3c8"; font.pixelSize: 10 }
                    Text {
                        text: otaProgress.target_version || (otaStatus.installed_version || "—")
                        color: "#f8fafc"; font.pixelSize: 11; font.bold: true
                    }
                    Text { text: "Installed"; color: "#9fb3c8"; font.pixelSize: 10 }
                    Text {
                        text: otaStatus.installed_version || "—"
                        color: "#2dd4bf"; font.pixelSize: 11; font.bold: true
                    }
                    Text { text: "Error"; color: "#9fb3c8"; font.pixelSize: 10 }
                    Text {
                        text: otaProgress.error || "—"
                        color: otaProgress.error ? "#ef4444" : "#9fb3c8"
                        font.pixelSize: 9
                        elide: Text.ElideRight
                        Layout.fillWidth: true
                    }
                }
            }
        }

        // ── Progress Bar + Chunk Stats ────────────────────────────────
        Rectangle {
            Layout.fillWidth: true
            Layout.preferredHeight: 72
            radius: 8
            color: "#0d1520"
            border.color: "#1e3048"
            border.width: 1

            Column {
                anchors.fill: parent
                anchors.margins: 10
                spacing: 6

                Text { text: "PROGRESS"; color: "#9fb3c8"; font.pixelSize: 9; font.bold: true; font.letterSpacing: 1 }

                // Overall percent bar
                Row {
                    width: parent.width
                    spacing: 8
                    Text { text: "Overall"; color: "#9fb3c8"; font.pixelSize: 9; width: 60 }
                    Rectangle {
                        id: overallBar
                        height: 10; width: parent.width - 60 - 40
                        color: "#1a2433"; radius: 5
                        Rectangle {
                            width: parent.width * (progressPercent / 100.0)
                            height: parent.height
                            color: installFailed ? "#ef4444" : (installDone ? "#22c55e" : "#2dd4bf")
                            radius: 5
                        }
                    }
                    Text { text: progressPercent + "%"; color: "#f8fafc"; font.pixelSize: 9; font.bold: true; width: 36 }
                }

                // Chunk download bar
                Row {
                    width: parent.width
                    spacing: 8
                    Text { text: "Download"; color: "#9fb3c8"; font.pixelSize: 9; width: 60 }
                    Rectangle {
                        height: 6; width: parent.width - 60 - 40
                        color: "#1a2433"; radius: 3
                        Rectangle {
                            width: parent.width * (chunkTotal > 0 ? chunkDownloaded / chunkTotal : 0)
                            height: parent.height
                            color: "#38bdf8"; radius: 3
                        }
                    }
                    Text { text: chunkDownloaded + "/" + chunkTotal; color: "#f8fafc"; font.pixelSize: 9; width: 36 }
                }

                // Chunk verify bar
                Row {
                    width: parent.width
                    spacing: 8
                    Text { text: "Verify"; color: "#9fb3c8"; font.pixelSize: 9; width: 60 }
                    Rectangle {
                        height: 6; width: parent.width - 60 - 40
                        color: "#1a2433"; radius: 3
                        Rectangle {
                            width: parent.width * (chunkTotal > 0 ? chunkVerified / chunkTotal : 0)
                            height: parent.height
                            color: "#a78bfa"; radius: 3
                        }
                    }
                    Text { text: chunkVerified + "/" + chunkTotal; color: "#f8fafc"; font.pixelSize: 9; width: 36 }
                }
            }
        }

        // ── OTA Process Steps ─────────────────────────────────────────
        Rectangle {
            Layout.fillWidth: true
            Layout.preferredHeight: 92
            radius: 8
            color: "#0d1520"
            border.color: "#1e3048"
            border.width: 1

            Column {
                anchors.top: parent.top
                anchors.left: parent.left
                anchors.right: parent.right
                anchors.margins: 10
                spacing: 4

                Text { text: "OTA PROCESS FLOW"; color: "#9fb3c8"; font.pixelSize: 9; font.bold: true; font.letterSpacing: 1 }

                Row {
                    id: stepsRow
                    width: parent.width
                    spacing: 0

                    property var steps: [
                        { label: "Request\nLoaded",    icon: "①" },
                        { label: "Grant\nChecked",     icon: "②" },
                        { label: "Hash\nVerified",     icon: "③" },
                        { label: "Precond\nPassed",    icon: "④" },
                        { label: "Installed",          icon: "⑤" },
                        { label: "Evidence\nRecorded", icon: "⑥" }
                    ]

                    Repeater {
                        model: stepsRow.steps

                        Item {
                            width: stepsRow.width / stepsRow.steps.length
                            height: 64

                            property string sState: root.stepState(index)
                            property color  sColor: root.stepColor(sState)

                            Rectangle {
                                visible: index < stepsRow.steps.length - 1
                                anchors.left: parent.horizontalCenter
                                anchors.right: parent.right
                                y: 13
                                height: 2
                                color: sState === "PASS" ? parent.sColor : "#1e3048"
                            }

                            Column {
                                anchors.horizontalCenter: parent.horizontalCenter
                                spacing: 4

                                Rectangle {
                                    width: 28; height: 28; radius: 14
                                    anchors.horizontalCenter: parent.horizontalCenter
                                    color: {
                                        if (sState === "PASS")   return Qt.rgba(0.13,0.77,0.37,0.15)
                                        if (sState === "FAIL")   return Qt.rgba(0.94,0.27,0.27,0.15)
                                        if (sState === "ACTIVE") return Qt.rgba(0.18,0.83,0.75,0.15)
                                        return "#0d1520"
                                    }
                                    border.color: sColor
                                    border.width: sState === "ACTIVE" ? 2 : 1

                                    SequentialAnimation on opacity {
                                        running: sState === "ACTIVE"
                                        loops: Animation.Infinite
                                        NumberAnimation { to: 0.5; duration: 700 }
                                        NumberAnimation { to: 1.0; duration: 700 }
                                    }

                                    Text {
                                        anchors.centerIn: parent
                                        text: sState === "PASS" ? "✓" : sState === "FAIL" ? "✗" : modelData.icon
                                        color: sColor
                                        font.pixelSize: 12
                                        font.bold: true
                                    }
                                }

                                Text {
                                    anchors.horizontalCenter: parent.horizontalCenter
                                    text: modelData.label
                                    color: sState === "PENDING" ? "#4a5568" : sColor
                                    font.pixelSize: 9
                                    horizontalAlignment: Text.AlignHCenter
                                }
                            }
                        }
                    }
                }
            }
        }

        // ── Runtime Details (from Gateway progress + status) ──────────
        Rectangle {
            Layout.fillWidth: true
            height: advGrid.implicitHeight + 20
            radius: 8
            color: "#0d1520"
            border.color: "#1e3048"; border.width: 1
            clip: true

            GridLayout {
                id: advGrid
                anchors.left: parent.left; anchors.right: parent.right
                anchors.top: parent.top; anchors.margins: 10
                columns: 2
                rowSpacing: 6; columnSpacing: 8

                Repeater {
                    model: [
                        { k: "Campaign",        v: otaProgress.campaign_id || "—" },
                        { k: "Release ID",      v: otaProgress.release_id || "—" },
                        { k: "Current Version", v: otaProgress.current_version || otaStatus.installed_version || "—" },
                        { k: "Target Version",  v: otaProgress.target_version || "—" },
                        { k: "Phase",           v: currentPhase },
                        { k: "Progress",        v: progressPercent + "%" },
                        { k: "Chunks Download", v: chunkDownloaded + " / " + chunkTotal },
                        { k: "Chunks Verified", v: chunkVerified + " / " + chunkTotal },
                        { k: "Active Partition",v: otaStatus.active_partition || "A" },
                        { k: "Rollback Avail.", v: otaStatus.rollback_available ? "YES" : "NO" },
                        { k: "Last Install",    v: otaStatus.last_install_release_id || "—" },
                        { k: "Install Time",    v: shortValue(otaStatus.last_install_time) },
                        { k: "Started At",      v: shortValue(otaProgress.started_at) },
                        { k: "Completed At",    v: shortValue(otaProgress.completed_at) },
                        { k: "Error",           v: otaProgress.error || "—" }
                    ]
                    Text {
                        text: modelData.k + ":"
                        color: "#9fb3c8"
                        font.pixelSize: 10
                        Layout.fillWidth: true
                    }
                    Text {
                        text: modelData.v
                        color: modelData.k === "Error" && otaProgress.error ? "#ef4444" : "#f8fafc"
                        font.pixelSize: 10
                        font.bold: true
                        elide: Text.ElideRight
                        Layout.fillWidth: true
                    }
                }
            }
        }

        Item { Layout.fillHeight: true }
    }

    // One-shot timer to start polling immediately after Install is clicked,
    // then the recurring Timer takes over while installActive is true.
    Timer {
        id: pollKick
        interval: 200
        repeat: false
        onTriggered: apiClient.getOtaProgress()
    }

    // Fetch progress once on load so the panel shows the last known state.
    Component.onCompleted: {
        apiClient.getOtaProgress()
        apiClient.getOtaStatus()
    }
}
