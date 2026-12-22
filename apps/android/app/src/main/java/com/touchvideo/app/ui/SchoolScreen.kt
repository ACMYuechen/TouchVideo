package com.touchvideo.app.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.touchvideo.app.R
import com.touchvideo.app.account.AccountState
import com.touchvideo.app.account.AccountViewModel
import com.touchvideo.app.account.Operation
import com.touchvideo.app.account.User

@Composable
internal fun SchoolEntry(user: User, enabled: Boolean, onClick: () -> Unit) {
    Surface(onClick = onClick, enabled = enabled, shape = RoundedCornerShape(16.dp), color = Soft) {
        Row(Modifier.fillMaxWidth().padding(18.dp), verticalAlignment = Alignment.CenterVertically) {
            Icon(painterResource(R.drawable.ic_school), null, Modifier.size(20.dp), tint = Purple)
            Spacer(Modifier.width(12.dp))
            Text("我的学校", color = Ink)
            Spacer(Modifier.width(10.dp))
            Box(Modifier.weight(1f), contentAlignment = Alignment.CenterEnd) {
                Text(
                    user.school?.name ?: if (user.schoolUnavailable) "已停用，重新选择" else "选择学校",
                    fontSize = 13.sp, color = if (user.school == null) Purple else Muted,
                )
            }
            Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, null, tint = Muted)
        }
    }
}

@Composable
internal fun SchoolScreen(state: AccountState, model: AccountViewModel, back: () -> Unit) {
    val current = requireNotNull(state.user)
    val enabled = state.pending == null
    val options = state.schools
    val choice = state.selectedSchool
    var confirming by remember(choice) { mutableStateOf(false) }

    Row(verticalAlignment = Alignment.CenterVertically) {
        IconButton(onClick = back, enabled = enabled) {
            Icon(Icons.AutoMirrored.Rounded.ArrowBack, "返回")
        }
        Heading(if (current.school == null) "选择学校" else "我的学校")
    }
    Spacer(Modifier.height(12.dp))
    when {
        state.pending == Operation.LOAD_SCHOOLS -> LinearProgressIndicator(Modifier.fillMaxWidth())
        options == null && state.error != null -> {
            Feedback(state)
            TextButton(onClick = model::loadSchools) { Text("重新加载") }
        }
        current.school != null -> {
            Text(current.school.name, color = Purple, fontSize = 20.sp, fontWeight = FontWeight.Bold)
            Spacer(Modifier.height(12.dp))
            Text("学校由你自行选择，仅用于校园内容分类。暂不支持主动换校。", color = Muted)
        }
        options != null -> {
            if (current.schoolUnavailable) {
                Text("原学校已停用，请重新选择。", color = MaterialTheme.colorScheme.error)
                Spacer(Modifier.height(8.dp))
            }
            if (options.isEmpty()) {
                Text("暂无可选学校，你可以稍后再来。", color = Muted)
                TextButton(onClick = model::loadSchools) { Text("刷新列表") }
            } else {
                Text("学校用于校园内容分类。确认后暂不支持主动换校。", color = Muted, fontSize = 14.sp)
                Spacer(Modifier.height(18.dp))
                Column(Modifier.selectableGroup(), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                    for (school in options) {
                        val selected = choice == school
                        val shape = RoundedCornerShape(16.dp)
                        Row(
                            Modifier.fillMaxWidth().clip(shape)
                                .background(if (selected) Soft else Color.White)
                                .border(1.dp, if (selected) Purple else Color(0xFFE5E2ED), shape)
                                .selectable(selected, enabled, Role.RadioButton) { model.chooseSchool(school.id) }
                                .heightIn(min = 62.dp).padding(horizontal = 18.dp, vertical = 12.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Icon(painterResource(R.drawable.ic_school), null, Modifier.size(22.dp), tint = if (selected) Purple else Muted)
                            Text(school.name, Modifier.weight(1f).padding(horizontal = 12.dp), color = Ink, fontWeight = FontWeight.Medium)
                            RadioButton(selected = selected, onClick = null, enabled = enabled)
                        }
                    }
                }
                Feedback(state)
                Spacer(Modifier.height(24.dp))
                ActionButton("确认选择", enabled && choice != null, state.pending == Operation.SAVE_SCHOOL) {
                    confirming = true
                }
            }
            TextButton(onClick = back, enabled = enabled, modifier = Modifier.fillMaxWidth()) {
                Text("暂时跳过", color = Muted)
            }
        }
    }

    if (confirming && choice != null) {
        AlertDialog(
            onDismissRequest = { confirming = false },
            title = { Text("确认选择这所学校？") },
            text = { Text("你选择了「${choice.name}」。确认后暂不支持主动换校。") },
            dismissButton = { TextButton(onClick = { confirming = false }) { Text("再想想") } },
            confirmButton = {
                TextButton(onClick = {
                    confirming = false
                    model.confirmSchool()
                }) { Text("确定") }
            },
        )
    }
}
