package com.touchvideo.app.video

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.google.gson.JsonParseException
import com.touchvideo.app.account.AccountError
import com.touchvideo.app.account.User
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.delay
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import java.io.File
import java.io.IOException
import java.io.InputStream
import java.security.GeneralSecurityException
import java.security.ProviderException

internal enum class UploadStep { READING, CHECKING, PREPARING, SENDING, CONFIRMING, LISTING, PLAYBACK, REPROCESSING, SUBMITTING }

internal data class UploadState(
    val owner: User? = null,
    val draft: Draft? = null,
    val preview: File? = null,
    val description: String = "",
    val step: UploadStep? = null,
    val percent: Int = 0,
    val task: Upload? = null,
    val playback: Playback? = null,
    val reviewItemId: String? = null,
    val revision: Int = 0,
    val items: List<Upload> = emptyList(),
    val cursor: String? = null,
    val error: String? = null,
    val notice: String? = null,
    val cooldown: Int = 0,
) {
    val busy get() = step != null
    val transferring get() = step == UploadStep.SENDING || step == UploadStep.CONFIRMING
    val schoolChanged get() = draft != null && draft.params.school != owner?.school?.id
}

internal class UploadViewModel(private val repo: UploadRepository) : ViewModel() {
    private val current = MutableStateFlow(UploadState())
    val state = current.asStateFlow()
    private var ui: UploadState
        get() = current.value
        set(value) { current.value = value }
    private var work: Job? = null
    private var timer: Job? = null

    fun open(user: User) {
        if (ui.owner == user) return
        leave()
        ui = UploadState(owner = user)
        run(UploadStep.CHECKING) {
            val draft = repo.drafts.restore(user.id)
            if (draft != null) display(draft)
            refresh()
        }
    }

    fun leave() {
        work?.cancel()
        timer?.cancel()
        ui = UploadState()
    }

    private fun display(draft: Draft) {
        val file = repo.drafts.video(requireNotNull(ui.owner).id, draft)
        ui = ui.copy(
            draft = draft, preview = file.takeIf { it.length() == draft.params.size },
            description = draft.params.description, task = null, percent = 0,
        )
    }

    fun pick(open: () -> InputStream?) {
        val user = ui.owner ?: return
        val school = user.school ?: return
        if (ui.task?.waiting == true) return
        run(UploadStep.READING) {
            display(repo.drafts.pick(user.id, school.id, ui.draft, open))
            if (ui.draft?.submitted == true) refresh()
        }
    }

    fun describe(text: String) {
        if (!ui.busy && ui.draft?.submitted == false && text.codePointCount(0, text.length) <= 100) {
            ui = ui.copy(description = text)
        }
    }

    fun discard() = run(UploadStep.READING) {
        repo.drafts.remove(requireNotNull(ui.owner).id)
        ui = ui.copy(draft = null, preview = null, description = "", task = null, percent = 0)
    }

    fun reload() = run(UploadStep.CHECKING) { refresh() }

    fun more() {
        val cursor = ui.cursor ?: return
        run(UploadStep.LISTING) {
            val next = repo.list(cursor)
            ui = ui.copy(items = (ui.items + next.items).distinctBy { it.id }, cursor = next.cursor)
        }
    }

    private suspend fun refresh() {
        val draft = ui.draft
        if (draft?.submitted == true && (!ui.schoolChanged || draft.taskId != null)) {
            updateTask(repo.status(requireNotNull(ui.owner).id, draft))
        }
        val first = repo.list(null)
        ui = ui.copy(items = first.items, cursor = first.cursor, revision = ui.revision + 1)
    }

    fun submitReview(item: Upload) {
        if (!item.canSubmit || item !in ui.items || item.school != ui.owner?.school?.id) return
        run(UploadStep.SUBMITTING) {
            ui = ui.copy(reviewItemId = item.id)
            val updated = repo.submitReview(item)
            ui = ui.copy(items = ui.items.map { if (it.id == updated.id) updated else it })
        }
    }

    fun retryProcessing(item: Upload) {
        if (!item.canReprocess || item !in ui.items) return
        run(UploadStep.REPROCESSING) {
            val updated = repo.retryProcessing(item)
            ui = ui.copy(items = ui.items.map { if (it.id == updated.id) updated else it })
        }
    }

    suspend fun cover(item: Upload): ByteArray? {
        val owner = ui.owner ?: return null
        if (!item.canPlay || item !in ui.items) return null
        return try {
            repo.cover(item)
        } catch (e: AccountError) {
            if (e.code == "UNAUTHENTICATED" && ui.owner == owner) ui = ui.copy(error = e.code)
            null
        } catch (_: IOException) {
            null
        } catch (_: GeneralSecurityException) {
            null
        } catch (_: ProviderException) {
            null
        }
    }

    fun play(item: Upload) {
        if (!item.canPlay || item !in ui.items) return
        run(UploadStep.PLAYBACK) {
            val playback = repo.playback(item)
            ui = ui.copy(playback = playback)
        }
    }

    fun closePlayer() {
        if (ui.step == UploadStep.PLAYBACK) {
            work?.cancel()
            ui = ui.copy(step = null)
        }
        if (ui.playback != null) ui = ui.copy(playback = null)
    }

    fun submit() {
        val user = ui.owner ?: return
        val draft = ui.draft ?: return
        val file = ui.preview ?: return
        if (ui.schoolChanged || ui.cooldown > 0 || ui.task?.canSend == false) return
        run(UploadStep.PREPARING) {
            val saved = draft.copy(params = draft.params.copy(description = ui.description), submitted = true)
            if (!draft.submitted) {
                repo.drafts.save(user.id, saved)
                ui = ui.copy(draft = saved)
            }
            val task = repo.status(user.id, saved)
            updateTask(task)
            if (!task.canSend) return@run
            ui = ui.copy(step = UploadStep.SENDING, percent = 0)
            val job = currentCoroutineContext()[Job]
            val result = repo.send(task, file) { percent ->
                viewModelScope.launch {
                    if (job?.isActive == true && ui.transferring) {
                        val step = if (percent == 100) UploadStep.CONFIRMING else UploadStep.SENDING
                        ui = ui.copy(percent = percent, step = step)
                    }
                }
            }
            updateTask(result)
        }
    }

    private suspend fun updateTask(task: Upload) {
        ui = ui.copy(
            draft = ui.draft?.copy(taskId = task.id), task = task,
            items = listOf(task) + ui.items.filterNot { it.id == task.id },
        )
        if (task.complete || task.status == "rejected") {
            repo.drafts.remove(requireNotNull(ui.owner).id)
            ui = ui.copy(
                draft = null, preview = null, task = null, description = "", percent = 0,
                notice = if (task.complete) "上传成功，可在「我的上传」查看进度" else null,
                error = if (!task.complete) task.errorCode ?: "INVALID_VIDEO" else null,
            )
        }
    }

    fun cancelTransfer() {
        if (!ui.transferring && ui.step != UploadStep.PREPARING) return
        work?.cancel()
        ui = ui.copy(step = null, percent = 0)
        run(UploadStep.CHECKING) {
            ui = ui.copy(notice = "已停止发送，正在查询结果")
            refresh()
            if (ui.draft != null) ui = ui.copy(notice = "已停止发送，请以服务端状态为准")
        }
    }

    private fun run(step: UploadStep, block: suspend () -> Unit) {
        if (ui.busy || ui.owner == null) return
        ui = ui.copy(step = step, error = null, notice = null, reviewItemId = null)
        work = viewModelScope.launch {
            try {
                block()
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                currentCoroutineContext().ensureActive()
                val code = when (e) {
                    is AccountError -> e.code
                    is IOException -> "NETWORK"
                    is JsonParseException -> "INVALID_RESPONSE"
                    is GeneralSecurityException, is ProviderException -> "KEY_UNAVAILABLE"
                    else -> throw e
                }
                if (code == "UPLOAD_BUSY" || code == "RATE_LIMITED") {
                    cooldown((e as? AccountError)?.retryAfter ?: 5)
                }
                ui = ui.copy(error = code, notice = null)
                if (ui.transferring && code in setOf("NETWORK", "DEPENDENCY_UNAVAILABLE", "INVALID_RESPONSE",
                        "VERIFY_TIMEOUT", "STORAGE_UNAVAILABLE", "CONTENT_MISMATCH", "INVALID_VIDEO",
                        "VIDEO_TOO_LARGE", "UPLOAD_INTERRUPTED")
                ) {
                    ui = ui.copy(step = UploadStep.CHECKING)
                    try {
                        refresh()
                    } catch (retry: AccountError) {
                        if (retry.code == "UNAUTHENTICATED") ui = ui.copy(error = retry.code)
                    } catch (_: IOException) {
                        // Preserve the original error and the draft until the next foreground refresh.
                    } catch (_: JsonParseException) {
                        ui = ui.copy(error = "INVALID_RESPONSE")
                    }
                }
            } finally {
                if (currentCoroutineContext()[Job]?.isActive == true) ui = ui.copy(step = null)
            }
        }
    }

    private fun cooldown(seconds: Int) {
        timer?.cancel()
        timer = viewModelScope.launch {
            for (left in seconds.coerceIn(1, 3600) downTo 1) {
                ui = ui.copy(cooldown = left)
                delay(1000)
            }
            ui = ui.copy(cooldown = 0)
        }
    }
}
