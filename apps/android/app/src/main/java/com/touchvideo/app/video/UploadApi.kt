package com.touchvideo.app.video

import com.google.gson.annotations.SerializedName
import com.touchvideo.app.account.API_URL
import com.touchvideo.app.account.AccountError
import com.touchvideo.app.account.Envelope
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.RequestBody
import okhttp3.ResponseBody
import okio.BufferedSink
import retrofit2.Response
import retrofit2.Retrofit
import retrofit2.converter.gson.GsonConverterFactory
import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.HEAD
import retrofit2.http.Header
import retrofit2.http.POST
import retrofit2.http.PUT
import retrofit2.http.Path
import retrofit2.http.Query
import retrofit2.http.Streaming
import java.io.File
import java.io.IOException
import java.util.concurrent.TimeUnit

internal data class UploadParams(
    @SerializedName("client_upload_id") val key: String,
    @SerializedName("school_id") val school: String,
    @SerializedName("size_bytes") val size: Long,
    val sha256: String,
    val description: String,
)

internal data class Upload(
    val id: String,
    val status: String,
    @SerializedName("description") private val text: String?,
    @SerializedName("school_id") val school: String,
    @SerializedName("size_bytes") val size: Long,
    @SerializedName("created_at") val createdAt: Long,
    @SerializedName("error_code") val errorCode: String?,
    @SerializedName("video_id") val videoId: String?,
    val retryable: Boolean,
    @SerializedName("video_status") val videoStatus: String? = null,
    @SerializedName("review_reason") val reviewReason: String? = null,
    @SerializedName("processing_error") val processingError: String? = null,
    @SerializedName("processing_retryable") val processingRetryable: Boolean = false,
) {
    val description get() = text.orEmpty()
    val complete get() = status == "completed" && !videoId.isNullOrBlank()
    val canPlay get() = complete && when (videoStatus) {
        "private", "pending_review", "published", "review_rejected" -> true
        else -> false
    }
    val canSubmit get() = complete && videoStatus == "private"
    val canReprocess get() = complete && videoStatus == "processing_failed" && processingRetryable
    val waiting get() = status == "uploading" || status == "verifying"
    val canSend get() = retryable && (status == "pending" || status == "failed")
}

internal class UploadList(
    @SerializedName("items") private val entries: List<Upload>?,
    @SerializedName("next_cursor") val cursor: String?,
) {
    val items get() = entries ?: throw AccountError("INVALID_RESPONSE")
}

internal interface UploadApi {
    @POST("uploads")
    suspend fun create(
        @Header("Authorization") bearer: String,
        @Body params: UploadParams,
    ): Response<Envelope<Upload>>

    @GET("uploads/{id}")
    suspend fun get(
        @Header("Authorization") bearer: String,
        @Path("id") id: String,
    ): Response<Envelope<Upload>>

    @GET("uploads")
    suspend fun list(
        @Header("Authorization") bearer: String,
        @Query("before") before: String?,
    ): Response<Envelope<UploadList>>

    @POST("videos/{id}/submit")
    suspend fun submitReview(
        @Header("Authorization") bearer: String,
        @Path("id") videoId: String,
    ): Response<Envelope<Upload>>

    @POST("videos/{id}/retry")
    suspend fun retryProcessing(
        @Header("Authorization") bearer: String,
        @Path("id") videoId: String,
    ): Response<Envelope<Upload>>

    @Streaming
    @GET("videos/{id}/cover")
    suspend fun cover(
        @Header("Authorization") bearer: String,
        @Path("id") videoId: String,
    ): Response<ResponseBody>

    @HEAD("videos/{id}/playback")
    suspend fun playback(
        @Header("Authorization") bearer: String,
        @Path("id") videoId: String,
    ): Response<Void>

    @PUT("uploads/{id}/content")
    suspend fun send(
        @Header("Authorization") bearer: String,
        @Path("id") id: String,
        @Body body: RequestBody,
    ): Response<Envelope<Upload>>
}

internal fun createUploadApi(baseUrl: String = API_URL): UploadApi {
    val client = OkHttpClient.Builder()
        .callTimeout(15, TimeUnit.SECONDS)
        .followRedirects(false)
        .retryOnConnectionFailure(false)
        .build()
    val transfer = client.newBuilder()
        .callTimeout(11, TimeUnit.MINUTES)
        .writeTimeout(30, TimeUnit.SECONDS)
        .readTimeout(90, TimeUnit.SECONDS)
        .build()
    return Retrofit.Builder()
        .baseUrl(baseUrl)
        .callFactory { request ->
            val selected = if (request.method == "PUT") transfer else client
            selected.newCall(request)
        }
        .addConverterFactory(GsonConverterFactory.create())
        .build()
        .create(UploadApi::class.java)
}

internal class VideoBody(
    private val file: File,
    private val size: Long,
    private val progress: (Int) -> Unit,
) : RequestBody() {
    override fun contentType() = "video/mp4".toMediaType()
    override fun contentLength() = size
    override fun isOneShot() = true

    override fun writeTo(sink: BufferedSink) {
        val buffer = ByteArray(64 * 1024)
        var sent = 0L
        var last = 0L
        file.inputStream().use { input ->
            while (true) {
                val count = input.read(buffer)
                if (count < 0) break
                sent += count
                if (sent > size) throw IOException("Video changed")
                sink.write(buffer, 0, count)
                val now = System.nanoTime()
                if (sent < size && now - last >= 150_000_000L) {
                    progress((sent * 100 / size).toInt())
                    last = now
                }
            }
        }
        if (sent != size || sent == 0L) throw IOException("Incomplete video")
        sink.flush()
        progress(100)
    }
}
