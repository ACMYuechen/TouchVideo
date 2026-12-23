package com.touchvideo.app.video

import android.media.MediaExtractor
import android.media.MediaFormat
import com.google.gson.Gson
import com.google.gson.JsonParseException
import com.touchvideo.app.account.AccountError
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.withContext
import java.io.File
import java.io.FileNotFoundException
import java.io.IOException
import java.io.InputStream
import java.nio.file.Files
import java.nio.file.StandardCopyOption
import java.security.MessageDigest
import java.util.Locale
import java.util.UUID

internal const val MAX_VIDEO_BYTES = 100L * 1024 * 1024
private const val DAY = 86_400_000L

internal data class Draft(
    val params: UploadParams,
    val submitted: Boolean = false,
    val taskId: String? = null,
)

// One private draft per account. The URI grant is only needed during the initial copy.
internal class DraftStore(
    private val root: File,
    private val inspect: (File) -> Unit = ::checkTracks,
) {
    private val gson = Gson()

    private fun folder(owner: String): File {
        require(owner.matches(Regex("[0-9]+")))
        return File(root, owner)
    }

    fun video(owner: String, draft: Draft) = File(folder(owner), "${draft.params.key}.mp4")

    suspend fun restore(owner: String): Draft? = withContext(Dispatchers.IO) {
        val dir = folder(owner)
        val record = File(dir, "draft.json")
        val expired = System.currentTimeMillis() - DAY
        val draft = if (record.isFile && record.lastModified() >= expired) {
            try {
                gson.fromJson(record.readText(), Draft::class.java)?.takeIf {
                    it.params?.key?.matches(Regex("[a-f0-9-]{36}")) == true &&
                        it.params.size in 1..MAX_VIDEO_BYTES && !it.params.school.isNullOrBlank() &&
                        !it.params.sha256.isNullOrBlank() && it.params.description?.length in 0..200
                }
            } catch (_: JsonParseException) {
                null
            }
        } else null
        val keep = draft?.let { video(owner, it) }
        dir.listFiles()?.filter { it != keep && (draft == null || it != record) }?.forEach { it.delete() }
        root.listFiles()?.filter { it != dir && it.lastModified() < expired }?.forEach { it.deleteRecursively() }
        draft
    }

    private fun write(dir: File, draft: Draft) {
        val temp = File(dir, "draft.tmp")
        temp.outputStream().use {
            it.write(gson.toJson(draft).toByteArray())
            it.fd.sync()
        }
        Files.move(temp.toPath(), File(dir, "draft.json").toPath(), StandardCopyOption.ATOMIC_MOVE)
    }

    suspend fun save(owner: String, draft: Draft) = withContext(Dispatchers.IO) {
        write(folder(owner), draft)
    }

    suspend fun remove(owner: String) = withContext(Dispatchers.IO) {
        if (!folder(owner).deleteRecursively()) throw IOException("Cannot remove draft")
    }

    suspend fun pick(owner: String, school: String, previous: Draft?, open: () -> InputStream?): Draft =
        withContext(Dispatchers.IO) {
            val dir = folder(owner)
            if (!dir.isDirectory && !dir.mkdirs()) throw AccountError("LOCAL_STORAGE")
            val key = UUID.randomUUID().toString()
            val tmp = File(dir, "$key.part")
            try {
                val hash = MessageDigest.getInstance("SHA-256")
                var bytes = 0L
                val buffer = ByteArray(64 * 1024)
                val source = open() ?: throw AccountError("FILE_ACCESS")
                source.use { input ->
                    tmp.outputStream().use { out ->
                        while (true) {
                            currentCoroutineContext().ensureActive()
                            val count = input.read(buffer)
                            if (count < 0) break
                            bytes += count
                            if (bytes > MAX_VIDEO_BYTES) throw AccountError("VIDEO_TOO_LARGE")
                            out.write(buffer, 0, count)
                            hash.update(buffer, 0, count)
                        }
                        out.fd.sync()
                    }
                }
                if (bytes == 0L) throw AccountError("INVALID_VIDEO")
                inspect(tmp)
                val sha = hash.digest().joinToString("") { "%02x".format(Locale.ROOT, it) }
                val same = previous?.params?.let { it.school == school && it.sha256 == sha && it.size == bytes } == true
                val next = if (same) requireNotNull(previous)
                else Draft(UploadParams(key, school, bytes, sha, ""))
                currentCoroutineContext().ensureActive()
                val target = video(owner, next)
                Files.move(tmp.toPath(), target.toPath(), StandardCopyOption.ATOMIC_MOVE)
                try {
                    write(dir, next)
                } catch (e: IOException) {
                    if (!same) target.delete()
                    throw e
                }
                if (!same && previous != null) video(owner, previous).delete()
                next
            } catch (_: FileNotFoundException) {
                throw AccountError("FILE_ACCESS")
            } catch (_: SecurityException) {
                throw AccountError("FILE_ACCESS")
            } catch (_: IOException) {
                throw AccountError("LOCAL_STORAGE")
            } finally {
                tmp.delete()
            }
        }
}

private fun checkTracks(file: File) {
    val extractor = MediaExtractor()
    try {
        extractor.setDataSource(file.absolutePath)
        var video = 0
        var audio = 0
        for (i in 0 until extractor.trackCount) {
            val format = extractor.getTrackFormat(i)
            when (format.getString(MediaFormat.KEY_MIME)) {
                MediaFormat.MIMETYPE_VIDEO_AVC -> {
                    video++
                    if (format.containsKey(MediaFormat.KEY_DURATION) &&
                        format.getLong(MediaFormat.KEY_DURATION) !in 1..60_000_000L
                    ) throw AccountError("INVALID_DURATION")
                }
                MediaFormat.MIMETYPE_AUDIO_AAC -> audio++
                else -> throw AccountError("INVALID_VIDEO")
            }
        }
        if (video != 1 || audio > 1) throw AccountError("INVALID_VIDEO")
    } catch (_: IOException) {
        throw AccountError("INVALID_VIDEO")
    } catch (_: RuntimeException) {
        throw AccountError("INVALID_VIDEO")
    } finally {
        extractor.release()
    }
}
