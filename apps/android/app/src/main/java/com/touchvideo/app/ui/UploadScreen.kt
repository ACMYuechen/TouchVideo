package com.touchvideo.app.ui

import android.widget.VideoView
import androidx.activity.compose.BackHandler
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts.PickVisualMedia
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.PlayArrow
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.lifecycle.compose.LifecycleStartEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.touchvideo.app.account.AccountViewModel
import com.touchvideo.app.account.Page
import com.touchvideo.app.account.User
import com.touchvideo.app.video.Upload
import com.touchvideo.app.video.UploadState
import com.touchvideo.app.video.UploadStep
import com.touchvideo.app.video.UploadViewModel
import java.io.File
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter

@Composable
internal fun UploadScreen(user: User, model: UploadViewModel, account: AccountViewModel) {
    val state by model.state.collectAsStateWithLifecycle()
    val resolver = LocalContext.current.contentResolver
    val picker = rememberLauncherForActivityResult(PickVisualMedia()) { uri ->
        if (uri != null) model.pick { resolver.openInputStream(uri) }
    }
    val pick = { picker.launch(PickVisualMediaRequest(PickVisualMedia.VideoOnly)) }
    val back = {
        model.leave()
        account.navigate(Page.ACCOUNT)
    }
    BackHandler { back() }
    LaunchedEffect(user) { model.open(user) }
    if (state.owner != user) return
    LaunchedEffect(state.error) {
        if (state.error == "UNAUTHENTICATED") {
            model.leave()
            account.sessionExpired()
        }
    }
    Column(
        Modifier.widthIn(max = 500.dp).fillMaxWidth().systemBarsPadding().imePadding()
            .verticalScroll(rememberScrollState()).padding(horizontal = 22.dp, vertical = 12.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            IconButton(onClick = back) {
                Icon(Icons.AutoMirrored.Rounded.ArrowBack, "返回")
            }
            Heading("上传视频")
        }
        if (user.school == null || state.error == "SCHOOL_UNAVAILABLE") {
            Text("上传前请先确认一个可用的学校。", color = Muted)
            ActionButton("前往选校", !state.busy, false) {
                back()
                account.loadSchools()
            }
        } else {
            Column(
                Modifier.fillMaxWidth().background(Soft, RoundedCornerShape(20.dp)).padding(18.dp),
                verticalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                Text("作品所属学校", fontSize = 13.sp, color = Muted)
                Text(user.school.name, fontSize = 19.sp, fontWeight = FontWeight.SemiBold, color = Ink)
                Text("仅自己可见，上传后不会公开发布", fontSize = 13.sp, color = Muted)
            }
            if (state.draft == null) {
                Text("选择一个 MP4 视频，时长不超过 60 秒，大小不超过 100 MiB。支持 H.264 视频和 AAC 音频。", color = Muted)
                ActionButton("从相册选择视频", !state.busy, state.step == UploadStep.READING, pick)
            } else {
                Editor(state, model, pick)
            }
        }
        state.notice?.let { Text(it, color = Purple) }
        state.error?.let { Text(problem(it), color = MaterialTheme.colorScheme.error) }
        HorizontalDivider(color = Soft, thickness = 2.dp)
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text("我的上传", Modifier.weight(1f), fontSize = 19.sp, fontWeight = FontWeight.Bold)
            TextButton(onClick = model::reload, enabled = !state.busy && state.cooldown == 0) {
                Text(if (state.step == UploadStep.CHECKING) "查询中…" else "刷新")
            }
        }
        if (state.items.isEmpty() && !state.busy && state.error == null) {
            Text("暂无上传记录", color = Muted, fontSize = 14.sp)
        }
        state.items.forEach { item -> UploadRow(item) }
        if (!state.cursor.isNullOrEmpty()) {
            TextButton(model::more, enabled = !state.busy) { Text("加载更早的记录") }
        }
        Spacer(Modifier.height(12.dp))
    }
}

@Composable
private fun Editor(state: UploadState, model: UploadViewModel, pick: () -> Unit) {
    val draft = requireNotNull(state.draft)
    if (state.preview != null) {
        key(state.preview) { Preview(state.preview) }
    } else {
        Text("本地副本已丢失，请重新选择原视频。选择不同视频将开始新任务。", color = Muted)
    }
    val text = state.description
    OutlinedTextField(
        value = text, onValueChange = model::describe, modifier = Modifier.fillMaxWidth(),
        enabled = !state.busy, readOnly = draft.submitted,
        label = { Text("描述（选填）") }, minLines = 2, maxLines = 4,
        supportingText = { Text("${text.codePointCount(0, text.length)} / 100") },
        shape = RoundedCornerShape(14.dp),
    )
    if (state.transferring) {
        LinearProgressIndicator(progress = { state.percent / 100f }, modifier = Modifier.fillMaxWidth())
        Text(
            if (state.percent == 100) "等待服务端确认" else "上传中  ${state.percent}% · 请保持在前台",
            color = Purple,
        )
        OutlinedButton(model::cancelTransfer, Modifier.fillMaxWidth()) { Text("停止发送") }
        return
    }
    val waiting = state.task?.waiting == true
    if (state.schoolChanged) Text("学校已变更，请重新选择视频并确认学校。", color = Muted)
    if (waiting) {
        ActionButton("服务端处理中，刷新状态", !state.busy, state.busy, model::reload)
    } else {
        val title = when {
            state.cooldown > 0 -> "${state.cooldown} 秒后重试"
            draft.submitted -> "确认学校并重试"
            else -> "确认学校并上传"
        }
        ActionButton(
            title, !state.busy && state.cooldown == 0 && !state.schoolChanged && state.preview != null,
            state.busy, model::submit,
        )
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
            TextButton(onClick = pick, enabled = !state.busy) { Text("重新选择") }
            TextButton(onClick = model::discard, enabled = !state.busy) { Text("放弃本地草稿", color = Muted) }
        }
    }
}

@Composable
private fun Preview(file: File) {
    var player by remember { mutableStateOf<VideoView?>(null) }
    var playing by remember { mutableStateOf(false) }
    var failed by remember { mutableStateOf(false) }
    LifecycleStartEffect(file) {
        onStopOrDispose {
            player?.pause()
            playing = false
        }
    }
    Box(
        Modifier.fillMaxWidth().height(235.dp).clip(RoundedCornerShape(18.dp)).background(Ink),
        contentAlignment = Alignment.Center,
    ) {
        AndroidView(
            factory = { context ->
                VideoView(context).apply {
                    player = this
                    setOnPreparedListener { it.seekTo(1) }
                    setOnCompletionListener { playing = false }
                    setOnErrorListener { _, _, _ -> failed = true; true }
                    setVideoPath(file.absolutePath)
                }
            },
            modifier = Modifier.fillMaxSize(),
            onRelease = { it.stopPlayback() },
        )
        if (failed) {
            Text("无法预览，请重新选择视频", color = Color.White)
        } else if (!playing) {
            FilledIconButton({ player?.start(); playing = true }, Modifier.size(52.dp)) {
                Icon(Icons.Rounded.PlayArrow, "播放预览")
            }
        } else {
            TextButton(
                { player?.pause(); playing = false },
                Modifier.align(Alignment.BottomEnd).background(Color.Black.copy(alpha = 0.6f)),
            ) { Text("暂停", color = Color.White) }
        }
    }
}

private val dateFormat = DateTimeFormatter.ofPattern("MM-dd HH:mm").withZone(ZoneId.systemDefault())

@Composable
private fun UploadRow(item: Upload) {
    val status = when {
        item.complete -> "已上传，待处理"
        item.waiting -> if (item.status == "verifying") "校验中" else "接收中"
        item.status == "pending" -> "待上传"
        item.status == "failed" -> "上传中断"
        else -> "未通过"
    }
    Column(verticalArrangement = Arrangement.spacedBy(5.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(
                item.description.ifBlank { "视频 #${item.id}" },
                Modifier.weight(1f).padding(end = 10.dp), maxLines = 1, overflow = TextOverflow.Ellipsis,
                color = Ink, fontWeight = FontWeight.Medium,
            )
            Text(status, fontSize = 13.sp, color = if (item.complete) Purple else Muted)
        }
        val size = "%.1f MiB".format(item.size / 1048576.0)
        Text("${dateFormat.format(Instant.ofEpochSecond(item.createdAt))}   ·   $size", color = Muted, fontSize = 13.sp)
        if (!item.errorCode.isNullOrBlank()) Text(problem(item.errorCode), color = Muted, fontSize = 13.sp)
    }
}

private fun problem(code: String) = when (code) {
    "FILE_ACCESS" -> "无法读取视频，请重新选择"
    "LOCAL_STORAGE" -> "无法保存视频，请检查手机剩余空间"
    "VIDEO_TOO_LARGE" -> "视频超过 100 MiB，请更换文件"
    "INVALID_DURATION" -> "请选择时长大于 0 且不超过 60 秒的视频"
    "INVALID_VIDEO" -> "视频格式、时长或内容不符合要求，请更换文件"
    "SCHOOL_UNAVAILABLE" -> "学校已变更，请重新选校"
    "UPLOAD_INTERRUPTED", "CONTENT_MISMATCH" -> "视频传输不完整，请重试"
    "UPLOAD_EXPIRED" -> "任务已过期，请重新选择视频"
    "UPLOAD_BUSY", "RATE_LIMITED" -> "当前上传繁忙，请稍后再试"
    "VERIFY_TIMEOUT" -> "视频校验超时，请稍后重试"
    "STORAGE_UNAVAILABLE" -> "服务器空间不足，请稍后再试"
    "NETWORK" -> "连接中断，请刷新查看服务端结果"
    "UPLOAD_CONFLICT", "UPLOAD_NOT_FOUND" -> "任务已变更，请放弃草稿并重新选择"
    "UNAUTHENTICATED" -> "登录状态已失效，请重新登录"
    else -> "暂时无法确认上传状态，请稍后刷新"
}
