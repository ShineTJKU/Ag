plugins { id("com.android.application"); kotlin("android") }

android {
    namespace = "com.aegisdrive.cockpit"
    compileSdk = 35
    useLibrary("android.car", false)
    defaultConfig { applicationId = "com.aegisdrive.cockpit"; minSdk = 29; targetSdk = 35; versionCode = 1; versionName = "0.1.0" }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_21
        targetCompatibility = JavaVersion.VERSION_21
    }
}

kotlin { jvmToolchain(21) }

dependencies { implementation("androidx.core:core-ktx:1.15.0"); implementation("androidx.appcompat:appcompat:1.7.0") }
