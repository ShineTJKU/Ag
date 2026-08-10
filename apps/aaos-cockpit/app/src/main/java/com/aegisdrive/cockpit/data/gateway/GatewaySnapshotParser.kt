package com.aegisdrive.cockpit.data.gateway

import com.aegisdrive.cockpit.domain.model.GatewayConnectivity
import com.aegisdrive.cockpit.domain.model.GatewaySnapshot
import com.aegisdrive.cockpit.domain.model.OperationEvent
import com.aegisdrive.cockpit.domain.model.VehicleSignals
import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject

class GatewaySnapshotParser(
    private val nowEpochSec: () -> Long = { System.currentTimeMillis() / 1000L }
) {
    fun parse(payload: String): GatewaySnapshot {
        try {
            val root = JSONObject(payload)
            val gatewayId = root.requiredString("gateway_id")
            val source = root.requiredString("source")
            if (source != "gateway-v2") throw InvalidSnapshotException("untrusted source")

            val observedAt = root.requiredLong("observed_at")
            val now = nowEpochSec()
            if (observedAt <= 0L) throw InvalidSnapshotException("observed_at must be positive")
            if (observedAt > now + GatewaySnapshot.MAX_SNAPSHOT_AGE_SEC) {
                throw InvalidSnapshotException("observed_at is in the future")
            }

            val connectivity = when (root.requiredString("connectivity").uppercase()) {
                "ONLINE" -> GatewayConnectivity.ONLINE
                "OFFLINE" -> GatewayConnectivity.OFFLINE
                "STALE" -> GatewayConnectivity.STALE
                else -> throw InvalidSnapshotException("unknown connectivity")
            }

            val signals = parseSignals(root.optJSONObject("signals"))
            val events = parseEvents(root.optJSONArray("events"))
            val claimedTerminal = root.optBoolean("terminal_verified", false)
            val terminalVerified = claimedTerminal && events.none { it.isTerminal && !it.hasReceipt }
            val interactive = root.optBoolean("interactive", false) &&
                connectivity == GatewayConnectivity.ONLINE &&
                now - observedAt in 0..GatewaySnapshot.MAX_SNAPSHOT_AGE_SEC

            return GatewaySnapshot(
                gatewayId = gatewayId,
                source = source,
                observedAtEpochSec = observedAt,
                connectivity = connectivity,
                signals = signals,
                events = events,
                interactive = interactive,
                terminalVerified = terminalVerified
            )
        } catch (error: InvalidSnapshotException) {
            throw error
        } catch (error: JSONException) {
            throw InvalidSnapshotException("malformed snapshot", error)
        } catch (error: NumberFormatException) {
            throw InvalidSnapshotException("invalid numeric field", error)
        }
    }

    private fun parseSignals(json: JSONObject?): VehicleSignals {
        if (json == null) return VehicleSignals(null, null, null)
        val speed = json.optionalFiniteDouble("speed_kph")
        val battery = json.optionalFiniteDouble("battery_pct")?.takeIf { it in 0.0..100.0 }
        val gear = json.optString("gear", "").trim().ifBlank { null }
        return VehicleSignals(speed, gear, battery)
    }

    private fun parseEvents(json: JSONArray?): List<OperationEvent> {
        if (json == null) return emptyList()
        return buildList(json.length()) {
            for (index in 0 until json.length()) {
                val event = json.optJSONObject(index)
                    ?: throw InvalidSnapshotException("event[$index] is not an object")
                val operationId = event.requiredString("operation_id")
                val domain = event.requiredString("domain")
                val state = event.requiredString("state")
                val observedAt = event.requiredLong("observed_at")
                if (observedAt <= 0L) throw InvalidSnapshotException("event[$index] time is invalid")
                add(
                    OperationEvent(
                        operationId = operationId,
                        domain = domain,
                        state = state,
                        observedAtEpochSec = observedAt,
                        receiptId = event.optString("receipt_id", "").trim().ifBlank { null }
                    )
                )
            }
        }
    }

    private fun JSONObject.requiredString(key: String): String {
        val value = optString(key, "").trim()
        if (value.isBlank()) throw InvalidSnapshotException("missing $key")
        return value
    }

    private fun JSONObject.requiredLong(key: String): Long {
        if (!has(key) || isNull(key)) throw InvalidSnapshotException("missing $key")
        return when (val value = get(key)) {
            is Number -> value.toLong()
            is String -> value.trim().toLong()
            else -> throw InvalidSnapshotException("invalid $key")
        }
    }

    private fun JSONObject.optionalFiniteDouble(key: String): Double? {
        if (!has(key) || isNull(key)) return null
        val value = when (val raw = get(key)) {
            is Number -> raw.toDouble()
            is String -> raw.trim().toDouble()
            else -> return null
        }
        return value.takeIf { it.isFinite() }
    }
}

class InvalidSnapshotException(message: String, cause: Throwable? = null) : Exception(message, cause)
