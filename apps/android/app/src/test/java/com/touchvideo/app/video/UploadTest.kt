package com.touchvideo.app.video

import com.touchvideo.app.account.AccountError
import com.touchvideo.app.account.MemorySession
import com.touchvideo.app.account.School
import com.touchvideo.app.account.User
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.setMain
import kotlinx.coroutines.withTimeout
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.SocketPolicy
import org.junit.After
import org.junit.Assert.*
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.IOException
import java.io.InputStream
import java.util.concurrent.TimeUnit

@OptIn(ExperimentalCoroutinesApi::class)
class UploadTest {
    @get:Rule val folder = TemporaryFolder()
    private val server = MockWebServer()
    private val owner = User("7", "test@example.org", false, School("lake", "青湖"))
    private val store by lazy { DraftStore(folder.root) {} }
    private val repo by lazy {
        UploadRepository(createUploadApi(server.url("/api/v1/").toString()), MemorySession("test"), store)
    }
    private val pending = """{"id":"1","school_id":"lake","status":"pending","size_bytes":3,"retryable":true,"description":""}"""
    private val completed = """{"id":"1","school_id":"lake","status":"completed","size_bytes":3,"video_id":"8","description":""}"""
    private val ready = completed.dropLast(1) + ""","video_status":"pending_review"}"""
    private val list = """{"items":[]}"""

    @Before fun setup() = Dispatchers.setMain(Dispatchers.Unconfined)

    @After fun close() {
        Dispatchers.resetMain()
        server.shutdown()
    }

    private fun reply(data: String) = server.enqueue(MockResponse().setBody("""{"code":"OK","data":$data}"""))

    private suspend fun pick(previous: Draft? = null, text: String = "abc") =
        store.pick("7", "lake", previous) { text.byteInputStream() }

    private suspend fun UploadViewModel.idle() = withTimeout(5000) { state.first { it.owner != null && !it.busy } }

    @Test fun privateVideoRequiresExplicitSubmissionAndMatchingSchool() = runBlocking {
        val privateItem = ready.replace("pending_review", "private")
        val vm = UploadViewModel(repo)
        reply("""{"items":[$privateItem]}""")
        vm.open(owner.copy(school = School("bay", "蓝湾")))
        vm.submitReview(vm.idle().items.single())
        assertEquals(1, server.requestCount)

        reply("""{"items":[$privateItem]}""")
        vm.open(owner)
        val item = vm.idle().items.single()
        assertTrue(item.canPlay && item.canSubmit)
        reply(ready)
        vm.submitReview(item)
        vm.submitReview(item)
        val submitted = vm.idle().items.single()
        assertTrue(submitted.canPlay && !submitted.canSubmit)
        vm.submitReview(item)
        vm.submitReview(submitted)
        assertEquals(3, server.requestCount)
        repeat(2) { assertEquals("GET", server.takeRequest().method) }
        val request = server.takeRequest()
        assertEquals("POST", request.method)
        assertEquals("/api/v1/videos/8/submit", request.path)
        assertEquals("Bearer test", request.getHeader("Authorization"))
        assertEquals(0L, request.bodySize)
    }

    @Test fun refreshShowsReasonAndDisablesTakenDownMedia() = runBlocking {
        val vm = UploadViewModel(repo)
        fun review(status: String, reason: String) {
            val item = ready.replace("pending_review", status).dropLast(1) + ""","review_reason":"$reason"}"""
            reply("""{"items":[$item]}""")
        }
        review("review_rejected", "描述不符")
        vm.open(owner)
        val rejected = vm.idle().items.single()
        assertEquals("描述不符", rejected.reviewReason)
        assertTrue(rejected.canPlay && !rejected.canSubmit && !rejected.canReprocess)
        review("published", "")
        vm.reload()
        val published = vm.idle().items.single()
        assertTrue(published.canPlay && !published.canSubmit)
        review("taken_down", "已撤回")
        vm.reload()
        val removed = vm.idle().items.single()
        assertEquals("已撤回", removed.reviewReason)
        assertFalse(removed.canPlay || removed.canSubmit || removed.canReprocess)
        vm.play(removed)
        vm.play(published)
        assertNull(vm.cover(removed))
        assertNull(vm.idle().playback)
        assertEquals(3, server.requestCount)
    }

    @Test fun reprocessOnlyFailedVideoWithoutResendingDraft() = runBlocking {
        val failed = completed.dropLast(1) +
            ""","video_status":"processing_failed","processing_error":"TRANSCODE_FAILED","processing_retryable":true}"""
        reply("""{"items":[$failed]}""")
        val vm = UploadViewModel(repo)
        vm.open(owner)
        val item = vm.idle().items.single()
        assertTrue(item.complete && item.canReprocess)
        assertFalse(item.canSend || item.canPlay)
        assertEquals("TRANSCODE_FAILED", item.processingError)
        vm.play(item)
        assertNull(vm.cover(item))
        reply(completed.dropLast(1) + ""","video_status":"pending_processing"}""")
        vm.retryProcessing(item)
        vm.retryProcessing(item)
        val pendingVideo = vm.idle().items.single()
        assertEquals("pending_processing", pendingVideo.videoStatus)
        assertFalse(pendingVideo.canReprocess || pendingVideo.canPlay)
        assertNull(pendingVideo.processingError)
        assertEquals(2, server.requestCount)
        assertEquals("GET", server.takeRequest().method)
        val request = server.takeRequest()
        assertEquals("POST", request.method)
        assertEquals("/api/v1/videos/8/retry", request.path)
        assertEquals("Bearer test", request.getHeader("Authorization"))
    }

    @Test fun previewUsesAuthenticatedRequestsAndClearsOnAccountChange() = runBlocking {
        reply("""{"items":[$ready]}""")
        val vm = UploadViewModel(repo)
        vm.open(owner)
        val item = vm.idle().items.single()
        assertTrue(item.canPlay)
        assertNull(vm.state.value.preview)
        server.enqueue(MockResponse().setHeader("Content-Type", "image/jpeg").setBody("jpg"))
        assertArrayEquals("jpg".toByteArray(), vm.cover(item))
        server.enqueue(MockResponse().setHeader("Content-Type", "video/mp4"))
        vm.play(item)
        val playback = requireNotNull(vm.idle().playback)
        assertEquals(server.url("/api/v1/videos/8/playback").toString(), playback.url)
        assertEquals("Bearer test", playback.authorization)
        val calls = List(3) { requireNotNull(server.takeRequest(1, TimeUnit.SECONDS)) }
        assertEquals(listOf("GET", "GET", "HEAD"), calls.map { it.method })
        assertEquals("/api/v1/videos/8/cover", calls[1].path)
        assertEquals("/api/v1/videos/8/playback", calls[2].path)
        calls.forEach { assertEquals("Bearer test", it.getHeader("Authorization")) }
        reply(list)
        vm.open(owner.copy(id = "9"))
        val next = vm.idle()
        assertNull(next.playback)
        assertTrue(next.items.isEmpty())
        vm.play(item)
        assertNull(vm.cover(item))
        assertEquals(4, server.requestCount)
    }

    @Test fun previewClosesOnStopAndRejectsExpiredSession() = runBlocking {
        reply("""{"items":[$ready]}""")
        val vm = UploadViewModel(repo)
        vm.open(owner)
        val item = vm.idle().items.single()
        server.enqueue(MockResponse().setHeader("Content-Type", "video/mp4"))
        vm.play(item)
        assertNotNull(vm.idle().playback)
        vm.closePlayer()
        assertNull(vm.state.value.playback)
        server.enqueue(MockResponse().setResponseCode(401))
        vm.play(item)
        val state = vm.idle()
        assertEquals("UNAUTHENTICATED", state.error)
        assertNull(state.playback)
    }

    @Test fun draftSurvivesMissingFileAndIsIsolatedByOwner() = runBlocking {
        val draft = pick().copy(submitted = true, taskId = "1")
        store.save("7", draft)
        assertNull(store.restore("2"))
        assertTrue(store.video("7", draft).delete())
        assertEquals(draft, store.restore("7"))
        assertEquals(draft, pick(draft))
        val changed = pick(draft, "def")
        assertNotEquals(draft.params.key, changed.params.key)
        assertFalse(changed.submitted)
        assertFalse(store.video("7", draft).exists())
        assertTrue(folder.root.resolve("7/draft.json").setLastModified(1))
        assertNull(store.restore("7"))
        assertFalse(store.video("7", changed).exists())
    }

    @Test fun copyFailuresDoNotReplaceThePreviousDraft() = runBlocking {
        val draft = pick()
        for (cause in listOf(SecurityException(), IOException())) {
            try {
                store.pick("7", "lake", draft) {
                    object : InputStream() {
                        override fun read(): Int = throw cause
                    }
                }
                fail("copy succeeded")
            } catch (e: AccountError) {
                assertEquals(if (cause is IOException) "LOCAL_STORAGE" else "FILE_ACCESS", e.code)
            }
            assertEquals(2, folder.root.resolve("7").listFiles()?.size)
            assertEquals(draft, store.restore("7"))
        }
    }

    @Test fun emptyHttpErrorsAndRetryAfter() = runBlocking {
        for ((status, code) in mapOf(401 to "UNAUTHENTICATED", 413 to "VIDEO_TOO_LARGE", 429 to "RATE_LIMITED")) {
            server.enqueue(MockResponse().setResponseCode(status).setHeader("Retry-After", "7"))
            try {
                repo.list(null)
                fail("accepted HTTP $status")
            } catch (e: AccountError) {
                assertEquals(code, e.code)
                assertEquals(7, e.retryAfter)
            }
        }
    }

    @Test fun lostCreateResponseReusesParametersOnReopenWithoutSending() = runBlocking {
        val draft = pick().copy(submitted = true)
        store.save("7", draft)
        server.enqueue(MockResponse().setSocketPolicy(SocketPolicy.DISCONNECT_AFTER_REQUEST))
        try {
            repo.status("7", draft)
            fail("expected disconnect")
        } catch (_: IOException) {
            assertEquals(draft, store.restore("7"))
        }
        reply(pending)
        reply(list)
        val vm = UploadViewModel(repo)
        vm.open(owner)
        assertEquals("1", vm.idle().draft?.taskId)
        assertEquals(server.takeRequest().body.readUtf8(), server.takeRequest().body.readUtf8())
        assertEquals("GET", server.takeRequest().method)
        assertEquals(3, server.requestCount)
        vm.leave()
        assertNull(vm.state.value.preview)
    }

    @Test fun lostPutResponseIsReconciledAndDoesNotUploadAgain() = runBlocking {
        reply(list)
        val vm = UploadViewModel(repo)
        vm.open(owner)
        vm.idle()
        vm.pick { "abc".byteInputStream() }
        vm.idle()
        reply(pending)
        server.enqueue(MockResponse().setSocketPolicy(SocketPolicy.DISCONNECT_AFTER_REQUEST))
        reply(completed)
        reply("""{"items":[$completed]}""")
        vm.submit()
        vm.submit()
        val result = vm.idle()
        assertTrue(result.items.single().complete)
        assertNull(result.error)
        assertNull(result.draft)
        assertNull(store.restore("7"))
        val calls = List(5) { requireNotNull(server.takeRequest(1, TimeUnit.SECONDS)) }
        assertEquals(listOf("GET", "POST", "PUT", "GET", "GET"), calls.map { it.method })
        val upload = calls[2]
        assertEquals("/api/v1/uploads/1/content", upload.path)
        assertEquals("video/mp4", upload.getHeader("Content-Type"))
        assertEquals("Bearer test", upload.getHeader("Authorization"))
        assertEquals("abc", upload.body.readUtf8())
    }

    @Test fun progressWaitsForServerAndCancelRechecksStatus() = runBlocking {
        reply(list)
        val vm = UploadViewModel(repo)
        vm.open(owner)
        vm.idle()
        vm.pick { "abc".byteInputStream() }
        vm.idle()
        reply(pending)
        server.enqueue(MockResponse().setSocketPolicy(SocketPolicy.NO_RESPONSE))
        reply(completed)
        reply("""{"items":[$completed]}""")
        vm.submit()
        val uploading = withTimeout(5000) { vm.state.first { it.step == UploadStep.CONFIRMING } }
        assertEquals(100, uploading.percent)
        assertFalse(requireNotNull(uploading.task).complete)
        repeat(3) { assertNotNull(server.takeRequest(2, TimeUnit.SECONDS)) }
        vm.cancelTransfer()
        assertTrue(vm.idle().items.single().complete)
        assertNull(store.restore("7"))
    }
}
