package com.velox.app.data.repository

import com.velox.app.data.model.DataWrapper
import com.velox.app.domain.model.DataError
import com.velox.app.domain.model.DataResult
import kotlinx.coroutines.runBlocking
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import retrofit2.Response

class SafeApiCallTest {

    @Test
    fun `parseApiError reads the error envelope`() {
        val error = parseApiError("""{"error":"Media not found","errorCode":"MEDIA:10001","statusCode":404}""")
        assertEquals(ApiErrorBody("Media not found", "MEDIA:10001"), error)
    }

    @Test
    fun `parseApiError reads an older server's body`() {
        assertEquals(ApiErrorBody("invalid credentials", null), parseApiError("""{"error":"invalid credentials"}"""))
    }

    @Test
    fun `parseApiError keeps a body that isn't JSON`() {
        assertEquals(ApiErrorBody("Bad Gateway", null), parseApiError("Bad Gateway"))
        assertNull(parseApiError(" "))
        assertNull(parseApiError(null))
    }

    @Test
    fun `safeApiCall keeps the error code`() = runBlocking {
        val body = """{"error":"Username already exists","errorCode":"USER:10002","statusCode":409}"""
        val result = safeApiCall<String, String>(
            { Response.error<DataWrapper<String>>(409, body.toResponseBody("application/json".toMediaType())) },
        ) { it }

        // No app context in unit tests, so the server's message is kept.
        assertEquals(
            DataError(DataError.Kind.Validation, "Username already exists", 409, "USER:10002"),
            (result as DataResult.Error).error,
        )
    }
}
