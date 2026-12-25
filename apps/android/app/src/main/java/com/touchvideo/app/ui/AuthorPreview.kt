package com.touchvideo.app.ui

import android.graphics.BitmapFactory
import android.media.MediaPlayer
import android.widget.VideoView
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.PlayArrow
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import androidx.core.net.toUri
import androidx.lifecycle.compose.LifecycleResumeEffect
import com.touchvideo.app.video.Playback
import com.touchvideo.app.video.Upload
import com.touchvideo.app.video.UploadState
import com.touchvideo.app.video.UploadStep
import com.touchvideo.app.video.UploadViewModel
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.withContext
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter

@Composable
private fun ReviewSubmission(item: Upload, state: UploadState, model: UploadViewModel) {
    val school = state.owner?.school
    if (school == null || school.id != item.school) {
        Text("当前学校与上传时不一致，无法提交审核", color = Muted, fontSize = 13.sp)
        return
    }
    var confirming by remember(item.videoId, school.id) { mutableStateOf(false) }
    val selected = state.reviewItemId == item.id
    if (selected && state.error != null) {
        Text(uploadProblem(state.error), color = MaterialTheme.colorScheme.error, fontSize = 13.sp)
    }
    OutlinedButton({ confirming = true }, enabled = !state.busy && state.cooldown == 0) {
        Text(if (selected && state.step == UploadStep.SUBMITTING) "提交中…" else "提交审核")
    }
    if (confirming) {
        AlertDialog(
            onDismissRequest = { confirming = false },
            title = { Text("提交审核？") },
            text = {
                val title = item.description.ifBlank { "视频 #${item.id}" }
                Text("《$title》属于${school.name}。提交后运营人员可预览，审核通过后${school.name}的用户可观看。")
            },
            confirmButton = {
                TextButton(enabled = !state.busy, onClick = {
                    confirming = false
                    model.submitReview(item)
                }) { Text("确认提交") }
            },
            dismissButton = { TextButton({ confirming = false }) { Text("取消") } },
        )
    }
}

private val dateFormat = DateTimeFormatter.ofPattern("MM-dd HH:mm").withZone(ZoneId.systemDefault())

@Composable
internal fun UploadRow(item: Upload, state: UploadState, model: UploadViewModel) {
    val status = when {
        item.canSubmit -> "仅自己可见"
        item.complete && item.videoStatus == "pending_review" -> "待审核"
        item.complete && item.videoStatus == "published" -> "已发布 · 同校可见"
        item.complete && item.videoStatus == "review_rejected" -> "审核拒绝"
        item.complete && item.videoStatus == "taken_down" -> "已下架"
        item.complete && item.videoStatus == "processing" -> "处理中"
        item.complete && item.videoStatus == "processing_failed" -> "处理失败"
        item.complete -> "已上传，待处理"
        item.waiting -> if (item.status == "verifying") "校验中" else "接收中"
        item.status == "pending" -> "待上传"
        item.status == "failed" -> "上传中断"
        else -> "未通过"
    }
    val play = { model.play(item) }
    val click = if (item.canPlay) Modifier.clickable(
        enabled = !state.busy, onClickLabel = "播放作品", onClick = play,
    ) else Modifier
    Row(
        Modifier.fillMaxWidth().clip(RoundedCornerShape(16.dp)).background(Soft).then(click).padding(12.dp),
        horizontalArrangement = Arrangement.spacedBy(12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        if (item.canPlay) {
            key(state.owner?.id, item.videoId, state.revision) { Cover(item, model) }
        }
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(
                item.description.ifBlank { "视频 #${item.id}" }, maxLines = 1,
                overflow = TextOverflow.Ellipsis, color = Ink, fontWeight = FontWeight.SemiBold,
            )
            val size = "%.1f MiB".format(item.size / 1048576.0)
            Text("${dateFormat.format(Instant.ofEpochSecond(item.createdAt))}   ·   $size", color = Muted, fontSize = 13.sp)
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(status, color = if (item.complete) Purple else Muted, fontSize = 14.sp)
                if (item.canPlay) Text("  ·  点击预览", color = Muted, fontSize = 13.sp)
            }
            if (item.canSubmit) ReviewSubmission(item, state, model)
            if (!item.reviewReason.isNullOrBlank()) {
                Text("原因　${item.reviewReason}", color = Ink, fontSize = 14.sp)
            }
            if (!item.errorCode.isNullOrBlank()) Text(uploadProblem(item.errorCode), color = Muted, fontSize = 13.sp)
            if (item.videoStatus == "processing_failed") {
                val reason = when (item.processingError) {
                    "TRANSCODE_FAILED" -> "视频转码失败"
                    "COVER_FAILED" -> "封面生成失败"
                    "PROCESSING_TIMEOUT" -> "视频处理超时"
                    "SOURCE_MISSING", "STORAGE_UNAVAILABLE" -> uploadProblem(item.processingError)
                    else -> "视频暂时无法处理"
                }
                Text(reason, color = Muted, fontSize = 13.sp)
                if (item.canReprocess) {
                    OutlinedButton({ model.retryProcessing(item) }, enabled = !state.busy && state.cooldown == 0) {
                        Text("重新处理")
                    }
                }
            }
        }
    }
}

@Composable
private fun Cover(item: Upload, model: UploadViewModel) {
    val cover by produceState<androidx.compose.ui.graphics.ImageBitmap?>(null) {
        val bytes = model.cover(item) ?: return@produceState
        value = withContext(Dispatchers.Default) {
            BitmapFactory.decodeByteArray(bytes, 0, bytes.size)?.asImageBitmap()
        }
    }
    Box(
        Modifier.size(74.dp, 96.dp).clip(RoundedCornerShape(10.dp)).background(Ink),
        contentAlignment = Alignment.Center,
    ) {
        cover?.let { Image(it, "视频封面", Modifier.fillMaxSize(), contentScale = ContentScale.Crop) }
        Icon(
            Icons.Rounded.PlayArrow, null,
            Modifier.size(32.dp).background(Color.Black.copy(alpha = 0.45f), RoundedCornerShape(50)).padding(4.dp),
            tint = Color.White,
        )
    }
}

@Composable
internal fun AuthorPlayer(playback: Playback, close: () -> Unit) {
    Dialog(onDismissRequest = close, properties = DialogProperties(usePlatformDefaultWidth = false)) {
        Column(
            Modifier.fillMaxSize().background(Color.Black).systemBarsPadding().padding(horizontal = 16.dp),
        ) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(playback.title, Modifier.weight(1f), color = Color.White, maxLines = 1, overflow = TextOverflow.Ellipsis)
                IconButton(onClick = close) { Icon(Icons.Rounded.Close, "关闭预览", tint = Color.White) }
            }
            var attempt by remember { mutableIntStateOf(0) }
            key(attempt) {
                PlayerContent(playback, retry = { attempt++ })
            }
        }
    }
}

@Composable
private fun ColumnScope.PlayerContent(playback: Playback, retry: () -> Unit) {
    var view by remember { mutableStateOf<VideoView?>(null) }
    var player by remember { mutableStateOf<MediaPlayer?>(null) }
    var failed by remember { mutableStateOf(false) }
    var duration by remember { mutableIntStateOf(0) }
    var drag by remember { mutableStateOf<Float?>(null) }
    var resumed by remember { mutableStateOf(false) }
    var seeking by remember { mutableStateOf(false) }
    // Only save progress and the user's intent. The player and credentials stay out of saved state.
    var playWhenReady by rememberSaveable { mutableStateOf(true) }
    var position by rememberSaveable { mutableIntStateOf(0) }

    fun seek(ms: Int) {
        val media = player ?: return
        position = ms.coerceIn(0, duration)
        seeking = true
        media.seekTo(position.toLong(), MediaPlayer.SEEK_CLOSEST)
    }

    LifecycleResumeEffect(playback) {
        resumed = true
        onPauseOrDispose {
            resumed = false
            view?.pause()
        }
    }
    LaunchedEffect(resumed, player, playWhenReady, seeking, failed) {
        val video = view ?: return@LaunchedEffect
        if (!resumed || player == null || failed) return@LaunchedEffect
        if (!playWhenReady) {
            video.pause()
            return@LaunchedEffect
        }
        // A new VideoView starts at zero. Wait for the restored seek before polling it.
        if (seeking) return@LaunchedEffect
        video.start()
        while (playWhenReady && !seeking && resumed && !failed) {
            position = video.currentPosition.coerceIn(0, duration)
            delay(200)
        }
    }
    Box(Modifier.weight(1f).fillMaxWidth(), contentAlignment = Alignment.Center) {
        if (failed) {
            TextButton(retry) { Text("播放失败，点击重试", color = Color.White) }
        } else {
            AndroidView(
                factory = { context ->
                    VideoView(context).apply {
                        view = this
                        setOnPreparedListener { media ->
                            duration = media.duration
                            player = media
                            media.setOnSeekCompleteListener { seeking = false }
                            if (position > 0) seek(position)
                        }
                        setOnErrorListener { _, _, _ -> failed = true; true }
                        setOnCompletionListener { playWhenReady = false; position = 0 }
                        setVideoURI(playback.url.toUri(), mapOf("Authorization" to playback.authorization))
                    }
                },
                modifier = Modifier.fillMaxSize(),
                onRelease = {
                    player = null
                    view = null
                    it.stopPlayback()
                },
            )
            if (duration == 0) CircularProgressIndicator(color = Color.White)
        }
    }
    if (!failed && duration > 0) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            TextButton(onClick = {
                playWhenReady = !playWhenReady
            }) { Text(if (playWhenReady) "暂停" else "播放", color = Color.White) }
            Slider(
                value = drag ?: position.toFloat(), onValueChange = { drag = it },
                modifier = Modifier.weight(1f), valueRange = 0f..duration.toFloat(),
                onValueChangeFinished = {
                    drag?.let { seek(it.toInt()) }
                    drag = null
                },
            )
            Text(playbackTime(drag?.toInt() ?: position, duration), color = Color.White, fontSize = 12.sp)
        }
    }
}

internal fun playbackTime(positionMs: Int, durationMs: Int): String {
    fun seconds(ms: Int) = if (durationMs < 1000) "0.${ms.toString().padStart(3, '0')}" else (ms / 1000).toString()
    return "${seconds(positionMs.coerceIn(0, durationMs))} / ${seconds(durationMs)} 秒"
}
