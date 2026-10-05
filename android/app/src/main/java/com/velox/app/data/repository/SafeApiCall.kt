package com.velox.app.data.repository

import com.velox.app.data.api.ApiErrorText
import com.velox.app.data.model.DataWrapper
import com.velox.app.data.model.MessageResponse
import com.velox.app.domain.model.DataResult
import com.velox.app.domain.model.DataError
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import retrofit2.Response
import timber.log.Timber
import java.net.ConnectException
import java.net.SocketTimeoutException
import java.net.UnknownHostException

/**
 * Converts a Retrofit [Response]<[DataWrapper]<T>> into a [DataResult]<R>.
 *
 * Handles:
 * - Network exceptions → DataError.Kind.Network
 * - 401 → DataError.Kind.Unauthorized
 * - 404 → DataError.Kind.NotFound
 * - 400/422 → DataError.Kind.Validation
 * - 5xx → DataError.Kind.Server
 * - Successful response → maps body via [transform]
 *
 * Usage:
 * ```
 * suspend fun getSessions(): DataResult<List<Session>> =
 *     safeApiCall({ api.getSessions() }) { dtoList ->
 *         dtoList.map { it.toDomain() }
 *     }
 * ```
 */
suspend fun <T, R> safeApiCall(
    apiCall: suspend () -> Response<DataWrapper<T>>,
    transform: (T) -> R,
): DataResult<R> {
    return try {
        val response = apiCall()
        if (response.isSuccessful) {
            val body = response.body()
            if (body != null) {
                DataResult.success(transform(body.data))
            } else {
                DataResult.server("Empty response body", response.code())
            }
        } else {
            classifyHttpError(response.code(), response.errorBody()?.string())
        }
    } catch (e: Exception) {
        classifyException(e)
    }
}

/**
 * Variant for [MessageResponse] endpoints that return no meaningful data.
 * Returns [DataResult]<[Unit]>.
 */
suspend fun safeMessageCall(
    apiCall: suspend () -> Response<MessageResponse>,
): DataResult<Unit> {
    return try {
        val response = apiCall()
        if (response.isSuccessful) {
            DataResult.success(Unit)
        } else {
            classifyHttpError(response.code(), response.errorBody()?.string())
        }
    } catch (e: Exception) {
        classifyException(e)
    }
}

/**
 * Variant for raw response bodies (e.g. [AppVersionDto] without [DataWrapper]).
 */
suspend fun <T, R> safeRawApiCall(
    apiCall: suspend () -> Response<T>,
    transform: (T) -> R,
): DataResult<R> {
    return try {
        val response = apiCall()
        if (response.isSuccessful) {
            val body = response.body()
            if (body != null) {
                DataResult.success(transform(body))
            } else {
                DataResult.server("Empty response body", response.code())
            }
        } else {
            classifyHttpError(response.code(), response.errorBody()?.string())
        }
    } catch (e: Exception) {
        classifyException(e)
    }
}

/**
 * The backend's error body, `{"error": "...", "errorCode": "AUTH:10001", "statusCode": 401}`.
 * Older servers send only `error`; a body of another shape becomes the [message] as it is.
 */
internal data class ApiErrorBody(val message: String, val code: String?)

internal fun parseApiError(errorBody: String?): ApiErrorBody? {
    val body = errorBody?.takeIf { it.isNotBlank() } ?: return null
    val json = runCatching { Json.parseToJsonElement(body).jsonObject }.getOrNull()
        ?: return ApiErrorBody(body, null)
    val code = runCatching { json["errorCode"]?.jsonPrimitive?.content }.getOrNull()
    val message = runCatching { json["error"]?.jsonPrimitive?.content }.getOrNull()
    return ApiErrorBody(message ?: body, code)
}

/**
 * The text to show for an error body: the app's text for its code, else the server's
 * message, so screens don't show raw JSON.
 */
internal fun apiErrorMessage(errorBody: String?): String? {
    val error = parseApiError(errorBody) ?: return null
    return ApiErrorText.of(error.code) ?: error.message
}

private fun <T> classifyHttpError(httpCode: Int, errorBody: String?): DataResult<T> {
    val error = parseApiError(errorBody)
    val message = ApiErrorText.of(error?.code) ?: error?.message ?: "HTTP $httpCode"
    val kind = when (httpCode) {
        401 -> DataError.Kind.Unauthorized
        404 -> DataError.Kind.NotFound
        in 400..499 -> DataError.Kind.Validation
        in 500..599 -> DataError.Kind.Server
        else -> DataError.Kind.Unknown
    }
    return DataResult.error(kind, message, httpCode, error?.code)
}

private fun <T> classifyException(e: Exception): DataResult<T> {
    Timber.e(e, "API call failed")
    return when (e) {
        is UnknownHostException,
        is ConnectException,
        is SocketTimeoutException -> DataResult.network(e.message ?: "Network error")
        else -> DataResult.unknown(e)
    }
}
