package com.velox.app.domain.model.music

import kotlin.math.log10
import kotlin.math.min

// The volume change that plays a track as loud as any other, alone or as part
// of its album. Gains in dB; peaks linear (1 = full scale, 0 = unknown).
data class MusicReplayGain(
    val trackGain: Float,
    val trackPeak: Float,
    val albumGain: Float,
    val albumPeak: Float,
)

enum class ReplayGainMode { Off, Track, Album, Auto }

// Sound settings of this device. They depend on the headphones or speakers
// it plays through, so they aren't synced through the server.
data class AudioSettings(
    val replayGain: ReplayGainMode = ReplayGainMode.Off,
    val preampDb: Float = 0f, // added to ReplayGain
    val preventClipping: Boolean = true, // never raise a track past its peak
    val crossfadeSeconds: Int = 0, // a track fades into the next; 0 = off
)

data class AppliedGain(val album: Boolean, val db: Float)

// ReplayGain raises a track by at most this much: more would make a quiet
// recording's hiss loud.
private const val MAX_GAIN_DB = 15f

// The volume change for a track, null when ReplayGain is off or the track has
// no data (it then plays unchanged). In auto mode a track played next to
// another of its album gets the album gain, so the album keeps its quiet and
// loud songs.
fun replayGainFor(rg: MusicReplayGain?, albumNearby: Boolean, settings: AudioSettings): AppliedGain? {
    if (rg == null) return null
    val album = when (settings.replayGain) {
        ReplayGainMode.Off -> return null
        ReplayGainMode.Track -> false
        ReplayGainMode.Album -> true
        ReplayGainMode.Auto -> albumNearby
    }
    val peak = if (album) rg.albumPeak else rg.trackPeak
    var db = min((if (album) rg.albumGain else rg.trackGain) + settings.preampDb, MAX_GAIN_DB)
    if (settings.preventClipping && peak > 0) db = min(db, -20 * log10(peak))
    return AppliedGain(album, db)
}
