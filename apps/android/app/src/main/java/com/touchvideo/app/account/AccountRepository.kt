package com.touchvideo.app.account

import com.touchvideo.app.session.SessionStore

internal class AccountRepository(private val api: AccountApi, private val sessions: SessionStore) {
    private suspend fun authorization(): String {
        val token = sessions.read() ?: throw AccountError("UNAUTHENTICATED")
        return "Bearer $token"
    }

    suspend fun restore(): User? {
        val token = sessions.read() ?: return null
        return api.me("Bearer $token").checked().validUser()
    }

    suspend fun schools(): List<School> {
        val schools = api.schools(authorization()).checked() ?: throw AccountError("INVALID_RESPONSE")
        if (schools.any { !it.isValid() } || schools.distinctBy { it.id }.size != schools.size) {
            throw AccountError("INVALID_RESPONSE")
        }
        return schools
    }

    suspend fun selectSchool(schoolId: String): User {
        val user = api.selectSchool(SchoolChoice(schoolId), authorization()).checked().validUser()
        if (user.school?.id != schoolId) throw AccountError("INVALID_RESPONSE")
        return user
    }

    suspend fun sendCode(email: String, purpose: String) {
        // The server resolves the bound mailbox from the session for set_password.
        val authenticated = purpose == "set_password"
        val body = SendCode(purpose, if (authenticated) null else email)
        api.sendCode(body, if (authenticated) authorization() else null).checked()
    }

    suspend fun loginByCode(email: String, code: String) =
        saveLogin(api.loginByCode(CodeLogin(email, code)).checked())

    suspend fun loginByPassword(email: String, password: String) =
        saveLogin(api.loginByPassword(PasswordLogin(email, password)).checked())

    private suspend fun saveLogin(login: Login?): User {
        val user = login?.user.validUser()
        val token = login?.token?.takeIf { it.isNotBlank() } ?: throw AccountError("INVALID_RESPONSE")
        sessions.save(token)
        return user
    }

    suspend fun setPassword(code: String, password: String) {
        api.setPassword(PasswordChange(code, password), authorization()).checked()
        sessions.clear()
    }

    suspend fun resetPassword(email: String, code: String, password: String) {
        api.resetPassword(PasswordChange(code, password, email)).checked()
        sessions.clear()
    }

    suspend fun logout() {
        api.logout(authorization()).checked()
        sessions.clear()
    }

    suspend fun clearSession() = sessions.clear()

    private fun School?.isValid() = this != null && !id.isNullOrBlank() && !name.isNullOrBlank()

    private fun User?.validUser(): User {
        if (this == null || id.isNullOrBlank() || email.isNullOrBlank() ||
            (school != null && (schoolUnavailable || !school.isValid()))
        ) {
            throw AccountError("INVALID_RESPONSE")
        }
        return this
    }
}
