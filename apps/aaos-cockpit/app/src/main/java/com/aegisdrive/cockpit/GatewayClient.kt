package com.aegisdrive.cockpit

import java.net.HttpURLConnection
import java.net.URL

/** The cockpit has exactly one read boundary: Gateway V2 presentation. */
class GatewayClient(private val gatewayBaseUrl: String) {
    fun hasEndpoint(): Boolean = gatewayBaseUrl.isNotBlank()

    fun snapshotUrl(): URL {
        if (!hasEndpoint()) throw IllegalStateException("gateway endpoint is not configured")
        return URL(gatewayBaseUrl.trimEnd('/') + "/api/v2/gateway/presentation/snapshot")
    }

    fun readSnapshot(): String {
        val connection = snapshotUrl().openConnection() as HttpURLConnection
        return try {
            connection.requestMethod = "GET"
            connection.connectTimeout = 1500
            connection.readTimeout = 1500
            connection.instanceFollowRedirects = false
            val status = connection.responseCode
            if (status !in 200..299) throw IllegalStateException("gateway HTTP $status")
            connection.inputStream.bufferedReader().use { it.readText() }
        } finally {
            connection.disconnect()
        }
    }
}
