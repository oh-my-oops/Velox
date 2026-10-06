package com.velox.app.playback.music

import android.os.SystemClock
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import javax.inject.Inject
import javax.inject.Singleton

sealed interface SleepTimer {
    data object Off : SleepTimer

    // endsAtMs is on the SystemClock.elapsedRealtime() clock.
    data class At(val endsAtMs: Long) : SleepTimer

    data object EndOfTrack : SleepTimer
}

// MusicSleepTimer holds the sleep timer the UI sets. MusicService carries it
// out, so it runs on with the screen off.
@Singleton
class MusicSleepTimer @Inject constructor() {
    private val _state = MutableStateFlow<SleepTimer>(SleepTimer.Off)
    val state: StateFlow<SleepTimer> = _state.asStateFlow()

    fun start(minutes: Int) {
        _state.value = SleepTimer.At(SystemClock.elapsedRealtime() + minutes * 60_000L)
    }

    fun stopAfterTrack() {
        _state.value = SleepTimer.EndOfTrack
    }

    fun cancel() {
        _state.value = SleepTimer.Off
    }
}
