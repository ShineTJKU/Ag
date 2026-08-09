package com.aegisdrive.cockpit

import android.app.Activity
import android.os.Bundle
import android.widget.TextView

/** A deliberately small AAOS shell; business truth remains in Gateway V2. */
class MainActivity : Activity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val view = TextView(this)
        view.text = "AegisTrust Gateway\nLoading presentation snapshot…"
        view.textSize = 22f
        setContentView(view)
        // A production build injects the local Gateway base URL through the
        // vehicle profile. No Cloud URL, token, CEK or private key is accepted.
    }
}
