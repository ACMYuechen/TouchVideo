package com.touchvideo.app.account

import com.google.gson.JsonParser
import com.touchvideo.app.session.SessionStore
import kotlinx.coroutines.runBlocking
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertThrows
import org.junit.Test
import java.io.IOException
import java.util.concurrent.TimeUnit

internal class MemorySession(var token: String? = null) : SessionStore {
    override suspend fun read() = token
    override suspend fun save(token: String) { this.token = token }
    override suspend fun clear() { token = null }
}

class AccountRepositoryTest {
    private val server = MockWebServer()
    private val store = MemorySession()
    private val repo = AccountRepository(createAccountApi(server.url("/api/v1/").toString()), store)
    private val user = """{"id":"12","email":"A@example.org","has_password":true}"""
    private val login = """{"token":"session-1","expires_at":2200000000,"user":$user}"""

    @After
    fun close() = server.shutdown()

    private fun respond(data: String = "null", code: String = "OK", status: Int = 200) {
        server.enqueue(
            MockResponse().setResponseCode(status)
                .setBody("""{"code":"$code","data":$data,"message":"fixture","request_id":"test"}""")
        )
    }

    private fun expect(method: String, path: String, body: String? = null, authenticated: Boolean = false) {
        val request = requireNotNull(server.takeRequest(2, TimeUnit.SECONDS))
        assertEquals(method, request.method)
        assertEquals("/api/v1/$path", request.path)
        assertEquals(if (authenticated) "Bearer session-1" else null, request.getHeader("Authorization"))
        if (body != null) {
            assertEquals(JsonParser.parseString(body), JsonParser.parseString(request.body.readUtf8()))
        }
    }

    @Test
    fun schoolsUseTheSessionAndOnlySendTheChosenId() = runBlocking {
        store.token = "session-1"
        val school = """{"id":"demo-lake","name":"青湖大学"}"""
        val selected = user.dropLast(1) + ""","school":$school,"school_unavailable":false}"""
        respond("[$school]")
        val option = repo.schools().single()
        assertEquals(School("demo-lake", "青湖大学"), option)
        expect("GET", "schools", authenticated = true)
        respond(selected)
        assertEquals(option, repo.selectSchool(option.id).school)
        expect("PUT", "users/me/school", """{"school_id":"demo-lake"}""", true)
        respond(selected)
        assertEquals(option, repo.restore()?.school)
        expect("GET", "users/me", authenticated = true)
    }

    @Test
    fun invalidSchoolAndMismatchedSaveCannotBeReportedAsSuccess() {
        store.token = "session-1"
        respond("""[{"id":"x"}]""")
        assertThrows(AccountError::class.java) { runBlocking { repo.schools() } }
        respond(user)
        assertThrows(AccountError::class.java) { runBlocking { repo.selectSchool("x") } }
        assertEquals("session-1", store.token)
    }

    @Test
    fun loginSetPasswordRestoreLogoutAndReset() = runBlocking {
        respond()
        repo.sendCode("A@example.org", "login")
        expect("POST", "auth/email-codes", """{"purpose":"login","email":"A@example.org"}""")

        respond(login)
        val account = repo.loginByCode("A@example.org", "012345")
        expect("POST", "auth/login/code", """{"email":"A@example.org","code":"012345"}""")
        assertEquals("session-1", store.token)
        assertEquals(User("12", "A@example.org", true), account)

        respond()
        repo.sendCode("A@example.org", "set_password")
        expect("POST", "auth/email-codes", """{"purpose":"set_password"}""", true)
        respond()
        repo.setPassword("012345", "a long password")
        expect("PUT", "users/me/password", """{"code":"012345","new_password":"a long password"}""", true)
        assertNull(store.token)

        respond(login)
        assertEquals(account, repo.loginByPassword("A@example.org", "a long password"))
        expect("POST", "auth/login/password", """{"email":"A@example.org","password":"a long password"}""")
        respond(user)
        assertEquals(account, repo.restore())
        expect("GET", "users/me", authenticated = true)
        respond()
        repo.logout()
        expect("POST", "auth/logout", authenticated = true)
        assertNull(repo.restore())

        respond()
        repo.sendCode("A@example.org", "reset_password")
        expect("POST", "auth/email-codes", """{"purpose":"reset_password","email":"A@example.org"}""")
        respond()
        repo.resetPassword("A@example.org", "000001", "a new long password")
        expect("POST", "auth/password/reset", """{"email":"A@example.org","code":"000001","new_password":"a new long password"}""")
    }

    @Test
    fun reportsBusinessCodeForFailureAndRejectsMissingLoginData() {
        respond(code = "AUTH_FAILED", status = 401)
        respond(code = "UNAUTHENTICATED", status = 401)
        respond(code = "RATE_LIMITED", status = 429)
        respond(code = "EMAIL_SEND_FAILED", status = 503)
        respond()
        for (expected in listOf("AUTH_FAILED", "UNAUTHENTICATED", "RATE_LIMITED", "EMAIL_SEND_FAILED", "INVALID_RESPONSE")) {
            val error = assertThrows(AccountError::class.java) {
                runBlocking { repo.loginByCode("A@example.org", "012345") }
            }
            assertEquals(expected, error.code)
            assertNull(store.token)
        }
    }

    @Test
    fun offlineRestorePreservesSession() {
        store.token = "session-1"
        server.shutdown()
        assertThrows(IOException::class.java) { runBlocking { repo.restore() } }
        assertEquals("session-1", store.token)
    }
}
