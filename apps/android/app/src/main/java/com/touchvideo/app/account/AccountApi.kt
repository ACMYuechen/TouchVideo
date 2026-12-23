package com.touchvideo.app.account

import com.google.gson.Gson
import com.google.gson.JsonParseException
import com.google.gson.annotations.SerializedName
import okhttp3.OkHttpClient
import retrofit2.Response
import retrofit2.Retrofit
import retrofit2.converter.gson.GsonConverterFactory
import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.Header
import retrofit2.http.POST
import retrofit2.http.PUT
import java.util.concurrent.TimeUnit

internal data class School(val id: String, val name: String)

internal data class User(
    val id: String,
    val email: String,
    @SerializedName("has_password") val hasPassword: Boolean,
    val school: School? = null,
    @SerializedName("school_unavailable") val schoolUnavailable: Boolean = false,
)

// Keep credentials out of generated data class toString methods.
internal class SendCode(val purpose: String, val email: String?)
internal class CodeLogin(val email: String, val code: String)
internal class PasswordLogin(val email: String, val password: String)
internal class SchoolChoice(@SerializedName("school_id") val schoolId: String)
internal class PasswordChange(
    val code: String,
    @SerializedName("new_password") val newPassword: String,
    val email: String? = null,
)

internal class Login(val token: String?, val user: User?)
internal class Envelope<T>(val code: String?, val data: T?)
internal class AccountError(val code: String, val retryAfter: Int? = null) : Exception(code)

internal interface AccountApi {
    @POST("auth/email-codes")
    suspend fun sendCode(
        @Body body: SendCode,
        @Header("Authorization") bearer: String?,
    ): Response<Envelope<Unit>>

    @POST("auth/login/code")
    suspend fun loginByCode(@Body body: CodeLogin): Response<Envelope<Login>>

    @POST("auth/login/password")
    suspend fun loginByPassword(@Body body: PasswordLogin): Response<Envelope<Login>>

    @GET("users/me")
    suspend fun me(@Header("Authorization") bearer: String): Response<Envelope<User>>

    @GET("schools")
    suspend fun schools(@Header("Authorization") bearer: String): Response<Envelope<List<School>>>

    @PUT("users/me/school")
    suspend fun selectSchool(
        @Body body: SchoolChoice,
        @Header("Authorization") bearer: String,
    ): Response<Envelope<User>>

    @PUT("users/me/password")
    suspend fun setPassword(
        @Body body: PasswordChange,
        @Header("Authorization") bearer: String,
    ): Response<Envelope<Unit>>

    @POST("auth/password/reset")
    suspend fun resetPassword(@Body body: PasswordChange): Response<Envelope<Unit>>

    @POST("auth/logout")
    suspend fun logout(@Header("Authorization") bearer: String): Response<Envelope<Unit>>
}

private val gson = Gson()

internal const val API_URL = "http://127.0.0.1:8080/api/v1/"

internal fun createAccountApi(baseUrl: String = API_URL): AccountApi {
    val client = OkHttpClient.Builder()
        .callTimeout(15, TimeUnit.SECONDS)
        .retryOnConnectionFailure(false)
        .followRedirects(false)
        .build()
    return Retrofit.Builder()
        .baseUrl(baseUrl)
        .client(client)
        .addConverterFactory(GsonConverterFactory.create(gson))
        .build()
        .create(AccountApi::class.java)
}

// Both a wrong password and an expired session return HTTP 401. Keep their business codes distinct.
internal fun <T> Response<Envelope<T>>.checked(): T? {
    if (isSuccessful) {
        val envelope = body() ?: throw AccountError("INVALID_RESPONSE")
        if (envelope.code != "OK") throw AccountError(envelope.code ?: "INVALID_RESPONSE")
        return envelope.data
    }
    val errorCode = errorBody()?.use {
        try {
            gson.fromJson(it.charStream(), Envelope::class.java)?.code
        } catch (_: JsonParseException) {
            null
        }
    }
    val fallback = when (code()) {
        401 -> "UNAUTHENTICATED"
        413 -> "VIDEO_TOO_LARGE"
        415, 422 -> "INVALID_VIDEO"
        429 -> "RATE_LIMITED"
        in 500..599 -> "DEPENDENCY_UNAVAILABLE"
        else -> "INVALID_RESPONSE"
    }
    throw AccountError(errorCode ?: fallback, headers()["Retry-After"]?.toIntOrNull())
}
