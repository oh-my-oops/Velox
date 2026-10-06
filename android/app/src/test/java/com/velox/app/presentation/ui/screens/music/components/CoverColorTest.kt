package com.velox.app.presentation.ui.screens.music.components

import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.toArgb
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class CoverColorTest {

    @Test
    fun `blurhashColor reads the average colour from characters 2 to 5`() {
        assertEquals(0xBE392A, blurhashColor("L0L+pe\$PfQ\$P\$PfQfQfQfQfQfQfQ"))
        assertEquals(0x979695, blurhashColor("LEHV6nWB2yk8pyo0adR*.7kCMdnj"))
        assertEquals(0xFF0000, blurhashColor("00TI:j"))
    }

    @Test
    fun `blurhashColor gives null for a missing or broken hash`() {
        assertNull(blurhashColor(null))
        assertNull(blurhashColor(""))
        assertNull(blurhashColor("L0L+p")) // too short
        assertNull(blurhashColor("L0L pe\$P")) // a space isn't base83
        assertNull(blurhashColor("00~~~~")) // above 0xFFFFFF
    }

    @Test
    fun `coverColor falls back to grey`() {
        assertEquals(0xFF535353.toInt(), coverColor(null).toArgb())
        assertEquals(0xFFBE392A.toInt(), coverColor("L0L+pe\$PfQ\$P").toArgb())
    }

    @Test
    fun `mix blends each sRGB channel like CSS color-mix`() {
        assertEquals(0xFF808080.toInt(), mix(Color.White, Color.Black, 0.5f).toArgb())
        // color-mix(in srgb, #e50a1e 46%, #1b1b1b) = rgb(119.9, 19.2, 28.4)
        assertEquals(0xFF78131C.toInt(), mix(Color(0xFFE50A1E), Color(0xFF1B1B1B), 0.46f).toArgb())
    }
}
