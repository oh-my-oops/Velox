import java.util.Properties

plugins {
    alias(libs.plugins.ksp)
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.android)
    alias(libs.plugins.kotlin.compose)
    alias(libs.plugins.kotlin.serialization)
    alias(libs.plugins.hilt.android)
    alias(libs.plugins.detekt)
    alias(libs.plugins.ktlint)
}

android {
    namespace = "com.velox.app"
    // Compose 1.13 needs 37.1; targetSdk (the behavior the app opts into) stays at 35.
    compileSdk {
        version = release(37) { minorApiLevel = 1 }
    }

    defaultConfig {
        applicationId = "org.ohmyoops.velox"
        minSdk = 26
        targetSdk = 35
        versionCode = 301
        versionName = "0.3.1"

        vectorDrawables {
            useSupportLibrary = true
        }

        // Read server URL from local.properties
        val localProperties = Properties()
        val localPropertiesFile = rootProject.file("../local.properties")
        if (localPropertiesFile.exists()) {
            localProperties.load(localPropertiesFile.inputStream())
        }
        val serverUrl = localProperties.getProperty("server.url") ?: "http://192.168.1.1:8098/api/"

        buildConfigField("String", "BASE_URL", "\"$serverUrl\"")
    }

    signingConfigs {
        create("release") {
            // scripts/release.sh sets VELOX_KEYSTORE (absolute path): CI checkouts have no keystore.
            storeFile = file(
                providers.environmentVariable("VELOX_KEYSTORE").orNull
                    ?: "../keystore/velox-release.keystore"
            )
            // PKCS12: the key uses the store password. scripts/release.sh loads it from
            // ~/.config/velox/keystore.env; it is never committed.
            val password = providers.environmentVariable("VELOX_KEYSTORE_PASSWORD").orNull
            storePassword = password
            keyAlias = "velox"
            keyPassword = password
        }
    }

    buildTypes {
        debug {
            isDebuggable = true
            applicationIdSuffix = ".debug"
        }
        release {
            isMinifyEnabled = true
            signingConfig = signingConfigs.getByName("release")
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro"
            )
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    buildFeatures {
        compose = true
        buildConfig = true
    }

    packaging {
        resources {
            excludes += "/META-INF/{AL2.0,LGPL2.1}"
        }
    }

    lint {
        // NonNullableMutableLiveDataDetector crashes with IncompatibleClassChangeError
        // on KaCallableMemberCall under newer Kotlin Analysis API. Project doesn't use
        // MutableLiveData (StateFlow + Hilt only), so disabling is safe.
        disable += "NullSafeMutableLiveData"
        // Voice search ("play X on Velox") isn't implemented: MusicLibraryCallback
        // doesn't handle search queries, so a MEDIA_PLAY_FROM_SEARCH filter would
        // advertise something that does nothing.
        disable += "MissingIntentFilterForMediaSearch"
    }
}

kotlin {
    compilerOptions {
        jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17)
        freeCompilerArgs.add("-opt-in=androidx.compose.material3.ExperimentalMaterial3Api")
    }
}

dependencies {
    // Core Android
    implementation(libs.androidx.core.ktx)
    implementation(libs.androidx.lifecycle.runtime.ktx)
    implementation(libs.androidx.lifecycle.runtime.compose)
    implementation(libs.androidx.lifecycle.viewmodel.compose)
    implementation(libs.androidx.activity.compose)

    // Compose
    implementation(platform(libs.androidx.compose.bom))
    implementation(libs.androidx.ui)
    implementation(libs.androidx.ui.graphics)
    implementation(libs.androidx.ui.tooling.preview)
    implementation(libs.androidx.material3)
    implementation(libs.androidx.material.icons.extended)
    debugImplementation(libs.androidx.ui.tooling)
    debugImplementation(libs.androidx.ui.test.manifest)

    // Navigation
    implementation(libs.androidx.navigation.compose)

    // TV Compose
    implementation(libs.androidx.tv.foundation)
    implementation(libs.androidx.tv.material)

    // Hilt
    implementation(libs.hilt.android)
    ksp(libs.hilt.android.compiler)
    implementation(libs.hilt.navigation.compose)

    // Network
    implementation(libs.retrofit)
    implementation(libs.okhttp)
    implementation(libs.retrofit.kotlinx.serialization.converter)
    implementation(libs.okhttp.logging)
    implementation(libs.kotlinx.serialization.json)
    implementation(libs.kotlinx.coroutines.core)
    implementation(libs.kotlinx.coroutines.android)

    // Image loading
    implementation(libs.coil.compose)
    implementation(libs.blurhash)

    // Media3 ExoPlayer
    implementation(libs.media3.exoplayer)
    implementation(libs.media3.exoplayer.hls)
    implementation(libs.media3.ui)
    implementation(libs.media3.session)
    implementation(libs.media3.datasource.okhttp)
    implementation(libs.reorderable)

    // DataStore
    implementation(libs.datastore.preferences)

    // Logging
    implementation(libs.timber)

    // WebView for YouTube
    implementation(libs.webkit)

    // Google Cast
    implementation(libs.cast.framework)

    // Testing
    testImplementation(libs.junit)
    androidTestImplementation(libs.androidx.junit)
    androidTestImplementation(libs.androidx.espresso.core)
    androidTestImplementation(platform(libs.androidx.compose.bom))
    androidTestImplementation(libs.androidx.ui.test.junit4)
    androidTestImplementation(libs.androidx.runner)
}

// ── Detekt ──────────────────────────────────────────────────────────────
detekt {
    config.setFrom(files("${rootProject.projectDir}/config/detekt/detekt.yml"))
    baseline = file("${rootProject.projectDir}/config/detekt/baseline.xml")
    buildUponDefaultConfig = true
    parallel = true
}

// ── ktlint ──────────────────────────────────────────────────────────────
ktlint {
    android.set(true)
    outputToConsole.set(true)
    ignoreFailures.set(false)
    filter {
        exclude("**/generated/**")
    }
}
