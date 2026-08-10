package com.aegisdrive.cockpit.domain.model

enum class GatewayConnectivity {
    ONLINE,
    OFFLINE,
    STALE
}

data class VehicleSignals(
    val speedKph: Double?,
    val gear: String?,
    val batteryPct: Double?
)

data class OperationEvent(
    val operationId: String,
    val domain: String,
    val state: String,
    val observedAtEpochSec: Long,
    val receiptId: String?
) {
    val hasReceipt: Boolean
        get() = !receiptId.isNullOrBlank()

    val isTerminal: Boolean
        get() = state == "ANCHORED" || state == "SETTLED" || state == "TRANSITIONED"
}

data class GatewaySnapshot(
    val gatewayId: String,
    val source: String,
    val observedAtEpochSec: Long,
    val connectivity: GatewayConnectivity,
    val signals: VehicleSignals,
    val events: List<OperationEvent>,
    val interactive: Boolean,
    val terminalVerified: Boolean
) {
    fun isFresh(nowEpochSec: Long): Boolean {
        val age = nowEpochSec - observedAtEpochSec
        return connectivity == GatewayConnectivity.ONLINE && age in 0..MAX_SNAPSHOT_AGE_SEC
    }

    fun safeTerminalVerified(nowEpochSec: Long): Boolean {
        if (!isFresh(nowEpochSec) || !terminalVerified) return false
        return events.none { it.isTerminal && !it.hasReceipt }
    }

    companion object {
        const val MAX_SNAPSHOT_AGE_SEC = 30L
    }
}

sealed interface GatewayState {
    data object Loading : GatewayState
    data object NoEndpoint : GatewayState
    data class Online(val snapshot: GatewaySnapshot) : GatewayState
    data class Stale(val snapshot: GatewaySnapshot) : GatewayState
    data class Offline(val snapshot: GatewaySnapshot?) : GatewayState
    data class InvalidPayload(val reason: String) : GatewayState
    data class Error(val reason: String) : GatewayState
}
