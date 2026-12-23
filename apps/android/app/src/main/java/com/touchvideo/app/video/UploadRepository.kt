package com.touchvideo.app.video

import com.touchvideo.app.account.AccountError
import com.touchvideo.app.account.checked
import com.touchvideo.app.session.SessionStore
import java.io.File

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

    private fun Upload?.valid(expected: String? = null): Upload {
        if (this == null || id.isNullOrEmpty() || (expected != null && id != expected) ||
            status.isNullOrEmpty() || size !in 1..MAX_VIDEO_BYTES || school.isNullOrEmpty() ||
            (status == "completed" && !complete)
        ) throw AccountError("INVALID_RESPONSE")
        return this
    }
}
