package com.velox.app.playback.music

import android.content.Context
import android.media.AudioAttributes
import android.media.AudioDeviceCallback
import android.media.AudioDeviceInfo
import android.media.AudioManager
import android.os.Build
import android.os.Handler
import android.os.Looper
import dagger.hilt.android.qualifiers.ApplicationContext
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import javax.inject.Inject
import javax.inject.Singleton

enum class AudioOutputType { Speaker, Wired, Usb, Bluetooth, Hdmi, Other }

// Where music comes out. key tells devices apart for per-device settings:
// one per type for the built-in ones, one per product (USB) or address
// (Bluetooth) for the others.
data class AudioOutput(val type: AudioOutputType, val name: String, val key: String)

// AudioOutputMonitor follows the device media audio is routed to.
@Singleton
class AudioOutputMonitor @Inject constructor(@ApplicationContext context: Context) {
    private val audioManager = context.getSystemService(AudioManager::class.java)
    private val handler = Handler(Looper.getMainLooper())
    private val _current = MutableStateFlow(currentOutput())
    val current: StateFlow<AudioOutput> = _current.asStateFlow()

    init {
        audioManager.registerAudioDeviceCallback(
            object : AudioDeviceCallback() {
                override fun onAudioDevicesAdded(addedDevices: Array<out AudioDeviceInfo>) = refresh()

                override fun onAudioDevicesRemoved(removedDevices: Array<out AudioDeviceInfo>) = refresh()
            },
            handler,
        )
    }

    // The route can settle a moment after a device appears (Bluetooth), so
    // it is read again shortly after.
    private fun refresh() {
        _current.value = currentOutput()
        handler.postDelayed({ _current.value = currentOutput() }, ROUTE_SETTLE_MS)
    }

    private fun currentOutput(): AudioOutput {
        val routed = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            audioManager.getAudioDevicesForAttributes(MEDIA).firstOrNull()
        } else {
            null
        }
        // Before Android 13, guess the way Android routes media: USB, then
        // wired, then Bluetooth headphones win over the speaker.
        val device = routed ?: audioManager.getDevices(AudioManager.GET_DEVICES_OUTPUTS)
            .mapNotNull { device -> device.type.toOutputType()?.let { device to PRIORITY.indexOf(it) } }
            .maxByOrNull { it.second }
            ?.first
        return device?.toOutput() ?: SPEAKER
    }

    private fun AudioDeviceInfo.toOutput(): AudioOutput {
        val type = type.toOutputType() ?: AudioOutputType.Other
        val name = productName?.toString().orEmpty()
        // Android 8 gives no address: the name tells devices apart.
        val btAddress = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) address else ""
        val key = when (type) {
            AudioOutputType.Speaker -> "speaker"
            AudioOutputType.Wired -> "wired"
            AudioOutputType.Hdmi -> "hdmi"
            AudioOutputType.Bluetooth -> "bt:" + btAddress.ifEmpty { name }
            AudioOutputType.Usb, AudioOutputType.Other -> "${type.name.lowercase()}:$name"
        }
        return AudioOutput(type, name, key)
    }

    private fun Int.toOutputType(): AudioOutputType? = when (this) {
        AudioDeviceInfo.TYPE_BUILTIN_SPEAKER -> AudioOutputType.Speaker
        AudioDeviceInfo.TYPE_WIRED_HEADPHONES, AudioDeviceInfo.TYPE_WIRED_HEADSET -> AudioOutputType.Wired
        AudioDeviceInfo.TYPE_USB_HEADSET, AudioDeviceInfo.TYPE_USB_DEVICE, AudioDeviceInfo.TYPE_USB_ACCESSORY ->
            AudioOutputType.Usb
        AudioDeviceInfo.TYPE_BLUETOOTH_A2DP, AudioDeviceInfo.TYPE_BLE_HEADSET, AudioDeviceInfo.TYPE_BLE_SPEAKER ->
            AudioOutputType.Bluetooth
        AudioDeviceInfo.TYPE_HDMI -> AudioOutputType.Hdmi
        else -> null
    }

    private companion object {
        const val ROUTE_SETTLE_MS = 500L
        val SPEAKER = AudioOutput(AudioOutputType.Speaker, "", "speaker")
        // Lowest first.
        val PRIORITY = listOf(
            AudioOutputType.Speaker,
            AudioOutputType.Hdmi,
            AudioOutputType.Bluetooth,
            AudioOutputType.Wired,
            AudioOutputType.Usb,
        )
        val MEDIA: AudioAttributes = AudioAttributes.Builder()
            .setUsage(AudioAttributes.USAGE_MEDIA)
            .setContentType(AudioAttributes.CONTENT_TYPE_MUSIC)
            .build()
    }
}
