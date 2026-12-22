package com.touchvideo.app.account

import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Assert.*
import org.junit.Before
import org.junit.Test
import retrofit2.Response
import java.io.IOException

@OptIn(ExperimentalCoroutinesApi::class)
class AccountViewModelTest {
    private val user = User("7", "Student@example.org", false)
    private val store = MemorySession()
    private val dispatcher = UnconfinedTestDispatcher()
    private var failure: Exception? = null
    private val sent = mutableListOf<SendCode>()
    private val login = CompletableDeferred<Login>()
    private val lake = School("demo-lake", "青湖大学")
    private val bay = School("demo-bay", "云湾学院")
    private var currentUser = user
    private var options = listOf(lake, bay)
    private val saves = mutableListOf<String>()
    private val saveResponse = CompletableDeferred<User>()

    private val api = object : AccountApi {
        override suspend fun sendCode(body: SendCode, bearer: String?): Response<Envelope<Unit>> {
            failure?.let { throw it }
            sent += body
            return ok(Unit)
        }

        override suspend fun me(bearer: String): Response<Envelope<User>> {
            failure?.let { throw it }
            return ok(currentUser)
        }

        override suspend fun schools(bearer: String) = ok(options)

        override suspend fun selectSchool(body: SchoolChoice, bearer: String): Response<Envelope<User>> {
            saves += body.schoolId
            failure?.let { throw it }
            currentUser = saveResponse.await()
            return ok(currentUser)
        }

        override suspend fun loginByCode(body: CodeLogin): Response<Envelope<Login>> {
            failure?.let { throw it }
            return ok(login.await())
        }

        override suspend fun loginByPassword(body: PasswordLogin): Response<Envelope<Login>> {
            failure?.let { throw it }
            return ok(Login("second", user.copy(hasPassword = true)))
        }

        override suspend fun resetPassword(body: PasswordChange) = ok(Unit)
        override suspend fun setPassword(body: PasswordChange, bearer: String) = ok(Unit)
        override suspend fun logout(bearer: String): Response<Envelope<Unit>> {
            failure?.let { throw it }
            return ok(Unit)
        }

        private fun <T> ok(data: T) = Response.success(Envelope("OK", data))
    }

    @Before
    fun setup() = Dispatchers.setMain(dispatcher)

    @After
    fun teardown() = Dispatchers.resetMain()

    private fun model() = AccountViewModel(AccountRepository(api, store)) { dispatcher.scheduler.currentTime }

    @Test
    fun selectionIsOptionalAndOnlyConfirmedOnceThenRestored() = runTest(dispatcher) {
        store.token = "saved"
        val vm = model()
        vm.navigate(Page.SCHOOL)
        vm.chooseSchool(lake.id)
        vm.navigate(Page.ACCOUNT)
        assertNull(vm.state.value.selectedSchool)
        assertTrue(saves.isEmpty())
        vm.navigate(Page.SCHOOL)
        vm.chooseSchool("unknown")
        vm.confirmSchool()
        assertTrue(saves.isEmpty())
        vm.chooseSchool(bay.id)
        vm.confirmSchool()
        vm.confirmSchool()
        vm.chooseSchool(lake.id)
        assertEquals(listOf(bay.id), saves)
        assertNull(vm.state.value.user?.school)
        saveResponse.complete(user.copy(school = bay))
        runCurrent()
        assertEquals(Page.ACCOUNT, vm.state.value.page)
        assertEquals(bay, model().state.value.user?.school)
        vm.navigate(Page.SCHOOL)
        assertNull(vm.state.value.schools)
        vm.navigate(Page.ACCOUNT)
        vm.logout()
        assertNull(vm.state.value.user)
        assertNull(vm.state.value.selectedSchool)
    }

    @Test
    fun unavailableSchoolEmptyListAndFailedSaveCanRecover() = runTest(dispatcher) {
        store.token = "saved"
        currentUser = user.copy(schoolUnavailable = true)
        options = emptyList()
        val vm = model()
        vm.navigate(Page.SCHOOL)
        assertTrue(vm.state.value.schools!!.isEmpty())
        assertTrue(vm.state.value.user!!.schoolUnavailable)
        options = listOf(bay)
        vm.loadSchools()
        vm.chooseSchool(bay.id)
        failure = IOException()
        vm.confirmSchool()
        assertNotNull(vm.state.value.error)
        assertNull(vm.state.value.user?.school)
        assertEquals(bay, vm.state.value.selectedSchool)
        failure = AccountError("SCHOOL_UNAVAILABLE")
        vm.confirmSchool()
        assertNull(vm.state.value.selectedSchool)
        assertNull(vm.state.value.schools)
        assertEquals("saved", store.token)
        failure = null
        options = listOf(lake)
        vm.loadSchools()
        vm.chooseSchool(lake.id)
        saveResponse.complete(user.copy(school = lake))
        vm.confirmSchool()
        assertEquals(lake, vm.state.value.user?.school)
        assertFalse(vm.state.value.user!!.schoolUnavailable)
    }

    @Test
    fun concurrentChoiceIsRefreshedAndSessionExpiryClearsSelection() = runTest(dispatcher) {
        store.token = "saved"
        val vm = model()
        vm.navigate(Page.SCHOOL)
        vm.chooseSchool(lake.id)
        failure = AccountError("SCHOOL_LOCKED")
        vm.confirmSchool()
        assertNull(vm.state.value.selectedSchool)
        failure = null
        currentUser = user.copy(school = bay)
        vm.loadSchools()
        assertEquals(bay, vm.state.value.user?.school)
        currentUser = user.copy(schoolUnavailable = true)
        vm.loadSchools()
        vm.chooseSchool(lake.id)
        failure = AccountError("UNAUTHENTICATED")
        vm.confirmSchool()
        assertEquals(Page.CODE, vm.state.value.page)
        assertNull(vm.state.value.schools)
        assertNull(vm.state.value.user)
        assertNull(store.token)
    }

    @Test
    fun codeLoginPreventsDoubleSubmitAndPasswordUpdateRequiresNewLogin() = runTest(dispatcher) {
        val vm = model()
        assertEquals(Page.CODE, vm.state.value.page)
        vm.changeEmail(" Student@EXAMPLE.ORG ")
        vm.sendCode()
        assertEquals("Student@example.org", sent.single().email)
        vm.submit("012345", "")
        assertEquals(Operation.SUBMIT, vm.state.value.pending)
        vm.sendCode()
        vm.navigate(Page.PASSWORD)
        assertEquals(1, sent.size)
        assertEquals(Page.CODE, vm.state.value.page)
        login.complete(Login("first", user))
        runCurrent()
        assertEquals(Page.ACCOUNT, vm.state.value.page)
        assertEquals(user, vm.state.value.user)

        vm.navigate(Page.SET)
        vm.sendCode()
        assertEquals(1, sent.size)
        advanceTimeBy(60_001)
        vm.sendCode()
        assertEquals("set_password", sent.last().purpose)
        assertNull(sent.last().email)
        vm.submit("000000", "too short")
        assertNotNull(vm.state.value.error)
        assertEquals("first", store.token)
        vm.submit("000000", "a new passphrase")
        assertNull(store.token)
        assertEquals(Page.PASSWORD, vm.state.value.page)
        vm.submit("", "a new passphrase")
        assertTrue(vm.state.value.user!!.hasPassword)
        vm.logout()
        assertEquals(Page.CODE, vm.state.value.page)
        assertNull(store.token)
    }

    @Test
    fun cooldownFollowsAddressAcrossPagesAndPreservesLocalCase() = runTest(dispatcher) {
        val vm = model()
        vm.changeEmail(user.email)
        vm.sendCode()
        vm.navigate(Page.PASSWORD)
        vm.navigate(Page.RESET)
        assertEquals(user.email, vm.state.value.email)
        vm.sendCode()
        assertEquals(1, sent.size)
        vm.changeEmail("student@example.org")
        assertEquals(0, vm.state.value.cooldown)
        vm.changeEmail("Student@EXAMPLE.ORG")
        assertEquals(60, vm.state.value.cooldown)
        advanceTimeBy(60_001)
        vm.sendCode()
        assertEquals("reset_password", sent.last().purpose)
        vm.submit("012345", "a new passphrase")
        assertEquals(Page.PASSWORD, vm.state.value.page)
        assertNull(store.token)
    }

    @Test
    fun restoreRetriesWithoutDiscardingTokenAndExpiredSessionIsCleared() = runTest(dispatcher) {
        store.token = "saved"
        failure = IOException()
        val vm = model()
        assertEquals(Page.RESTORE, vm.state.value.page)
        assertNotNull(vm.state.value.error)
        assertEquals("saved", store.token)
        failure = null
        vm.restore()
        assertEquals(Page.ACCOUNT, vm.state.value.page)
        failure = AccountError("DEPENDENCY_UNAVAILABLE")
        vm.logout()
        assertEquals(Page.ACCOUNT, vm.state.value.page)
        assertEquals("saved", store.token)
        failure = AccountError("UNAUTHENTICATED")
        assertEquals(Page.CODE, model().state.value.page)
        assertNull(store.token)
    }

    @Test
    fun failedRequestsShowSpecificMessagesWithoutOpeningAccount() = runTest(dispatcher) {
        val vm = model()
        vm.changeEmail(user.email)
        failure = AccountError("EMAIL_SEND_FAILED")
        vm.sendCode()
        assertTrue(vm.state.value.error!!.contains("邮件"))
        assertEquals(0, vm.state.value.cooldown)
        failure = AccountError("CODE_INVALID")
        vm.submit("012345", "")
        assertTrue(vm.state.value.error!!.contains("验证码"))
        vm.navigate(Page.PASSWORD)
        failure = AccountError("AUTH_FAILED")
        vm.submit("", "wrong")
        assertTrue(vm.state.value.error!!.contains("密码"))
        failure = AccountError("RATE_LIMITED")
        vm.submit("", "wrong")
        assertTrue(vm.state.value.error!!.contains("频繁"))
        assertEquals(Page.PASSWORD, vm.state.value.page)
        assertNull(store.token)
    }
}
