package com.aegisdrive.cockpit.data.gateway

import com.aegisdrive.cockpit.GatewayClient
import com.aegisdrive.cockpit.domain.model.GatewaySnapshot
import com.aegisdrive.cockpit.domain.model.GatewayState
import java.io.Closeable
import java.util.concurrent.ExecutorService
import java.util.concurrent.Executors

class GatewayRepository(
    private val client: GatewayClient,
    private val parser: GatewaySnapshotParser = GatewaySnapshotParser(),
    private val executor: ExecutorService = Executors.newSingleThreadExecutor()
) : Closeable {
    @Volatile private var lastSnapshot: GatewaySnapshot? = null

    fun load(callback: (GatewayState) -> Unit) {
        callback(GatewayState.Loading)
        if (!client.hasEndpoint()) {
            callback(GatewayState.NoEndpoint)
            return
        }
        executor.execute {
            val result = try {
                val snapshot = parser.parse(client.readSnapshot())
                lastSnapshot = snapshot
                if (snapshot.isFresh(System.currentTimeMillis() / 1000L)) {
                    GatewayState.Online(snapshot)
                } else {
                    GatewayState.Stale(snapshot)
                }
            } catch (error: InvalidSnapshotException) {
                GatewayState.InvalidPayload(error.message ?: "invalid snapshot")
            } catch (error: Exception) {
                GatewayState.Offline(lastSnapshot).takeIf { lastSnapshot != null }
                    ?: GatewayState.Error(error.message ?: "gateway request failed")
            }
            callback(result)
        }
    }

    override fun close() {
        executor.shutdownNow()
    }
}
