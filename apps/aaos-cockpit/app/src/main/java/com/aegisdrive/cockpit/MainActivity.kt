package com.aegisdrive.cockpit

import android.app.Activity
import android.content.Context
import android.graphics.Color
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.os.Bundle
import android.view.Gravity
import android.view.View
import android.webkit.WebSettings
import android.webkit.WebView
import android.webkit.WebResourceRequest
import android.webkit.WebResourceResponse
import android.webkit.WebViewClient
import android.widget.HorizontalScrollView
import android.widget.FrameLayout
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import com.aegisdrive.cockpit.data.gateway.GatewayRepository
import com.aegisdrive.cockpit.domain.model.GatewaySnapshot
import com.aegisdrive.cockpit.domain.model.GatewayState
import java.util.Locale

/**
 * First screen slice for the AAOS Cockpit.
 *
 * The screen is read-only. Gateway V2 is the only source for live vehicle
 * context; VHAL and CarUxRestrictions remain a later, separately authorized
 * slice.
 */
class MainActivity : Activity() {
    private val palette = Palette()
    private var density = 1f
    private val gatewayRepository by lazy { GatewayRepository(GatewayClient(resolveGatewayBaseUrl())) }

    private lateinit var liveBadge: TextView
    private lateinit var vehiclePillView: TextView
    private lateinit var vehicleContextView: TextView
    private lateinit var vehicleBatteryView: TextView
    private lateinit var gatewaySourceValue: TextView
    private lateinit var gatewayConnectionValue: TextView
    private lateinit var gatewayFreshnessValue: TextView
    private lateinit var gatewayInteractionValue: TextView
    private lateinit var recentEventValue: TextView
    private lateinit var trustAuthorityDetail: TextView
    private lateinit var trustExecutionDetail: TextView
    private lateinit var trustEvidenceDetail: TextView
    private lateinit var trustTransitionDetail: TextView

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        density = resources.displayMetrics.density
        window.statusBarColor = palette.background
        window.navigationBarColor = palette.background
        setContentView(buildCockpit(this))
        loadGateway()
    }

    override fun onResume() {
        super.onResume()
        if (::liveBadge.isInitialized) loadGateway()
    }

    override fun onDestroy() {
        gatewayRepository.close()
        super.onDestroy()
    }

    private fun resolveGatewayBaseUrl(): String {
        val resourceId = resources.getIdentifier("gateway_base_url", "string", packageName)
        return if (resourceId == 0) "" else getString(resourceId)
    }

    private fun loadGateway() {
        gatewayRepository.load { state ->
            runOnUiThread { renderGateway(state) }
        }
    }

    private fun renderGateway(state: GatewayState) {
        when (state) {
            GatewayState.Loading -> {
                setBadge("CONNECTING", palette.amber, palette.amberSurface)
                setGatewayValues("Gateway V2", "Connecting…", "Waiting for observed_at", "Read-only while loading")
                vehicleContextView.text = "-- km/h   ·   --   ·   Gateway context loading"
                vehiclePillView.text = "--"
                vehicleBatteryView.text = "--%"
                recentEventValue.text = "No operation event"
                setTrustValues("Awaiting snapshot", "Awaiting live event", "Awaiting receipt", "No verified terminal")
            }
            GatewayState.NoEndpoint -> {
                setBadge("NOT CONNECTED", palette.amber, palette.amberSurface)
                setGatewayValues("Gateway V2 only", "No endpoint configured", "Unavailable", "Blocked")
                setTrustValues("Endpoint required", "No execution context", "No evidence", "No verified terminal")
            }
            is GatewayState.Online -> renderSnapshot(state.snapshot, true)
            is GatewayState.Stale -> renderSnapshot(state.snapshot, false)
            is GatewayState.Offline -> {
                setBadge("GATEWAY OFFLINE", palette.amber, palette.amberSurface)
                setGatewayValues("Gateway V2", "Offline", "Last known snapshot", "Read-only / blocked")
                state.snapshot?.let { renderSnapshot(it, false) }
                if (state.snapshot == null) setTrustValues("No snapshot", "No execution context", "No evidence", "No verified terminal")
            }
            is GatewayState.InvalidPayload -> {
                setBadge("INVALID SNAPSHOT", palette.amber, palette.amberSurface)
                setGatewayValues("Gateway V2", state.reason, "Payload not verifiable", "Blocked")
                setTrustValues("Source not trusted", "Execution blocked", "Evidence unavailable", "No verified terminal")
            }
            is GatewayState.Error -> {
                setBadge("GATEWAY ERROR", palette.amber, palette.amberSurface)
                setGatewayValues("Gateway V2", state.reason, "Unavailable", "Blocked")
                setTrustValues("Source unavailable", "Execution blocked", "Evidence unavailable", "No verified terminal")
            }
        }
    }

    private fun renderSnapshot(snapshot: GatewaySnapshot, live: Boolean) {
        val now = System.currentTimeMillis() / 1000L
        setBadge(if (live) "GATEWAY LIVE" else "HISTORICAL SNAPSHOT", if (live) palette.green else palette.amber, if (live) palette.greenSurface else palette.amberSurface)
        val connection = "${snapshot.connectivity.name} · ${snapshot.gatewayId}"
        val freshness = "observed_at ${snapshot.observedAtEpochSec}"
        val interaction = if (live && snapshot.interactive) "Server allows · UI read-only" else "Read-only / blocked"
        setGatewayValues(snapshot.source, connection, freshness, interaction)
        val speed = snapshot.signals.speedKph?.let { String.format(Locale.US, "%.0f", it) } ?: "--"
        val gear = snapshot.signals.gear ?: "--"
        vehicleContextView.text = "$speed km/h   ·   $gear   ·   Gateway context"
        vehiclePillView.text = gear
        snapshot.signals.batteryPct?.let { vehicleBatteryView.text = String.format(Locale.US, "%.0f%%", it) } ?: run { vehicleBatteryView.text = "--%" }
        val event = snapshot.events.maxByOrNull { it.observedAtEpochSec }
        recentEventValue.text = event?.let { "${it.domain} · ${it.state} · ${it.operationId}" } ?: "No operation event"
        val receipt = event?.hasReceipt == true
        setTrustValues(
            if (snapshot.source == "gateway-v2") "Gateway source verified" else "Source not trusted",
            event?.state ?: "No live event",
            if (receipt) "Receipt present · ${event?.receiptId}" else "Awaiting receipt",
            if (snapshot.safeTerminalVerified(now)) "Terminal receipt verified" else "No verified terminal"
        )
    }

    private fun setBadge(text: String, color: Int, background: Int) {
        liveBadge.text = text
        liveBadge.setTextColor(color)
        liveBadge.background = rounded(background, 12)
        liveBadge.contentDescription = text
    }

    private fun setGatewayValues(source: String, connection: String, freshness: String, interaction: String) {
        gatewaySourceValue.text = source
        gatewayConnectionValue.text = connection
        gatewayFreshnessValue.text = freshness
        gatewayInteractionValue.text = interaction
    }

    private fun setTrustValues(authority: String, execution: String, evidence: String, transition: String) {
        trustAuthorityDetail.text = authority
        trustExecutionDetail.text = execution
        trustEvidenceDetail.text = evidence
        trustTransitionDetail.text = transition
    }

    private fun buildCockpit(context: Context): View {
        val root = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            setBackgroundColor(palette.background)
            contentDescription = "AegisDrive immersive vehicle cockpit"
        }

        root.addView(immersiveHeader(context), LinearLayout.LayoutParams(
            LinearLayout.LayoutParams.MATCH_PARENT, dp(76)
        ))

        val stage = FrameLayout(context).apply {
            setBackgroundColor(palette.background)
        }
        val vehicleView = WebView(context).apply {
            setBackgroundColor(Color.TRANSPARENT)
            setLayerType(View.LAYER_TYPE_HARDWARE, null)
            settings.javaScriptEnabled = true
            settings.domStorageEnabled = true
            settings.allowFileAccess = true
            settings.cacheMode = WebSettings.LOAD_DEFAULT
            isVerticalScrollBarEnabled = false
            isHorizontalScrollBarEnabled = false
            overScrollMode = View.OVER_SCROLL_NEVER
            webViewClient = object : WebViewClient() {
                override fun shouldInterceptRequest(view: WebView?, request: WebResourceRequest?): WebResourceResponse? {
                    val url = request?.url ?: return null
                    if (url.host != "aegisdrive.local") return super.shouldInterceptRequest(view, request)
                    val assetPath = url.path.orEmpty().removePrefix("/")
                    if (!assetPath.startsWith("vehicle/")) return null
                    return try {
                        val mime = when {
                            assetPath.endsWith(".html") -> "text/html"
                            assetPath.endsWith(".js") -> "application/javascript"
                            assetPath.endsWith(".gltf") -> "model/gltf+json"
                            assetPath.endsWith(".bin") -> "application/octet-stream"
                            assetPath.endsWith(".png") -> "image/png"
                            assetPath.endsWith(".jpeg") || assetPath.endsWith(".jpg") -> "image/jpeg"
                            else -> "application/octet-stream"
                        }
                        WebResourceResponse(mime, if (mime.startsWith("text/") || mime.endsWith("javascript")) "UTF-8" else null, assets.open(assetPath))
                    } catch (_: Exception) {
                        null
                    }
                }
            }
            loadUrl("https://aegisdrive.local/vehicle/index.html")
        }
        stage.addView(vehicleView, FrameLayout.LayoutParams(
            FrameLayout.LayoutParams.MATCH_PARENT, FrameLayout.LayoutParams.MATCH_PARENT
        ))

        val leftRail = telemetryRail(context)
        stage.addView(leftRail, FrameLayout.LayoutParams(dp(244), FrameLayout.LayoutParams.MATCH_PARENT).apply {
            gravity = Gravity.START
            setMargins(dp(24), dp(22), 0, dp(22))
        })

        val rightRail = trustRail(context)
        stage.addView(rightRail, FrameLayout.LayoutParams(dp(290), FrameLayout.LayoutParams.MATCH_PARENT).apply {
            gravity = Gravity.END
            setMargins(0, dp(22), dp(24), dp(22))
        })
        root.addView(stage, LinearLayout.LayoutParams(
            LinearLayout.LayoutParams.MATCH_PARENT, 0, 1f
        ))
        root.addView(bottomDock(context), LinearLayout.LayoutParams(
            LinearLayout.LayoutParams.MATCH_PARENT, dp(86)
        ))
        return root
    }

    private fun immersiveHeader(context: Context): View {
        val bar = LinearLayout(context).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
            setPadding(dp(28), dp(14), dp(28), dp(10))
        }
        val brand = LinearLayout(context).apply { orientation = LinearLayout.VERTICAL }
        brand.addView(label("AEGISDRIVE", 12f, palette.cyan, true))
        brand.addView(label("VEHICLE TRUST CONSOLE", 18f, palette.text, true).apply {
            setPadding(0, dp(3), 0, 0)
        })
        bar.addView(brand, LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, 1f))
        bar.addView(label("LOCAL GATEWAY  ·  READ-ONLY", 11f, palette.muted, true).apply {
            gravity = Gravity.CENTER_VERTICAL
            setPadding(0, 0, dp(18), 0)
        })
        bar.addView(pill("CONNECTING", palette.amber, palette.amberSurface).apply { liveBadge = this })
        return bar
    }

    private fun telemetryRail(context: Context): View {
        val rail = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(18), dp(18), dp(18), dp(18))
            background = rounded(palette.panel, 22)
            contentDescription = "Vehicle telemetry"
        }
        rail.addView(label("DRIVE STATUS", 11f, palette.cyan, true))
        rail.addView(label("Gateway signal surface", 12f, palette.muted, false).apply {
            setPadding(0, dp(4), 0, dp(20))
        })
        rail.addView(label("--", 48f, palette.text, true).apply {
            vehiclePillView = this
            gravity = Gravity.CENTER_HORIZONTAL
            setPadding(0, dp(2), 0, dp(4))
        })
        rail.addView(label("GEAR", 10f, palette.muted, true).apply { gravity = Gravity.CENTER_HORIZONTAL })
        rail.addView(label("-- km/h", 20f, palette.text, true).apply {
            vehicleContextView = this
            gravity = Gravity.CENTER_HORIZONTAL
            setPadding(0, dp(18), 0, dp(18))
        })
        rail.addView(metric("--%", "BATTERY", palette.cyan) { vehicleBatteryView = it })
        rail.addView(space(12))
        rail.addView(label("VEHICLE CONTEXT", 10f, palette.muted, true))
        rail.addView(label("Awaiting live signal", 12f, palette.muted, false).apply {
            setPadding(0, dp(5), 0, 0)
        })
        return rail
    }

    private fun trustRail(context: Context): View {
        val rail = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(18), dp(18), dp(18), dp(18))
            background = rounded(palette.panel, 22)
            contentDescription = "Gateway trust status"
        }
        rail.addView(label("TRUST SPINE", 11f, palette.cyan, true))
        rail.addView(label("One trace · no business actions", 12f, palette.muted, false).apply {
            setPadding(0, dp(4), 0, dp(18))
        })
        rail.addView(row("Source", "Gateway V2", palette.cyan) { gatewaySourceValue = it })
        rail.addView(row("Connection", "Connecting", palette.amber) { gatewayConnectionValue = it })
        rail.addView(row("Freshness", "Waiting", palette.muted) { gatewayFreshnessValue = it })
        rail.addView(row("Interaction", "Read-only", palette.muted) { gatewayInteractionValue = it })
        rail.addView(space(16))
        rail.addView(spineStep("01", "AUTHORITY", "Awaiting snapshot", palette.cyan, true) { trustAuthorityDetail = it })
        rail.addView(spineStep("02", "EXECUTION", "Awaiting live event", palette.amber, false) { trustExecutionDetail = it })
        rail.addView(spineStep("03", "EVIDENCE", "Awaiting receipt", palette.violet, false) { trustEvidenceDetail = it })
        rail.addView(spineStep("04", "TRANSITION", "No verified terminal", palette.muted, false) { trustTransitionDetail = it })
        rail.addView(space(10))
        rail.addView(label("RECENT EVENT", 10f, palette.muted, true))
        rail.addView(label("No operation event", 12f, palette.muted, false).apply {
            recentEventValue = this
            setPadding(0, dp(5), 0, 0)
        })
        return rail
    }

    private fun bottomDock(context: Context): View {
        val dock = LinearLayout(context).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
            setPadding(dp(24), dp(8), dp(24), dp(14))
        }
        listOf(
            Triple("01", "OTA / FIRMWARE", palette.cyan),
            Triple("02", "DIGITAL KEY", palette.violet),
            Triple("03", "V2X TRUST", palette.amber),
            Triple("04", "SAFETY LAB", palette.muted)
        ).forEachIndexed { index, item ->
            val card = LinearLayout(context).apply {
                orientation = LinearLayout.HORIZONTAL
                gravity = Gravity.CENTER_VERTICAL
                setPadding(dp(14), dp(9), dp(14), dp(9))
                background = rounded(if (index == 0) palette.panelRaised else palette.panel, 14)
                contentDescription = "${item.second} read-only module"
            }
            card.addView(label(item.first, 10f, item.third, true))
            card.addView(label(item.second, 11f, palette.text, true).apply {
                setPadding(dp(10), 0, dp(10), 0)
            })
            card.addView(label(if (index == 0) "READY" else "LOCKED", 10f, if (index == 0) palette.green else palette.muted, true))
            dock.addView(card, LinearLayout.LayoutParams(0, dp(48), 1f).apply {
                if (index > 0) leftMargin = dp(8)
            })
        }
        return dock
    }

    private fun buildLegacyCockpit(context: Context): View {
        val scroll = ScrollView(context).apply {
            setBackgroundColor(palette.background)
            isFillViewport = true
            contentDescription = "AegisTrust Cockpit"
        }

        val page = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(28), dp(24), dp(28), dp(28))
        }
        scroll.addView(page)

        val masthead = LinearLayout(context).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
        }
        val titleColumn = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
        }
        titleColumn.addView(label("AEGISTRUST / VEHICLE TRUST CONSOLE", 12f, palette.cyan, true))
        titleColumn.addView(label("AegisDrive cockpit", 28f, palette.text, true).apply {
            setPadding(0, dp(4), 0, 0)
        })
        titleColumn.addView(label("A calm surface for authority, execution and evidence.", 14f, palette.muted, false).apply {
            setPadding(0, dp(4), 0, 0)
        })
        masthead.addView(titleColumn, LinearLayout.LayoutParams(0, dp(82), 1f))
        masthead.addView(pill("CONNECTING", palette.amber, palette.amberSurface).apply { liveBadge = this })
        page.addView(masthead)

        page.addView(space(18))
        page.addView(vehicleStrip(context))
        page.addView(space(18))

        val content = LinearLayout(context).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.TOP
        }
        val left = LinearLayout(context).apply { orientation = LinearLayout.VERTICAL }
        left.addView(gatewayCard(context))
        left.addView(space(14))
        left.addView(trustSpineCard(context))
        content.addView(left, LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, 1.14f))

        val right = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(14), 0, 0, 0)
        }
        right.addView(domainCard(context, "OTA / FIRMWARE", "Gate A · Gate B · Gate C", "Ready for Gateway data", palette.cyan, "01"))
        right.addView(space(12))
        right.addView(domainCard(context, "DIGITAL KEY", "Lease · counter · receipt", "Offline state is guarded", palette.violet, "02"))
        right.addView(space(12))
        right.addView(domainCard(context, "V2X TRUST", "Pseudonym · epoch · quorum", "Observation stream pending", palette.amber, "03"))
        content.addView(right, LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, 0.86f))
        page.addView(content)

        page.addView(space(18))
        page.addView(label("The screen is intentionally read-only until the Gateway snapshot and vehicle context are connected.", 12f, palette.muted, false).apply {
            setPadding(dp(2), 0, dp(2), dp(8))
        })
        page.addView(navRail(context))
        return scroll
    }

    private fun vehicleStrip(context: Context): View {
        val strip = LinearLayout(context).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
            setPadding(dp(16), dp(12), dp(16), dp(12))
            background = rounded(palette.surface, 18)
            contentDescription = "Vehicle context preview"
        }
        strip.addView(label("--", 22f, palette.cyan, true).apply {
            vehiclePillView = this
            gravity = Gravity.CENTER
            background = rounded(palette.cyanSurface, 14)
            setPadding(dp(12), dp(3), dp(12), dp(3))
        }, LinearLayout.LayoutParams(dp(48), dp(48)))
        val vehicle = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(14), 0, 0, 0)
        }
        vehicle.addView(label("GATEWAY CONTEXT", 11f, palette.cyan, true))
        vehicle.addView(label("-- km/h   ·   --   ·   Gateway context loading", 16f, palette.text, true).apply {
            vehicleContextView = this
            setPadding(0, dp(5), 0, 0)
        })
        strip.addView(vehicle, LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, 1f))
        strip.addView(metric("--%", "battery", palette.text) { vehicleBatteryView = it })
        strip.addView(metric("--", "doors", palette.muted))
        return strip
    }

    private fun gatewayCard(context: Context): View {
        val content = LinearLayout(context).apply { orientation = LinearLayout.VERTICAL }
        content.addView(row("Source", "Gateway V2 only", palette.cyan) { gatewaySourceValue = it })
        content.addView(row("Connection", "Awaiting live snapshot", palette.amber) { gatewayConnectionValue = it })
        content.addView(row("Freshness", "Not established", palette.muted) { gatewayFreshnessValue = it })
        content.addView(row("Interaction", "Read-only", palette.muted) { gatewayInteractionValue = it })
        content.addView(row("Recent event", "No operation event", palette.muted) { recentEventValue = it })
        return sectionCard(context, "GATEWAY READINESS", "One boundary · no Cloud or Simulator calls", content)
    }

    private fun trustSpineCard(context: Context): View {
        val content = LinearLayout(context).apply { orientation = LinearLayout.VERTICAL }
        content.addView(spineStep("01", "AUTHORITY", "Awaiting snapshot", palette.cyan, true) { trustAuthorityDetail = it })
        content.addView(spineStep("02", "EXECUTION", "Awaiting live event", palette.amber, false) { trustExecutionDetail = it })
        content.addView(spineStep("03", "EVIDENCE", "Awaiting receipt", palette.violet, false) { trustEvidenceDetail = it })
        content.addView(spineStep("04", "TRANSITION", "No verified terminal", palette.muted, false) { trustTransitionDetail = it })
        return sectionCard(context, "TRUST SPINE", "The signature element: one operation, one trace", content)
    }

    private fun domainCard(context: Context, title: String, detail: String, status: String, accent: Int, index: String): View {
        val card = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(18), dp(17), dp(18), dp(17))
            background = rounded(palette.surface, 18)
            contentDescription = "$title preview card"
        }
        val header = LinearLayout(context).apply { orientation = LinearLayout.HORIZONTAL; gravity = Gravity.CENTER_VERTICAL }
        header.addView(label(index, 12f, accent, true).apply {
            gravity = Gravity.CENTER
            background = rounded(palette.surfaceRaised, 9)
            setPadding(dp(8), dp(6), dp(8), dp(6))
        }, LinearLayout.LayoutParams(dp(34), dp(30)))
        header.addView(label(title, 12f, palette.text, true).apply { setPadding(dp(10), 0, 0, 0) }, LinearLayout.LayoutParams(0, dp(30), 1f))
        card.addView(header)
        card.addView(label(detail, 14f, palette.muted, false).apply { setPadding(0, dp(18), 0, dp(14)) })
        card.addView(label(status, 13f, accent, true))
        return card
    }

    private fun navRail(context: Context): View {
        val rail = HorizontalScrollView(context).apply {
            isHorizontalScrollBarEnabled = false
            contentDescription = "Cockpit navigation"
        }
        val row = LinearLayout(context).apply {
            orientation = LinearLayout.HORIZONTAL
            background = rounded(palette.surface, 16)
            setPadding(dp(6), dp(6), dp(6), dp(6))
        }
        listOf("HOME", "TIMELINE", "OTA", "KEYS", "V2X", "LAB").forEachIndexed { index, name ->
            val item = label(name, 12f, if (index == 0) palette.background else palette.muted, true).apply {
                gravity = Gravity.CENTER
                setPadding(dp(18), dp(12), dp(18), dp(12))
                background = rounded(if (index == 0) palette.cyan else Color.TRANSPARENT, 12)
                isClickable = index == 0
                contentDescription = "$name navigation${if (index == 0) ", selected" else ""}"
            }
            row.addView(item, LinearLayout.LayoutParams(LinearLayout.LayoutParams.WRAP_CONTENT, dp(42)))
        }
        rail.addView(row)
        return rail
    }

    private fun sectionCard(context: Context, title: String, subtitle: String, content: View): View {
        val card = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(18), dp(18), dp(18), dp(18))
            background = rounded(palette.surface, 18)
        }
        card.addView(label(title, 12f, palette.text, true))
        card.addView(label(subtitle, 13f, palette.muted, false).apply { setPadding(0, dp(5), 0, dp(16)) })
        card.addView(content)
        return card
    }

    private fun spineStep(number: String, title: String, detail: String, color: Int, active: Boolean, onDetailReady: ((TextView) -> Unit)? = null): View {
        val row = LinearLayout(this).apply { orientation = LinearLayout.HORIZONTAL; gravity = Gravity.CENTER_VERTICAL }
        row.addView(label(number, 11f, color, true).apply {
            gravity = Gravity.CENTER
            background = rounded(if (active) palette.cyanSurface else palette.surfaceRaised, 8)
            setPadding(dp(8), dp(5), dp(8), dp(5))
        }, LinearLayout.LayoutParams(dp(34), dp(30)))
        val copy = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(12), 0, 0, 0)
        }
        copy.addView(label(title, 12f, color, true))
        copy.addView(label(detail, 13f, palette.muted, false).apply { setPadding(0, dp(3), 0, 0); onDetailReady?.invoke(this) })
        row.addView(copy, LinearLayout.LayoutParams(0, dp(48), 1f))
        return row
    }

    private fun row(key: String, value: String, color: Int, onValueReady: ((TextView) -> Unit)? = null): View {
        val row = LinearLayout(this).apply { orientation = LinearLayout.HORIZONTAL; gravity = Gravity.CENTER_VERTICAL; setPadding(0, dp(7), 0, dp(7)) }
        row.addView(label(key, 13f, palette.muted, false), LinearLayout.LayoutParams(0, dp(28), 1f))
        row.addView(label(value, 13f, color, true).apply { gravity = Gravity.END; onValueReady?.invoke(this) }, LinearLayout.LayoutParams(0, dp(28), 1.35f))
        return row
    }

    private fun metric(value: String, caption: String, color: Int, onValueReady: ((TextView) -> Unit)? = null): View {
        val metric = LinearLayout(this).apply { orientation = LinearLayout.VERTICAL; gravity = Gravity.END; setPadding(dp(16), 0, 0, 0) }
        metric.addView(label(value, 17f, color, true).apply { gravity = Gravity.END; onValueReady?.invoke(this) })
        metric.addView(label(caption, 11f, palette.muted, false).apply { gravity = Gravity.END; setPadding(0, dp(3), 0, 0) })
        return metric
    }

    private fun pill(text: String, color: Int, backgroundColor: Int): TextView = label(text, 11f, color, true).apply {
        gravity = Gravity.CENTER
        setPadding(dp(12), dp(9), dp(12), dp(9))
        background = rounded(backgroundColor, 12)
        contentDescription = text
    }

    private fun label(text: String, size: Float, color: Int, bold: Boolean): TextView = TextView(this).apply {
        this.text = text
        textSize = size
        setTextColor(color)
        typeface = Typeface.create("sans", if (bold) Typeface.BOLD else Typeface.NORMAL)
        letterSpacing = if (size <= 12f) 0.08f else 0f
        setLineSpacing(0f, 1.05f)
    }

    private fun rounded(color: Int, radius: Int): GradientDrawable = GradientDrawable().apply {
        setColor(color)
        cornerRadius = dp(radius).toFloat()
    }

    private fun space(height: Int): View = View(this).apply { layoutParams = LinearLayout.LayoutParams(1, height) }

    private fun dp(value: Int): Int = (value * density).toInt()

    private data class Palette(
        val background: Int = Color.rgb(10, 16, 24),
        val surface: Int = Color.rgb(18, 27, 38),
        val surfaceRaised: Int = Color.rgb(28, 40, 53),
        val panel: Int = Color.rgb(14, 23, 33),
        val panelRaised: Int = Color.rgb(22, 35, 47),
        val text: Int = Color.rgb(236, 243, 248),
        val muted: Int = Color.rgb(145, 163, 179),
        val cyan: Int = Color.rgb(101, 215, 232),
        val cyanSurface: Int = Color.rgb(24, 67, 78),
        val amber: Int = Color.rgb(245, 180, 74),
        val amberSurface: Int = Color.rgb(77, 58, 28),
        val violet: Int = Color.rgb(180, 157, 255),
        val green: Int = Color.rgb(111, 224, 154),
        val greenSurface: Int = Color.rgb(25, 74, 51)
    )
}
