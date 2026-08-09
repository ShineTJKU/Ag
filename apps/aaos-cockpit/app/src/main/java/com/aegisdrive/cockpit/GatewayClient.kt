package com.aegisdrive.cockpit

import java.net.HttpURLConnection
import java.net.URL

/** The cockpit has exactly one read boundary: Gateway V2 presentation. */
class GatewayClient(private val gatewayBaseUrl: String) {
    fun snapshotUrl(): URL = URL(gatewayBaseUrl.trimEnd('/') + "/api/v2/gateway/presentation/snapshot")

    fun readSnapshot(): String {
        val connection = snapshotUrl().openConnection() as HttpURLConnection
        connection.requestMethod = "GET"
        connection.connectTimeout = 1500
        connection.readTimeout = 1500
        return connection.inputStream.bufferedReader().use { it.readText() }
    }
}
