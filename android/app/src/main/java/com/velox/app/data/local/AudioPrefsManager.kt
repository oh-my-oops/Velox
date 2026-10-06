package com.velox.app.data.local

import android.content.Context
import androidx.annotation.Keep
import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.booleanPreferencesKey
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.floatPreferencesKey
import androidx.datastore.preferences.core.intPreferencesKey
import androidx.datastore.preferences.core.stringPreferencesKey
import androidx.datastore.preferences.preferencesDataStore
import com.velox.app.domain.model.music.AudioLab
import com.velox.app.domain.model.music.AudioSettings
import com.velox.app.domain.model.music.CrossfeedLevel
import com.velox.app.domain.model.music.EqFilter
import com.velox.app.domain.model.music.EqFilterType
import com.velox.app.domain.model.music.EqMode
import com.velox.app.domain.model.music.Equalizer
import com.velox.app.domain.model.music.HeadphoneEq
import com.velox.app.domain.model.music.ReplayGainMode
import dagger.hilt.android.qualifiers.ApplicationContext
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.FlowPreview
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.debounce
import kotlinx.coroutines.flow.drop
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.serialization.Serializable
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import javax.inject.Inject
import javax.inject.Singleton

private val Context.audioDataStore: DataStore<Preferences> by preferencesDataStore(name = "velox_audio")

// The sound settings of this device (see AudioSettings and AudioLab).
@Singleton
class AudioPrefsManager @Inject constructor(@ApplicationContext context: Context) {
    private val store = context.audioDataStore
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)

    // A StateFlow, so the audio thread can read the latest settings at once.
    val settings: StateFlow<AudioSettings> = store.data
        .map { prefs ->
            AudioSettings(
                replayGain = prefs[REPLAY_GAIN]
                    ?.let { name -> ReplayGainMode.entries.firstOrNull { it.name == name } }
                    ?: ReplayGainMode.Off,
                preampDb = prefs[PREAMP] ?: 0f,
                preventClipping = prefs[PREVENT_CLIPPING] ?: true,
                crossfadeSeconds = prefs[CROSSFADE] ?: 0,
            )
        }
        .stateIn(scope, SharingStarted.Eagerly, AudioSettings())

    // The Audio Lab settings of each output, by AudioOutput.key. Changes
    // apply at once and are saved when they pause, so a dragged slider is
    // heard as it moves without a write for every step.
    private val _labs = MutableStateFlow<Map<String, AudioLab>>(emptyMap())
    val labs: StateFlow<Map<String, AudioLab>> = _labs.asStateFlow()

    init {
        scope.launch { loadAndSaveLabs() }
    }

    fun setReplayGain(mode: ReplayGainMode) = update { it[REPLAY_GAIN] = mode.name }

    fun setPreamp(db: Float) = update { it[PREAMP] = db }

    fun setPreventClipping(on: Boolean) = update { it[PREVENT_CLIPPING] = on }

    fun setCrossfade(seconds: Int) = update { it[CROSSFADE] = seconds }

    fun updateLab(output: String, change: (AudioLab) -> AudioLab) =
        _labs.update { it + (output to change(it[output] ?: AudioLab())) }

    private fun update(change: (androidx.datastore.preferences.core.MutablePreferences) -> Unit) {
        scope.launch { store.edit(change) }
    }

    @OptIn(FlowPreview::class)
    private suspend fun loadAndSaveLabs() {
        val stored = store.data.first()[LABS]?.let { text ->
            runCatching { json.decodeFromString<Map<String, StoredLab>>(text) }.getOrNull()
        }.orEmpty()
        _labs.update { changed -> stored.mapValues { it.value.toLab() } + changed }
        _labs.drop(1).debounce(SAVE_DELAY_MS).collect { labs ->
            store.edit { it[LABS] = json.encodeToString(labs.mapValues { lab -> lab.value.toStored() }) }
        }
    }

    private companion object {
        val REPLAY_GAIN = stringPreferencesKey("replay_gain")
        val PREAMP = floatPreferencesKey("preamp_db")
        val PREVENT_CLIPPING = booleanPreferencesKey("prevent_clipping")
        val CROSSFADE = intPreferencesKey("crossfade_seconds")
        val LABS = stringPreferencesKey("audio_labs")
        const val SAVE_DELAY_MS = 500L
        val json = Json { ignoreUnknownKeys = true }
    }
}

// How an AudioLab is saved. Enums by name, so renaming one resets it rather
// than breaking the rest.
@Keep
@Serializable
private data class StoredLab(
    val eq: Boolean = false,
    val eqMode: String = "",
    val bands: List<Float> = emptyList(),
    val headphone: StoredHeadphone? = null,
    val crossfeed: String = "",
    val balance: Float = 0f,
    val mono: Boolean = false,
)

@Keep
@Serializable
private data class StoredHeadphone(
    val name: String,
    val source: String,
    val path: String,
    val preamp: Float,
    val filters: List<StoredFilter>,
)

@Keep
@Serializable
private data class StoredFilter(val type: String, val freq: Float, val gain: Float, val q: Float)

private fun StoredLab.toLab() = AudioLab(
    eq = eq,
    eqMode = EqMode.entries.firstOrNull { it.name == eqMode } ?: EqMode.Bands,
    bands = bands.takeIf { it.size == Equalizer.BANDS.size } ?: Equalizer.FLAT,
    headphone = headphone?.let { h ->
        HeadphoneEq(
            name = h.name,
            source = h.source,
            path = h.path,
            preamp = h.preamp,
            filters = h.filters.mapNotNull { f ->
                EqFilterType.entries.firstOrNull { it.name == f.type }?.let { EqFilter(it, f.freq, f.gain, f.q) }
            },
        )
    },
    crossfeed = CrossfeedLevel.entries.firstOrNull { it.name == crossfeed } ?: CrossfeedLevel.Off,
    balance = balance.coerceIn(-1f, 1f),
    mono = mono,
)

private fun AudioLab.toStored() = StoredLab(
    eq = eq,
    eqMode = eqMode.name,
    bands = bands,
    headphone = headphone?.let { h ->
        StoredHeadphone(h.name, h.source, h.path, h.preamp, h.filters.map { StoredFilter(it.type.name, it.freq, it.gain, it.q) })
    },
    crossfeed = crossfeed.name,
    balance = balance,
    mono = mono,
)
