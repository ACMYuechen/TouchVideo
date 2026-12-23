package com.touchvideo.app.ui

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material.icons.rounded.Email
import androidx.compose.material.icons.rounded.Lock
import androidx.compose.material.icons.rounded.Person
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusDirection
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.touchvideo.app.account.AccountState
import com.touchvideo.app.account.AccountViewModel
import com.touchvideo.app.account.Operation
import com.touchvideo.app.account.Page
import com.touchvideo.app.video.UploadViewModel

internal val Ink = Color(0xFF211E38)
internal val Purple = Color(0xFF6145D7)
internal val Muted = Color(0xFF6A6981)
internal val Soft = Color(0xFFF6F5FC)
private val Palette = lightColorScheme(primary = Purple, onSurface = Ink, background = Color.White)

@Composable
internal fun AccountScreen(model: AccountViewModel, uploads: UploadViewModel) {
    val state by model.state.collectAsStateWithLifecycle()
    val page = state.page
    val editing = page == Page.RESET || page == Page.SET
    val back = { model.navigate(if (page == Page.RESET) Page.PASSWORD else Page.ACCOUNT) }
    BackHandler(enabled = editing || page == Page.SCHOOL || state.pending != null) {
        if (state.pending == null) back()
    }
    MaterialTheme(colorScheme = Palette) {
        Box(Modifier.fillMaxSize().background(Color.White), contentAlignment = Alignment.TopCenter) {
            if (page == Page.UPLOAD) {
                UploadScreen(requireNotNull(state.user), uploads, model)
                return@Box
            }
            key(page) {
                Column(
                    Modifier.widthIn(max = 500.dp).fillMaxWidth()
                        .navigationBarsPadding().imePadding()
                        .verticalScroll(rememberScrollState()),
                ) {
                    CampusHeader()
                    Column(
                        Modifier.offset(y = (-28).dp)
                            .fillMaxWidth()
                            .background(Color.White, RoundedCornerShape(topStart = 28.dp, topEnd = 28.dp))
                            .padding(horizontal = 26.dp, vertical = 24.dp),
                    ) {
                        when (page) {
                            Page.RESTORE -> RestorePanel(state, model::restore)
                            Page.ACCOUNT -> Profile(state, model)
                            Page.SCHOOL -> SchoolScreen(state, model, back)
                            else -> {
                                if (editing) {
                                    val title = when {
                                        page == Page.RESET -> "找回密码"
                                        state.user?.hasPassword == true -> "修改密码"
                                        else -> "设置密码"
                                    }
                                    Row(verticalAlignment = Alignment.CenterVertically) {
                                        IconButton(onClick = back, enabled = state.pending == null) {
                                            Icon(Icons.AutoMirrored.Rounded.ArrowBack, "返回")
                                        }
                                        Heading(title)
                                    }
                                } else {
                                    LoginTabs(state, model::navigate)
                                }
                                Credentials(state, model)
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun LoginTabs(state: AccountState, navigate: (Page) -> Unit) {
    Row(Modifier.selectableGroup(), horizontalArrangement = Arrangement.spacedBy(26.dp)) {
        for (page in listOf(Page.CODE, Page.PASSWORD)) {
            val selected = state.page == page
            Column(
                Modifier.selectable(
                    selected = selected, enabled = state.pending == null,
                    role = Role.Tab, onClick = { navigate(page) },
                ).heightIn(min = 48.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
            ) {
                Text(
                    if (page == Page.CODE) "验证码登录" else "密码登录",
                    fontSize = 21.sp, fontWeight = if (selected) FontWeight.Bold else FontWeight.Medium,
                    color = if (selected) Ink else Muted,
                )
                Spacer(Modifier.height(10.dp))
                if (selected) {
                    Box(Modifier.size(30.dp, 4.dp).background(Purple, RoundedCornerShape(2.dp)))
                }
            }
        }
    }
}

@Composable
private fun Credentials(state: AccountState, model: AccountViewModel) {
    // Neither secret is included in saved instance state or persisted across page changes.
    var code by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var reveal by remember { mutableStateOf(false) }
    val focus = LocalFocusManager.current
    val page = state.page
    val enabled = state.pending == null
    val changingPassword = page == Page.SET || page == Page.RESET
    val submit = {
        focus.clearFocus()
        model.submit(code, password)
    }

    Spacer(Modifier.height(18.dp))
    if (page == Page.SET) {
        Text("验证绑定邮箱", color = Muted, fontSize = 14.sp)
        Text(state.email, fontSize = 18.sp, color = Ink, fontWeight = FontWeight.SemiBold)
    } else {
        FormField(
            "邮箱地址", "请输入邮箱地址", Icons.Rounded.Email, KeyboardType.Email,
            state.email, enabled, onChange = {
                if (it != state.email) code = ""
                model.changeEmail(it)
            },
        )
    }
    if (page.purpose != null) {
        Spacer(Modifier.height(20.dp))
        FormField(
            "邮箱验证码", "6 位验证码", Icons.Rounded.Lock, KeyboardType.NumberPassword,
            code, enabled, onChange = {
                code = it.filter { c -> c in '0'..'9' }.take(6)
                model.clearMessage()
            },
            done = if (page == Page.CODE) submit else null,
            trailing = {
                TextButton(onClick = model::sendCode, enabled = enabled && state.cooldown == 0) {
                    Text(
                        when {
                            state.pending == Operation.SEND -> "发送中…"
                            state.cooldown > 0 -> "${state.cooldown}s 后重发"
                            else -> "获取验证码"
                        },
                        fontWeight = FontWeight.SemiBold,
                    )
                }
            },
        )
    }
    if (page != Page.CODE) {
        Spacer(Modifier.height(20.dp))
        FormField(
            if (changingPassword) "新密码" else "密码",
            if (changingPassword) "15 至 128 个字符" else "请输入密码",
            Icons.Rounded.Lock, KeyboardType.Password,
            password, enabled, onChange = {
                password = it
                model.clearMessage()
            },
            hidden = !reveal, done = submit,
            trailing = {
                TextButton(onClick = { reveal = !reveal }) {
                    Text(if (reveal) "隐藏" else "显示")
                }
            },
        )
    }
    if (page == Page.PASSWORD) {
        Box(Modifier.fillMaxWidth(), contentAlignment = Alignment.CenterEnd) {
            TextButton(onClick = { model.navigate(Page.RESET) }, enabled = enabled) {
                Text("忘记密码？")
            }
        }
    }
    Feedback(state)
    Spacer(Modifier.height(if (page == Page.PASSWORD) 8.dp else 28.dp))
    ActionButton(
        if (changingPassword) "确认并重新登录" else "登录", enabled,
        state.pending == Operation.SUBMIT, submit,
    )
    Spacer(Modifier.height(16.dp))
    val hint = when (page) {
        Page.CODE -> "首次验证通过后，将自动创建账号"
        Page.PASSWORD -> "还没设置密码？请使用验证码登录"
        else -> "密码更新后，所有设备都需要重新登录"
    }
    Box(Modifier.fillMaxWidth(), contentAlignment = Alignment.Center) {
        Text(hint, color = Muted, fontSize = 13.sp)
    }
}

@Composable
private fun FormField(
    label: String,
    placeholder: String,
    icon: ImageVector,
    keyboardType: KeyboardType,
    value: String,
    enabled: Boolean,
    onChange: (String) -> Unit,
    hidden: Boolean = false,
    done: (() -> Unit)? = null,
    trailing: (@Composable () -> Unit)? = null,
) {
    val focus = LocalFocusManager.current
    Text(label, fontWeight = FontWeight.Medium, color = Ink, fontSize = 15.sp)
    Spacer(Modifier.height(8.dp))
    OutlinedTextField(
        value, onChange, Modifier.fillMaxWidth(), enabled = enabled,
        singleLine = true,
        placeholder = { Text(placeholder, color = Muted, fontSize = 15.sp) },
        leadingIcon = { Icon(icon, null, Modifier.size(20.dp), tint = Muted) },
        trailingIcon = trailing,
        shape = RoundedCornerShape(15.dp),
        colors = OutlinedTextFieldDefaults.colors(
            unfocusedBorderColor = Color.Transparent,
            unfocusedContainerColor = Soft,
            focusedContainerColor = Soft,
            disabledContainerColor = Soft,
            disabledBorderColor = Color.Transparent,
        ),
        visualTransformation = if (hidden) PasswordVisualTransformation() else VisualTransformation.None,
        keyboardOptions = KeyboardOptions(
            keyboardType = keyboardType, autoCorrectEnabled = false,
            imeAction = if (done == null) ImeAction.Next else ImeAction.Done,
        ),
        keyboardActions = KeyboardActions(
            onNext = { focus.moveFocus(FocusDirection.Down) },
            onDone = { if (enabled) done?.invoke() },
        ),
    )
}

@Composable
private fun Profile(state: AccountState, model: AccountViewModel) {
    val user = requireNotNull(state.user)
    val enabled = state.pending == null
    Heading("我的账号")
    Spacer(Modifier.height(26.dp))
    Row(verticalAlignment = Alignment.CenterVertically) {
        Icon(
            Icons.Rounded.Person, null,
            Modifier.size(50.dp).background(Soft, RoundedCornerShape(18.dp)).padding(10.dp),
            tint = Purple,
        )
        Spacer(Modifier.width(14.dp))
        Column {
            Text(user.email, fontSize = 17.sp, fontWeight = FontWeight.SemiBold, color = Ink)
            Text("账号 ID  ${user.id}", fontSize = 13.sp, color = Muted)
        }
    }
    Spacer(Modifier.height(28.dp))
    ActionButton("上传视频", enabled, false) { model.navigate(Page.UPLOAD) }
    Spacer(Modifier.height(12.dp))
    SchoolEntry(user, enabled) { model.navigate(Page.SCHOOL) }
    Spacer(Modifier.height(12.dp))
    Surface(
        onClick = { model.navigate(Page.SET) }, enabled = enabled,
        shape = RoundedCornerShape(16.dp), color = Soft,
    ) {
        Row(Modifier.fillMaxWidth().padding(18.dp), verticalAlignment = Alignment.CenterVertically) {
            Icon(Icons.Rounded.Lock, null, tint = Purple, modifier = Modifier.size(20.dp))
            Spacer(Modifier.width(12.dp))
            Text(if (user.hasPassword) "修改密码" else "设置密码", Modifier.weight(1f))
            Text(if (user.hasPassword) "已设置" else "未设置", color = Muted, fontSize = 13.sp)
            Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, null, tint = Muted)
        }
    }
    Feedback(state)
    Spacer(Modifier.height(32.dp))
    OutlinedButton(
        onClick = model::logout, enabled = enabled,
        modifier = Modifier.fillMaxWidth().heightIn(min = 52.dp),
        shape = RoundedCornerShape(16.dp),
    ) {
        Text(if (enabled) "退出登录" else "正在退出…", color = Ink)
    }
}

@Composable
private fun RestorePanel(state: AccountState, retry: () -> Unit) {
    Heading("正在确认登录状态")
    Feedback(state)
    Spacer(Modifier.height(24.dp))
    if (state.error != null) ActionButton("重试", true, false, retry)
    else LinearProgressIndicator(Modifier.fillMaxWidth())
}

@Composable
internal fun Feedback(state: AccountState) {
    val message = state.error ?: state.notice ?: return
    Text(
        message, color = if (state.error != null) MaterialTheme.colorScheme.error else Purple,
        fontSize = 14.sp,
        modifier = Modifier.padding(top = 14.dp).semantics { liveRegion = LiveRegionMode.Polite },
    )
}

@Composable
internal fun Heading(title: String) {
    Text(title, fontSize = 23.sp, fontWeight = FontWeight.Bold, color = Ink)
}

@Composable
internal fun ActionButton(title: String, enabled: Boolean, busy: Boolean, onClick: () -> Unit) {
    Button(
        onClick, Modifier.fillMaxWidth().heightIn(min = 54.dp),
        enabled = enabled, shape = RoundedCornerShape(16.dp),
    ) {
        if (busy) CircularProgressIndicator(Modifier.size(22.dp), strokeWidth = 2.dp)
        else Text(title, fontSize = 17.sp, fontWeight = FontWeight.SemiBold)
    }
}
