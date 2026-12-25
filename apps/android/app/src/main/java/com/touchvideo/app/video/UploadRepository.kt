package com.touchvideo.app.video

import com.touchvideo.app.account.AccountError
import com.touchvideo.app.account.checked
import com.touchvideo.app.session.SessionStore
import retrofit2.Response
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.io.File

// Ephemeral player credentials. Never persist these in a draft or a URL.
internal class Playback(val url: String, val authorization: String, val title: String)

internal class UploadRepository(
    private val api: UploadApi,
    private val sessions: SessionStore,
    val drafts: DraftStore,
) {
    private suspend fun bearer() = "Bearer " + (sessions.read() ?: throw AccountError("UNAUTHENTICATED"))

    suspend fun list(cursor: String?): UploadList {
        val page = api.list(bearer(), cursor).checked() ?: throw AccountError("INVALID_RESPONSE")
        page.items.forEach { it.valid() }
        return page
    }

    // A missing create response is recovered by replaying the exact persisted parameters.
    suspend fun status(owner: String, draft: Draft): Upload {
        val id = draft.taskId
        val task = if (id == null) {
            api.create(bearer(), draft.params).checked()
        } else {
            api.get(bearer(), id).checked()
        }.valid(id)
        if (task.school != draft.params.school || task.size != draft.params.size ||
            task.description != draft.params.description
        ) throw AccountError("UPLOAD_CONFLICT")
        if (id == null) drafts.save(owner, draft.copy(taskId = task.id))
        return task
    }

    suspend fun send(task: Upload, file: File, progress: (Int) -> Unit): Upload {
        if (!task.canSend || file.length() != task.size) throw AccountError("FILE_ACCESS")
        return api.send(bearer(), task.id, VideoBody(file, task.size, progress)).checked().valid(task.id)
    }

    suspend fun submitReview(item: Upload): Upload {
        if (!item.canSubmit) throw AccountError("VIDEO_STATE_CHANGED")
        val result = api.submitReview(bearer(), requireNotNull(item.videoId)).checked().valid(item.id)
        if (result.videoId != item.videoId || result.school != item.school ||
            !result.complete || result.videoStatus !in setOf("pending_review", "published", "review_rejected", "taken_down")
        ) throw AccountError("INVALID_RESPONSE")
        return result
    }

    suspend fun retryProcessing(item: Upload): Upload {
        if (!item.canReprocess) throw AccountError("PROCESSING_UNAVAILABLE")
        val result = api.retryProcessing(bearer(), requireNotNull(item.videoId)).checked().valid(item.id)
        if (result.videoId != item.videoId || !result.complete) throw AccountError("INVALID_RESPONSE")
        return result
    }

    suspend fun cover(item: Upload): ByteArray = withContext(Dispatchers.IO) {
        if (!item.canPlay) throw AccountError("PREVIEW_UNAVAILABLE")
        val response = api.cover(bearer(), requireNotNull(item.videoId))
        response.checkMedia()
        val body = response.body() ?: throw AccountError("PREVIEW_UNAVAILABLE")
        body.use {
            if (it.contentType()?.subtype != "jpeg" || it.contentLength() !in 1..1_048_576L) {
                throw AccountError("PREVIEW_UNAVAILABLE")
            }
            it.bytes()
        }
    }

    suspend fun playback(item: Upload): Playback {
        if (!item.canPlay) throw AccountError("PREVIEW_UNAVAILABLE")
        val auth = bearer()
        val response = api.playback(auth, requireNotNull(item.videoId))
        response.checkMedia()
        return Playback(response.raw().request.url.toString(), auth, item.description.ifBlank { "作品预览" })
    }

    private fun Response<*>.checkMedia() {
        if (isSuccessful) return
        errorBody()?.close()
        throw AccountError(if (code() == 401) "UNAUTHENTICATED" else "PREVIEW_UNAVAILABLE")
    }

    private fun Upload?.valid(expected: String? = null): Upload {
        if (this == null || id.isNullOrEmpty() || (expected != null && id != expected) ||
            status.isNullOrEmpty() || size !in 1..MAX_VIDEO_BYTES || school.isNullOrEmpty() ||
            (status == "completed" && !complete)
        ) throw AccountError("INVALID_RESPONSE")
        return this
    }
}
