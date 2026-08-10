package com.aegisdrive.cockpit

import android.app.Activity
import android.animation.ValueAnimator
import android.content.Context
import android.graphics.Color
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.os.Build
import android.os.Bundle
import android.view.Gravity
import android.view.View
import android.view.WindowInsets
import android.view.WindowInsetsController
import android.view.animation.DecelerateInterpolator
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
import java.text.SimpleDateFormat
import java.util.Date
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
    private lateinit var statePulseView: View
    private lateinit var eventCardView: View
    private lateinit var eventKickerValue: TextView
    private lateinit var eventTitleValue: TextView
    private lateinit var eventBodyValue: TextView
    private lateinit var eventProgressTrack: View
    private lateinit var eventProgressFill: View
    private lateinit var vehicleSheetView: View
    private lateinit var lockGlyphValue: TextView
    private lateinit var lockStateValue: TextView
    private var previewUnlocked = false
    private var eventToken = 0
    private var otaAnimator: ValueAnimator? = null
    private var currentSnapshot: GatewaySnapshot? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        density = resources.displayMetrics.density
        window.statusBarColor = palette.background
        window.navigationBarColor = palette.background
        setContentView(buildCockpit(this))
        enableImmersiveSurface()
        loadGateway()
    }

    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        if (hasFocus) enableImmersiveSurface()
    }

    override fun onResume() {
        super.onResume()
        if (::liveBadge.isInitialized) loadGateway()
    }

    override fun onDestroy() {
        otaAnimator?.cancel()
        gatewayRepository.close()
        super.onDestroy()
    }

    private fun resolveGatewayBaseUrl(): String {
        val resourceId = resources.getIdentifier("gateway_base_url", "string", packageName)
        return if (resourceId == 0) "" else getString(resourceId)
    }

    private fun enableImmersiveSurface() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            window.setDecorFitsSystemWindows(false)
            window.insetsController?.apply {
                hide(WindowInsets.Type.systemBars())
                systemBarsBehavior = WindowInsetsController.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
            }
        } else {
            @Suppress("DEPRECATION")
            window.decorView.systemUiVisibility = (
                View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY or
                    View.SYSTEM_UI_FLAG_FULLSCREEN or
                    View.SYSTEM_UI_FLAG_HIDE_NAVIGATION or
                    View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN or
                    View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION or
                    View.SYSTEM_UI_FLAG_LAYOUT_STABLE
                )
        }
    }

    private fun loadGateway() {
        gatewayRepository.load { state ->
            runOnUiThread { renderGateway(state) }
        }
    }

    private fun renderGateway(state: GatewayState) {
        when (state) {
            GatewayState.Loading -> {
                currentSnapshot = null
                setBadge("正在连接", palette.amber, palette.amberSurface)
                setGatewayValues("Gateway V2", "Connecting…", "Waiting for observed_at", "Read-only while loading")
                vehicleContextView.text = "-- km/h"
                vehiclePillView.text = "--"
                vehicleBatteryView.text = "--%"
                recentEventValue.text = "No operation event"
                setTrustValues("Awaiting snapshot", "Awaiting live event", "Awaiting receipt", "No verified terminal")
            }
            GatewayState.NoEndpoint -> {
                currentSnapshot = null
                setBadge("待配置", palette.amber, palette.amberSurface)
                setGatewayValues("Gateway V2 only", "No endpoint configured", "Unavailable", "Blocked")
                setTrustValues("Endpoint required", "No execution context", "No evidence", "No verified terminal")
            }
            is GatewayState.Online -> renderSnapshot(state.snapshot, true)
            is GatewayState.Stale -> renderSnapshot(state.snapshot, false)
            is GatewayState.Offline -> {
                setBadge("服务离线", palette.amber, palette.amberSurface)
                setGatewayValues("Gateway V2", "Offline", "Last known snapshot", "Read-only / blocked")
                state.snapshot?.let { renderSnapshot(it, false) }
                if (state.snapshot == null) setTrustValues("No snapshot", "No execution context", "No evidence", "No verified terminal")
                if (state.snapshot == null) {
                    currentSnapshot = null
                }
            }
            is GatewayState.InvalidPayload -> {
                currentSnapshot = null
                setBadge("服务异常", palette.amber, palette.amberSurface)
                setGatewayValues("Gateway V2", state.reason, "Payload not verifiable", "Blocked")
                setTrustValues("Source not trusted", "Execution blocked", "Evidence unavailable", "No verified terminal")
            }
            is GatewayState.Error -> {
                currentSnapshot = null
                setBadge("服务离线", palette.amber, palette.amberSurface)
                setGatewayValues("Gateway V2", state.reason, "Unavailable", "Blocked")
                setTrustValues("Source unavailable", "Execution blocked", "Evidence unavailable", "No verified terminal")
            }
        }
    }

    private fun renderSnapshot(snapshot: GatewaySnapshot, live: Boolean) {
        currentSnapshot = snapshot
        val now = System.currentTimeMillis() / 1000L
        setBadge(if (live) "网关在线" else "历史快照", if (live) palette.green else palette.amber, if (live) palette.greenSurface else palette.amberSurface)
        val connection = "${snapshot.connectivity.name} · ${snapshot.gatewayId}"
        val freshness = "observed_at ${snapshot.observedAtEpochSec}"
        val interaction = if (live && snapshot.interactive) "Server allows · UI read-only" else "Read-only / blocked"
        setGatewayValues(snapshot.source, connection, freshness, interaction)
        val speed = snapshot.signals.speedKph?.let { String.format(Locale.US, "%.0f", it) } ?: "--"
        val gear = snapshot.signals.gear ?: "--"
        vehicleContextView.text = "$speed km/h"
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
        val root = FrameLayout(context).apply {
            setBackgroundColor(Color.rgb(3, 37, 61))
            contentDescription = "AegisDrive vehicle digital twin home"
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
            isClickable = false
            isFocusable = false
            isFocusableInTouchMode = false
            setOnTouchListener { _, _ -> true }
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
        root.addView(vehicleView, FrameLayout.LayoutParams(
            FrameLayout.LayoutParams.MATCH_PARENT, FrameLayout.LayoutParams.MATCH_PARENT
        ))

        statePulseView = View(context).apply {
            alpha = 0f
            background = GradientDrawable().apply {
                setColor(Color.TRANSPARENT)
                setStroke(dp(2), Color.argb(210, 86, 227, 242))
                shape = GradientDrawable.OVAL
            }
            contentDescription = "Vehicle state feedback pulse"
        }
        root.addView(statePulseView, FrameLayout.LayoutParams(dp(640), dp(246)).apply {
            gravity = Gravity.CENTER
            topMargin = dp(54)
        })

        root.addView(vehicleStatusStrip(context), FrameLayout.LayoutParams(
            FrameLayout.LayoutParams.MATCH_PARENT, dp(46)
        ).apply {
            gravity = Gravity.TOP
            setMargins(dp(24), dp(10), dp(24), 0)
        })

        root.addView(clockPanel(context), FrameLayout.LayoutParams(
            dp(210), dp(160)
        ).apply {
            gravity = Gravity.TOP or Gravity.START
            setMargins(dp(34), dp(72), 0, 0)
        })

        root.addView(trustCapsule(context), FrameLayout.LayoutParams(
            dp(196), dp(46)
        ).apply {
            gravity = Gravity.TOP or Gravity.END
            setMargins(0, dp(72), dp(30), 0)
        })

        eventCardView = eventCard(context)
        root.addView(eventCardView, FrameLayout.LayoutParams(
            dp(448), dp(108)
        ).apply {
            gravity = Gravity.TOP or Gravity.CENTER_HORIZONTAL
            topMargin = dp(72)
        })

        vehicleSheetView = vehicleControlSheet(context)
        root.addView(vehicleSheetView, FrameLayout.LayoutParams(
            dp(520), dp(116)
        ).apply {
            gravity = Gravity.BOTTOM or Gravity.CENTER_HORIZONTAL
            bottomMargin = dp(112)
        })

        root.addView(vehicleQuickDock(context), FrameLayout.LayoutParams(
            dp(1060), dp(84)
        ).apply {
            gravity = Gravity.BOTTOM or Gravity.CENTER_HORIZONTAL
            bottomMargin = dp(18)
        })

        root.addView(hiddenGatewayBindings(context), FrameLayout.LayoutParams(1, 1).apply {
            gravity = Gravity.BOTTOM or Gravity.END
        })
        return root
    }

    private fun vehicleStatusStrip(context: Context): View {
        val strip = LinearLayout(context).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
            setPadding(dp(8), 0, dp(8), 0)
            contentDescription = "Vehicle status strip"
        }

        strip.addView(label("A", 10f, Color.WHITE, true).apply {
            gravity = Gravity.CENTER
            background = glassTint(21, 112, 151, 225, 86, 227, 242, 120, 15)
            contentDescription = "Driver profile"
        }, LinearLayout.LayoutParams(dp(30), dp(30)))
        strip.addView(label("AEGISDRIVE", 10f, Color.argb(245, 244, 251, 255), true).apply {
            setPadding(dp(10), 0, dp(22), 0)
        })
        strip.addView(label("电量", 9f, Color.argb(188, 226, 246, 252), false))
        strip.addView(label("--%", 11f, Color.rgb(104, 225, 176), true).apply {
            vehicleBatteryView = this
            setPadding(dp(6), 0, dp(24), 0)
        })
        strip.addView(label("--", 11f, Color.rgb(3, 37, 61), true).apply {
            vehiclePillView = this
            gravity = Gravity.CENTER
            background = rounded(Color.rgb(86, 227, 242), 12)
        }, LinearLayout.LayoutParams(dp(30), dp(28)))
        strip.addView(label("P   R   N   D", 10f, Color.argb(166, 238, 249, 252), true).apply {
            setPadding(dp(10), 0, dp(18), 0)
        })
        strip.addView(label("-- km/h", 11f, Color.WHITE, true).apply {
            vehicleContextView = this
        })
        strip.addView(View(context), LinearLayout.LayoutParams(0, 1, 1f))
        strip.addView(label("◆  安全底座", 10f, Color.rgb(104, 225, 176), true).apply {
            setPadding(dp(12), 0, dp(18), 0)
        })
        strip.addView(label("5G   ▮▮▮", 10f, Color.WHITE, true).apply {
            setPadding(0, 0, dp(6), 0)
        })
        return strip
    }

    private fun clockPanel(context: Context): View {
        val now = Date()
        val time = SimpleDateFormat("HH:mm", Locale.getDefault()).format(now)
        val weekday = SimpleDateFormat("EEEE", Locale.CHINA).format(now)
        val date = SimpleDateFormat("M月d日", Locale.CHINA).format(now)
        return LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(6), dp(4), dp(6), dp(4))
            addView(label(time, 42f, Color.WHITE, false))
            addView(label("$weekday   $date", 16f, Color.argb(228, 255, 255, 255), false).apply {
                setPadding(0, dp(2), 0, 0)
            })
            addView(label("早上好，欢迎回来", 10f, Color.argb(185, 226, 246, 252), true).apply {
                setPadding(0, dp(10), 0, 0)
            })
        }
    }

    private fun trustCapsule(context: Context): View {
        val capsule = LinearLayout(context).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
            setPadding(dp(8), dp(7), dp(8), dp(7))
            background = glass(58, 86, 17)
            contentDescription = "Gateway trust capsule"
        }
        capsule.addView(label("◆", 11f, Color.rgb(104, 225, 176), true).apply {
            gravity = Gravity.CENTER
        }, LinearLayout.LayoutParams(dp(30), dp(30)))
        capsule.addView(pill("正在连接", Color.rgb(255, 205, 122), Color.TRANSPARENT).apply {
            liveBadge = this
            setPadding(dp(2), 0, dp(2), 0)
        }, LinearLayout.LayoutParams(0, dp(28), 1f))
        gatewaySourceValue = TextView(context)
        gatewayConnectionValue = TextView(context)
        return capsule
    }

    private fun eventCard(context: Context): View {
        val card = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(16), dp(11), dp(16), dp(10))
            background = glassTint(5, 45, 73, 184, 86, 227, 242, 120, 18)
            visibility = View.GONE
            alpha = 0f
            contentDescription = "Contextual vehicle event"
        }
        val header = LinearLayout(context).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
        }
        header.addView(label("视觉预演", 9f, Color.rgb(86, 227, 242), true).apply {
            eventKickerValue = this
        }, LinearLayout.LayoutParams(0, dp(20), 1f))
        header.addView(label("×", 16f, Color.argb(190, 244, 251, 255), false).apply {
            gravity = Gravity.CENTER
            isClickable = true
            setOnClickListener { hideEventCard() }
            contentDescription = "关闭提示"
        }, LinearLayout.LayoutParams(dp(32), dp(28)))
        card.addView(header)
        card.addView(label("车辆状态", 16f, Color.WHITE, true).apply {
            eventTitleValue = this
        })
        card.addView(label("", 11f, Color.argb(220, 232, 247, 252), false).apply {
            eventBodyValue = this
            setPadding(0, dp(3), 0, dp(6))
        })
        eventProgressTrack = FrameLayout(context).apply {
            background = rounded(Color.argb(78, 225, 245, 250), 3)
            visibility = View.GONE
        }.also { track ->
            eventProgressFill = View(context).apply {
                background = rounded(Color.rgb(86, 227, 242), 3)
            }
            (track as FrameLayout).addView(eventProgressFill, FrameLayout.LayoutParams(0, dp(3)))
        }
        card.addView(eventProgressTrack, LinearLayout.LayoutParams(LinearLayout.LayoutParams.MATCH_PARENT, dp(3)))
        return card
    }

    private fun vehicleQuickDock(context: Context): View {
        val dock = LinearLayout(context).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER
            setPadding(dp(14), dp(9), dp(14), dp(9))
            background = glassTint(3, 30, 51, 188, 86, 227, 242, 92, 26)
            elevation = dp(8).toFloat()
            contentDescription = "AegisDrive control shelf"
        }
        dock.addView(climateControl("22°", "主驾 · 自动"), LinearLayout.LayoutParams(dp(170), dp(64)))
        dock.addView(shelfDivider(context), LinearLayout.LayoutParams(dp(1), dp(42)).apply {
            leftMargin = dp(10); rightMargin = dp(14)
        })
        dock.addView(dockControl("◇", "车辆", Color.rgb(86, 227, 242), selected = true) { toggleVehicleSheet() })
        dock.addView(dockControl("⌖", "地图", Color.WHITE) { showComingSoon("地图") })
        dock.addView(dockControl("♫", "媒体", Color.WHITE) { showComingSoon("媒体") })
        dock.addView(dockControl("◡", "电话", Color.WHITE) { showComingSoon("电话") })
        dock.addView(dockControl("∷", "应用", Color.WHITE) { showComingSoon("应用") })
        dock.addView(shelfDivider(context), LinearLayout.LayoutParams(dp(1), dp(42)).apply {
            leftMargin = dp(14); rightMargin = dp(12)
        })
        dock.addView(climateControl("22°", "副驾 · 自动"), LinearLayout.LayoutParams(dp(170), dp(64)))
        return dock
    }

    private fun climateControl(value: String, caption: String): View = LinearLayout(this).apply {
        orientation = LinearLayout.HORIZONTAL
        gravity = Gravity.CENTER
        isClickable = true
        contentDescription = "$caption，未接 VHAL"
        setOnClickListener {
            showEvent("座舱环境 · 视觉预演", "温度 $value", "物理空调将在 OVB/VHAL 接入后可控", Color.rgb(86, 227, 242), 2800L)
        }
        addView(label("−", 22f, Color.argb(180, 244, 251, 255), false).apply { gravity = Gravity.CENTER }, LinearLayout.LayoutParams(dp(34), dp(52)))
        val copy = LinearLayout(this@MainActivity).apply { orientation = LinearLayout.VERTICAL; gravity = Gravity.CENTER }
        copy.addView(label(value, 21f, Color.WHITE, false).apply { gravity = Gravity.CENTER })
        copy.addView(label(caption, 8f, Color.argb(165, 226, 246, 252), true).apply { gravity = Gravity.CENTER })
        addView(copy, LinearLayout.LayoutParams(dp(84), dp(54)))
        addView(label("+", 21f, Color.argb(210, 244, 251, 255), false).apply { gravity = Gravity.CENTER }, LinearLayout.LayoutParams(dp(34), dp(52)))
    }

    private fun shelfDivider(context: Context): View = View(context).apply {
        setBackgroundColor(Color.argb(62, 191, 235, 244))
    }

    private fun dockControl(glyph: String, title: String, accent: Int, selected: Boolean = false, action: () -> Unit): LinearLayout =
        LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER
            setPadding(dp(8), dp(3), dp(8), dp(3))
            background = if (selected) glassTint(32, 123, 157, 136, 86, 227, 242, 96, 18) else rounded(Color.TRANSPARENT, 18)
            isClickable = true
            isFocusable = true
            contentDescription = title
            setOnClickListener { action() }
            addView(label(glyph, if (glyph.length > 2) 13f else 20f, accent, true).apply {
                gravity = Gravity.CENTER
            }, LinearLayout.LayoutParams(LinearLayout.LayoutParams.MATCH_PARENT, dp(30)))
            addView(label(title, 9f, Color.argb(225, 244, 251, 255), true).apply {
                gravity = Gravity.CENTER
                letterSpacing = 0.03f
            }, LinearLayout.LayoutParams(LinearLayout.LayoutParams.MATCH_PARENT, dp(22)))
            layoutParams = LinearLayout.LayoutParams(dp(118), dp(62)).apply { marginEnd = dp(2) }
        }

    private fun vehicleControlSheet(context: Context): View {
        val sheet = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(14), dp(10), dp(14), dp(10))
            background = glassTint(4, 36, 59, 236, 86, 227, 242, 88, 20)
            visibility = View.GONE
            alpha = 0f
            elevation = dp(10).toFloat()
            contentDescription = "车辆快捷控制，视觉预演"
        }
        val title = LinearLayout(context).apply { orientation = LinearLayout.HORIZONTAL; gravity = Gravity.CENTER_VERTICAL }
        title.addView(label("车辆控制", 11f, Color.WHITE, true), LinearLayout.LayoutParams(0, dp(24), 1f))
        title.addView(label("预演模式", 8f, Color.rgb(255, 205, 122), true).apply { gravity = Gravity.END })
        sheet.addView(title)
        val actions = LinearLayout(context).apply { orientation = LinearLayout.HORIZONTAL; gravity = Gravity.CENTER }
        val lock = sheetAction("◇", "已上锁", Color.rgb(86, 227, 242)) { toggleLockPreview() }
        lockGlyphValue = lock.getChildAt(0) as TextView
        lockStateValue = lock.getChildAt(1) as TextView
        actions.addView(lock)
        actions.addView(sheetAction("↥", "系统更新", Color.rgb(104, 225, 176)) { startOtaPreview() })
        actions.addView(sheetAction("△", "道路感知", Color.rgb(255, 181, 74)) { showV2xPreview() })
        actions.addView(sheetAction("×", "收起", Color.argb(190, 244, 251, 255)) { hideVehicleSheet() })
        sheet.addView(actions, LinearLayout.LayoutParams(LinearLayout.LayoutParams.MATCH_PARENT, dp(70)))
        return sheet
    }

    private fun sheetAction(glyph: String, title: String, accent: Int, action: () -> Unit): LinearLayout =
        LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER
            isClickable = true
            contentDescription = "$title，视觉预演"
            setOnClickListener { action() }
            addView(label(glyph, 18f, accent, true).apply { gravity = Gravity.CENTER }, LinearLayout.LayoutParams(dp(112), dp(31)))
            addView(label(title, 9f, Color.argb(220, 244, 251, 255), true).apply { gravity = Gravity.CENTER }, LinearLayout.LayoutParams(dp(112), dp(28)))
            layoutParams = LinearLayout.LayoutParams(dp(120), dp(62))
        }

    private fun toggleVehicleSheet() {
        if (vehicleSheetView.visibility == View.VISIBLE) hideVehicleSheet() else {
            vehicleSheetView.visibility = View.VISIBLE
            vehicleSheetView.alpha = 0f
            vehicleSheetView.translationY = dp(12).toFloat()
            vehicleSheetView.animate().alpha(1f).translationY(0f).setDuration(220L).setInterpolator(DecelerateInterpolator()).start()
        }
    }

    private fun hideVehicleSheet() {
        vehicleSheetView.animate().cancel()
        vehicleSheetView.animate().alpha(0f).translationY(dp(10).toFloat()).setDuration(180L)
            .withEndAction { vehicleSheetView.visibility = View.GONE }.start()
    }

    private fun showComingSoon(name: String) {
        hideVehicleSheet()
        showEvent("$name · 系统入口", "${name}服务准备就绪", "平台应用接入将在下一前端任务完成；当前不伪造运行状态", Color.rgb(86, 227, 242), 3000L)
    }

    private fun toggleLockPreview() {
        otaAnimator?.cancel()
        previewUnlocked = !previewUnlocked
        lockGlyphValue.text = if (previewUnlocked) "◈" else "◇"
        lockStateValue.text = if (previewUnlocked) "已解锁" else "已上锁"
        pulseVehicle(if (previewUnlocked) Color.rgb(86, 227, 242) else Color.rgb(104, 225, 176))
        showEvent(
            "数字钥匙 · 视觉预演",
            if (previewUnlocked) "车辆已解锁" else "车辆已上锁",
            if (previewUnlocked) "迎宾灯已点亮，车辆可以进入" else "车门与后备箱均已锁止",
            if (previewUnlocked) Color.rgb(86, 227, 242) else Color.rgb(104, 225, 176),
            2600L
        )
    }

    private fun startOtaPreview() {
        otaAnimator?.cancel()
        val accent = Color.rgb(104, 225, 176)
        showEvent("OTA · 视觉预演", "正在准备系统更新", "下载更新 · 0%", accent, null, true)
        otaAnimator = ValueAnimator.ofInt(0, 100).apply {
            duration = 4200L
            interpolator = DecelerateInterpolator()
            addUpdateListener { animator ->
                val progress = animator.animatedValue as Int
                eventBodyValue.text = when {
                    progress < 78 -> "下载更新 · $progress%"
                    progress < 96 -> "正在校验更新包 · $progress%"
                    else -> "正在完成准备 · $progress%"
                }
                val width = ((eventProgressTrack.width.coerceAtLeast(dp(380))) * progress / 100f).toInt()
                eventProgressFill.layoutParams = (eventProgressFill.layoutParams as FrameLayout.LayoutParams).apply {
                    this.width = width
                }
            }
            addListener(object : android.animation.AnimatorListenerAdapter() {
                override fun onAnimationEnd(animation: android.animation.Animator) {
                    eventTitleValue.text = "系统更新已准备好"
                    eventBodyValue.text = "车辆驻车后可安装 · 预计 18 分钟"
                    eventProgressFill.layoutParams = (eventProgressFill.layoutParams as FrameLayout.LayoutParams).apply {
                        width = eventProgressTrack.width
                    }
                    pulseVehicle(accent)
                    scheduleEventHide(3600L)
                }
            })
            start()
        }
    }

    private fun showV2xPreview() {
        otaAnimator?.cancel()
        pulseVehicle(Color.rgb(255, 181, 74))
        showEvent(
            "道路感知 · 视觉预演",
            "前方有临时停车车辆",
            "450 m · 建议提前减速并留意右侧车道",
            Color.rgb(255, 181, 74),
            5200L
        )
    }

    private fun showEvent(kicker: String, title: String, body: String, accent: Int, autoHideMs: Long?, progress: Boolean = false) {
        eventToken += 1
        eventKickerValue.text = kicker
        eventKickerValue.setTextColor(accent)
        eventTitleValue.text = title
        eventBodyValue.text = body
        eventProgressTrack.visibility = if (progress) View.VISIBLE else View.GONE
        eventProgressFill.background = rounded(accent, 3)
        eventProgressFill.layoutParams = (eventProgressFill.layoutParams as FrameLayout.LayoutParams).apply { width = 0 }
        eventCardView.background = glassTint(
            if (accent == Color.rgb(255, 181, 74)) 57 else 5,
            if (accent == Color.rgb(255, 181, 74)) 42 else 45,
            if (accent == Color.rgb(255, 181, 74)) 22 else 73,
            190,
            Color.red(accent), Color.green(accent), Color.blue(accent), 130, 18
        )
        eventCardView.visibility = View.VISIBLE
        eventCardView.animate().cancel()
        eventCardView.alpha = 0f
        eventCardView.translationY = -dp(12).toFloat()
        eventCardView.animate().alpha(1f).translationY(0f).setDuration(260L).setInterpolator(DecelerateInterpolator()).start()
        autoHideMs?.let { scheduleEventHide(it) }
    }

    private fun scheduleEventHide(delayMs: Long) {
        val token = eventToken
        eventCardView.postDelayed({ if (token == eventToken) hideEventCard() }, delayMs)
    }

    private fun hideEventCard() {
        eventToken += 1
        eventCardView.animate().cancel()
        eventCardView.animate().alpha(0f).translationY(-dp(10).toFloat()).setDuration(200L)
            .withEndAction { eventCardView.visibility = View.GONE }
            .start()
    }

    private fun pulseVehicle(accent: Int) {
        statePulseView.background = GradientDrawable().apply {
            setColor(Color.TRANSPARENT)
            setStroke(dp(2), Color.argb(220, Color.red(accent), Color.green(accent), Color.blue(accent)))
            shape = GradientDrawable.OVAL
        }
        statePulseView.animate().cancel()
        statePulseView.alpha = 0f
        statePulseView.scaleX = 0.78f
        statePulseView.scaleY = 0.78f
        statePulseView.animate().alpha(0.88f).scaleX(1.06f).scaleY(1.06f).setDuration(420L)
            .withEndAction {
                statePulseView.animate().alpha(0f).scaleX(1.16f).scaleY(1.16f).setDuration(700L).start()
            }.start()
    }

    private fun hiddenGatewayBindings(context: Context): View = LinearLayout(context).apply {
        visibility = View.GONE
        gatewayFreshnessValue = TextView(context)
        gatewayInteractionValue = TextView(context)
        recentEventValue = TextView(context)
        trustAuthorityDetail = TextView(context)
        trustExecutionDetail = TextView(context)
        trustEvidenceDetail = TextView(context)
        trustTransitionDetail = TextView(context)
        addView(gatewayFreshnessValue)
        addView(gatewayInteractionValue)
        addView(recentEventValue)
        addView(trustAuthorityDetail)
        addView(trustExecutionDetail)
        addView(trustEvidenceDetail)
        addView(trustTransitionDetail)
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
        typeface = Typeface.create(if (bold) "sans-serif-medium" else if (size >= 17f) "sans-serif-light" else "sans-serif", Typeface.NORMAL)
        letterSpacing = if (size <= 12f) 0.08f else 0f
        setLineSpacing(0f, 1.05f)
    }

    private fun rounded(color: Int, radius: Int): GradientDrawable = GradientDrawable().apply {
        setColor(color)
        cornerRadius = dp(radius).toFloat()
    }

    private fun glass(fillAlpha: Int, strokeAlpha: Int, radius: Int): GradientDrawable = GradientDrawable().apply {
        setColor(Color.argb(fillAlpha, 3, 37, 63))
        setStroke(dp(1), Color.argb(strokeAlpha, 99, 224, 241))
        cornerRadius = dp(radius).toFloat()
    }

    private fun glassTint(
        red: Int,
        green: Int,
        blue: Int,
        fillAlpha: Int,
        strokeRed: Int,
        strokeGreen: Int,
        strokeBlue: Int,
        strokeAlpha: Int,
        radius: Int
    ): GradientDrawable = GradientDrawable().apply {
        setColor(Color.argb(fillAlpha, red, green, blue))
        setStroke(dp(1), Color.argb(strokeAlpha, strokeRed, strokeGreen, strokeBlue))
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
        val amberSurface: Int = Color.argb(168, 77, 58, 28),
        val violet: Int = Color.rgb(180, 157, 255),
        val green: Int = Color.rgb(111, 224, 154),
        val greenSurface: Int = Color.rgb(25, 74, 51)
    )
}
