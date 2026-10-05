package com.velox.app

import android.app.Application
import com.velox.app.data.api.ApiErrorText
import dagger.hilt.android.HiltAndroidApp
import timber.log.Timber

@HiltAndroidApp
class VeloxApp : Application() {
    override fun onCreate() {
        super.onCreate()
        ApiErrorText.app = this
        if (BuildConfig.DEBUG) {
            Timber.plant(Timber.DebugTree())
        }
    }
}
