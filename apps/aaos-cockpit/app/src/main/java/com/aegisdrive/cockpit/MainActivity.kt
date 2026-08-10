package com.aegisdrive.cockpit

import android.app.Activity
import android.content.Context
import android.graphics.Color
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.os.Bundle
import android.view.Gravity
import android.view.View
import android.widget.HorizontalScrollView
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView

/**
 * First screen slice for the AAOS Cockpit.
 *
 * This screen is deliberately preview-only. Gateway truth, VHAL signals and
 * CarUxRestrictions are wired by TASK-027/TASK-028; no local preview value is
 * presented as a completed or verified operation.
 */
class MainActivity : Activity() {
    private val palette = Palette()
    private var density = 1f

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        density = resources.displayMetrics.density
        window.statusBarColor = palette.background
        window.navigationBarColor = palette.background
        setContentView(buildCockpit(this))
    }

    private fun buildCockpit(context: Context): View {
        val scroll = ScrollView(context).apply {
            setBackgroundColor(palette.background)
            isFillViewport = true
            contentDescription = "AegisTrust Cockpit preview"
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
        masthead.addView(pill("DEMO PREVIEW", palette.amber, palette.amberSurface))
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
        strip.addView(label("P", 30f, palette.cyan, true).apply {
            gravity = Gravity.CENTER
            background = rounded(palette.cyanSurface, 14)
            setPadding(dp(12), dp(3), dp(12), dp(3))
        }, LinearLayout.LayoutParams(dp(48), dp(48)))
        val vehicle = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(14), 0, 0, 0)
        }
        vehicle.addView(label("PARKED / PREVIEW CONTEXT", 11f, palette.cyan, true))
        vehicle.addView(label("0 km/h   ·   Gateway context not connected", 16f, palette.text, true).apply {
            setPadding(0, dp(5), 0, 0)
        })
        strip.addView(vehicle, LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, 1f))
        strip.addView(metric("88%", "battery", palette.text))
        strip.addView(metric("--", "doors", palette.muted))
        return strip
    }

    private fun gatewayCard(context: Context): View {
        val content = LinearLayout(context).apply { orientation = LinearLayout.VERTICAL }
        content.addView(row("Source", "Gateway V2 only", palette.cyan))
        content.addView(row("Connection", "Awaiting live snapshot", palette.amber))
        content.addView(row("Freshness", "Not established", palette.muted))
        content.addView(row("Interaction", "Read-only preview", palette.muted))
        return sectionCard(context, "GATEWAY READINESS", "One boundary · no Cloud or Simulator calls", content)
    }

    private fun trustSpineCard(context: Context): View {
        val content = LinearLayout(context).apply { orientation = LinearLayout.VERTICAL }
        content.addView(spineStep("01", "AUTHORITY", "Permit is verified by Gateway", palette.cyan, true))
        content.addView(spineStep("02", "EXECUTION", "Operation waits for vehicle context", palette.amber, false))
        content.addView(spineStep("03", "EVIDENCE", "Receipt and anchor remain explicit", palette.violet, false))
        content.addView(spineStep("04", "TRANSITION", "No green terminal state in preview", palette.muted, false))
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

    private fun spineStep(number: String, title: String, detail: String, color: Int, active: Boolean): View {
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
        copy.addView(label(detail, 13f, palette.muted, false).apply { setPadding(0, dp(3), 0, 0) })
        row.addView(copy, LinearLayout.LayoutParams(0, dp(48), 1f))
        return row
    }

    private fun row(key: String, value: String, color: Int): View {
        val row = LinearLayout(this).apply { orientation = LinearLayout.HORIZONTAL; gravity = Gravity.CENTER_VERTICAL; setPadding(0, dp(7), 0, dp(7)) }
        row.addView(label(key, 13f, palette.muted, false), LinearLayout.LayoutParams(0, dp(28), 1f))
        row.addView(label(value, 13f, color, true).apply { gravity = Gravity.END }, LinearLayout.LayoutParams(0, dp(28), 1.35f))
        return row
    }

    private fun metric(value: String, caption: String, color: Int): View {
        val metric = LinearLayout(this).apply { orientation = LinearLayout.VERTICAL; gravity = Gravity.END; setPadding(dp(16), 0, 0, 0) }
        metric.addView(label(value, 17f, color, true).apply { gravity = Gravity.END })
        metric.addView(label(caption, 11f, palette.muted, false).apply { gravity = Gravity.END; setPadding(0, dp(3), 0, 0) })
        return metric
    }

    private fun pill(text: String, color: Int, backgroundColor: Int): View = label(text, 11f, color, true).apply {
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
        val text: Int = Color.rgb(236, 243, 248),
        val muted: Int = Color.rgb(145, 163, 179),
        val cyan: Int = Color.rgb(101, 215, 232),
        val cyanSurface: Int = Color.rgb(24, 67, 78),
        val amber: Int = Color.rgb(245, 180, 74),
        val amberSurface: Int = Color.rgb(77, 58, 28),
        val violet: Int = Color.rgb(180, 157, 255)
    )
}
