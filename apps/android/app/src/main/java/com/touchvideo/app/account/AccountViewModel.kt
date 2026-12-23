package com.touchvideo.app.account

import android.os.SystemClock
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.google.gson.JsonParseException
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import java.io.IOException

internal enum class Page(val purpose: String? = null) {
    RESTORE, CODE("login"), PASSWORD, ACCOUNT, SCHOOL, UPLOAD, SET("set_password"), RESET("reset_password")
}

internal enum class Operation { SEND, SUBMIT, RESTORE, LOGOUT, LOAD_SCHOOLS, SAVE_SCHOOL }

internal data class AccountState(
    val page: Page = Page.RESTORE,
    val email: String = "",
    val user: User? = null,
    val schools: List<School>? = null,
    val selectedSchool: School? = null,
    val pending: Operation? = null,
    val cooldown: Int = 0,
    val error: String? = null,
    val notice: String? = null,
)

internal class AccountViewModel(
    private val repository: AccountRepository,
    private val now: () -> Long = SystemClock::elapsedRealtime,
) : ViewModel() {
    private val current = MutableStateFlow(AccountState())
    val state = current.asStateFlow()
    private var ui: AccountState
        get() = current.value
        set(value) { current.value = value }

    private val deadlines = mutableMapOf<String, Long>()
    private var timer: Job? = null

    init {
        restore()
    }

    fun restore() = request(Operation.RESTORE) {
        val user = repository.restore()
        if (user == null) showLogin() else showAccount(user)
    }

    fun changeEmail(email: String) {
        if (ui.pending != null || ui.page == Page.SET) return
        ui = ui.copy(email = email, error = null, notice = null)
        refreshCooldown()
    }

    fun clearMessage() {
        ui = ui.copy(error = null, notice = null)
    }

    fun navigate(page: Page) {
        if (ui.pending != null) return
        if (page == Page.SCHOOL) {
            loadSchools()
            return
        }
        if (page == Page.SET || page == Page.ACCOUNT || page == Page.UPLOAD) {
            if (ui.user == null) return
        } else if (ui.user != null || page == Page.RESTORE) return
        ui = ui.copy(page = page, error = null, notice = null, schools = null, selectedSchool = null)
    }

    fun loadSchools() {
        val account = ui.user ?: return
        if (ui.pending != null || (ui.page != Page.ACCOUNT && ui.page != Page.SCHOOL)) return
        ui = ui.copy(page = Page.SCHOOL, schools = null, selectedSchool = null)
        request(Operation.LOAD_SCHOOLS) {
            // Another device may have selected a school or the original school may have closed.
            val current = repository.restore() ?: throw AccountError("UNAUTHENTICATED")
            if (current.id != account.id) throw AccountError("AUTH_STATE_CHANGED")
            ui = ui.copy(user = current)
            if (current.school == null) ui = ui.copy(schools = repository.schools())
        }
    }

    fun chooseSchool(id: String) {
        if (ui.page != Page.SCHOOL || ui.pending != null) return
        val option = ui.schools?.find { it.id == id } ?: return
        ui = ui.copy(selectedSchool = option, error = null)
    }

    fun confirmSchool() {
        val option = ui.selectedSchool ?: return
        if (ui.page != Page.SCHOOL || ui.user?.school != null) return
        request(Operation.SAVE_SCHOOL) {
            val updated = repository.selectSchool(option.id)
            if (updated.id != ui.user?.id) throw AccountError("AUTH_STATE_CHANGED")
            showAccount(updated)
        }
    }

    fun sendCode() {
        val purpose = ui.page.purpose ?: return
        if (ui.pending != null || ui.cooldown > 0) return
        val address = validatedEmail() ?: return
        request(Operation.SEND) {
            repository.sendCode(address, purpose)
            // The server shares the cooldown across all purposes for one address.
            deadlines[address] = now() + 60_000L
            refreshCooldown()
            ui = ui.copy(notice = "验证码已发送，请查看邮箱")
        }
    }

    fun submit(code: String, password: String) {
        if (ui.pending != null) return
        val page = ui.page
        val address = validatedEmail() ?: return
        if (page.purpose != null && (code.length != 6 || code.any { it !in '0'..'9' })) {
            invalid("请输入 6 位数字验证码")
            return
        }
        if (page == Page.PASSWORD && password.isEmpty()) {
            invalid("请输入密码")
            return
        }
        if ((page == Page.RESET || page == Page.SET) && password.codePointCount(0, password.length) !in 15..128) {
            invalid("新密码需要 15 至 128 个字符")
            return
        }
        request(Operation.SUBMIT) {
            when (page) {
                Page.CODE -> showAccount(repository.loginByCode(address, code))
                Page.PASSWORD -> showAccount(repository.loginByPassword(address, password))
                Page.SET, Page.RESET -> {
                    if (page == Page.SET) repository.setPassword(code, password)
                    else repository.resetPassword(address, code, password)
                    showLogin(Page.PASSWORD, address, "密码已更新，请重新登录")
                }
                else -> return@request
            }
        }
    }

    fun sessionExpired() = request(Operation.RESTORE) {
        expireSession()
    }

    private suspend fun expireSession() {
        showLogin()
        invalid("登录状态已失效，请重新登录")
        try {
            repository.clearSession()
        } catch (_: IOException) {
            invalid("无法清除本地会话，请重试")
        }
    }

    fun logout() = request(Operation.LOGOUT) {
        repository.logout()
        showLogin()
    }

    private fun showLogin(page: Page = Page.CODE, address: String = "", notice: String? = null) {
        ui = AccountState(page = page, email = address, notice = notice, pending = ui.pending)
        refreshCooldown()
    }

    private fun showAccount(user: User) {
        ui = AccountState(page = Page.ACCOUNT, email = user.email, user = user, pending = ui.pending)
        refreshCooldown()
    }

    private fun invalid(text: String) {
        ui = ui.copy(error = text, notice = null)
    }

    private fun validatedEmail(): String? {
        val address = normalizedEmail()
        val local = address.substringBefore('@')
        val domain = address.substringAfter('@', "")
        if (local.isEmpty() || domain.indexOf('.') <= 0 || domain.endsWith('.') ||
            '@' in domain || address.any { it.isWhitespace() }
        ) {
            invalid("请输入有效的邮箱地址")
            return null
        }
        return address
    }

    private fun normalizedEmail(): String {
        val address = ui.email.trim()
        return address.substringBefore('@') + "@" + address.substringAfter('@', "").lowercase()
    }

    private fun refreshCooldown() {
        timer?.cancel()
        val time = now()
        deadlines.entries.removeAll { it.value <= time }
        val deadline = deadlines[normalizedEmail()]
        if (deadline == null) {
            ui = ui.copy(cooldown = 0)
            return
        }
        timer = viewModelScope.launch {
            while (true) {
                val remaining = (deadline - now()).coerceAtLeast(0)
                ui = ui.copy(cooldown = ((remaining + 999) / 1000).toInt())
                if (remaining == 0L) break
                delay(minOf(remaining, 1000L))
            }
        }
    }

    private fun request(operation: Operation, block: suspend () -> Unit) {
        if (ui.pending != null) return
        ui = ui.copy(pending = operation, error = null, notice = null)
        viewModelScope.launch {
            try {
                block()
            } catch (e: CancellationException) {
                throw e
            } catch (e: AccountError) {
                if (e.code == "UNAUTHENTICATED" || e.code == "AUTH_STATE_CHANGED") {
                    expireSession()
                } else {
                    if (e.code == "SCHOOL_UNAVAILABLE" || e.code == "SCHOOL_LOCKED") {
                        ui = ui.copy(schools = null, selectedSchool = null)
                    }
                    invalid(errorMessage(e.code))
                }
            } catch (_: IOException) {
                invalid("连接失败，请检查网络后重试")
            } catch (_: JsonParseException) {
                invalid("服务响应异常，请稍后重试")
            } catch (_: java.security.GeneralSecurityException) {
                invalid("无法访问本机密钥，请重试")
            } catch (_: java.security.ProviderException) {
                invalid("无法访问本机密钥，请重试")
            } finally {
                ui = ui.copy(pending = null)
            }
        }
    }

    private fun errorMessage(code: String): String = when (code) {
        "INVALID_ARGUMENT" -> "输入格式有误，请检查后重试"
        "SCHOOL_UNAVAILABLE" -> "该学校已停用，请刷新后重新选择"
        "SCHOOL_LOCKED" -> "该账号已有学校，请刷新查看"
        "CODE_INVALID" -> "验证码无效或已过期，请重新获取"
        "PASSWORD_POLICY" -> "密码过于简单或长度不符合要求"
        "AUTH_FAILED" -> "邮箱或密码错误，请检查后重试"
        "ACCOUNT_DISABLED" -> "该账号已停用"
        "RATE_LIMITED" -> "操作过于频繁，请稍后再试"
        "EMAIL_SEND_FAILED" -> "邮件发送失败，请稍后再试"
        "DEPENDENCY_UNAVAILABLE" -> "服务暂不可用，请稍后重试"
        else -> "服务响应异常，请稍后重试"
    }
}
