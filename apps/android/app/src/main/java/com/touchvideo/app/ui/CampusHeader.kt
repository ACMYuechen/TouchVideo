package com.touchvideo.app.ui

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.PathEffect
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.scale
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.touchvideo.app.R

@Composable
internal fun CampusHeader() {
    Column(
        Modifier.fillMaxWidth().background(
            Brush.verticalGradient(listOf(Color(0xFFE4E5FF), Color(0xFFF2EBFF), Color(0xFFFFD9BE)))
        ).statusBarsPadding()
    ) {
        Row(
            Modifier.padding(start = 26.dp, top = 18.dp, bottom = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Image(painterResource(R.drawable.ic_touchvideo), null, Modifier.size(32.dp))
            Spacer(Modifier.width(9.dp))
            Text("TouchVideo", color = Ink, fontSize = 23.sp, fontWeight = FontWeight.ExtraBold, letterSpacing = (-0.9).sp)
        }
        Canvas(Modifier.fillMaxWidth().aspectRatio(400f / 188f)) {
            scale(size.width / 400f, size.height / 188f, Offset.Zero) { drawCampus() }
        }
    }
}

// Original campus skyline, in a 400 × 188 viewport.
private fun DrawScope.drawCampus() {
    val lilac = Color(0xFF9B90E5)
    val shade = Color(0xFF7165C6)
    val violet = Color(0xFF54499E)
    val light = Color(0xFFFFF1D9)
    fun rect(x: Float, y: Float, w: Float, h: Float, color: Color) =
        drawRect(color, Offset(x, y), Size(w, h))
    fun shape(color: Color, path: Path.() -> Unit) = drawPath(Path().apply(path), color)

    drawCircle(Color(0x36FFFFFF), 67f, Offset(282f, 92f))
    drawCircle(Color(0xFFFFBB74), 49f, Offset(282f, 92f))
    for ((x, y) in listOf(14f to 66f, 306f to 50f, 126f to 33f)) {
        shape(Color(0xB3FFFFFF)) {
            moveTo(x, y)
            relativeQuadraticTo(6f, -8f, 17f, -7f)
            relativeCubicTo(10f, -21f, 32f, -16f, 36f, -3f)
            relativeQuadraticTo(16f, -4f, 26f, 10f)
            close()
        }
    }
    shape(Color(0xFFBBB3F1)) {
        moveTo(0f, 85f)
        cubicTo(60f, 72f, 137f, 149f, 236f, 116f)
        cubicTo(312f, 89f, 340f, 104f, 400f, 80f)
        lineTo(400f, 188f); lineTo(0f, 188f); close()
    }
    for (x in listOf(10f, 32f, 55f, 84f, 322f, 348f, 370f)) {
        val y = 80f + x.toInt() % 17
        rect(x, y, 33f, 58f, lilac)
        repeat(4) { rect(x + 3f + it * 7, y + 6f, 3f, 8f, light.copy(alpha = 0.65f)) }
    }

    // Reading hall and bell tower
    rect(83f, 111f, 240f, 62f, Color(0xFFFFDECA))
    rect(83f, 108f, 240f, 7f, shade)
    repeat(16) {
        val x = 89f + it * 14.6f
        rect(x, 121f, 8f, 24f, lilac)
        rect(x, 121f, 8f, 4f, shade)
    }
    val cx = 222f
    rect(cx - 23f, 56f, 46f, 106f, Color(0xFFFFDBBC))
    rect(cx - 23f, 56f, 11f, 106f, Color(0xFFE3A5AD))
    rect(cx - 26f, 54f, 52f, 5f, violet)
    shape(shade) { moveTo(194f, 54f); lineTo(cx, 26f); lineTo(250f, 54f); close() }
    shape(violet) { moveTo(194f, 54f); lineTo(cx, 26f); lineTo(212f, 54f); close() }
    rect(cx - 1f, 11f, 2f, 20f, violet)
    shape(Color(0xFFFF715C)) { moveTo(cx + 1, 11f); relativeLineTo(19f, 5f); relativeLineTo(-19f, 5f); close() }
    drawCircle(violet, 13f, Offset(cx, 77f))
    drawCircle(light, 10f, Offset(cx, 77f))
    drawLine(violet, Offset(cx, 71f), Offset(cx, 77f), 2f, StrokeCap.Round)
    drawLine(violet, Offset(cx, 77f), Offset(227f, 79f), 2f, StrokeCap.Round)
    rect(165f, 112f, 114f, 61f, light)
    shape(shade) { moveTo(156f, 114f); lineTo(cx, 92f); lineTo(288f, 114f); close() }
    rect(161f, 114f, 122f, 4f, violet)
    repeat(5) {
        val x = 178f + it * 22f
        drawCircle(shade, 7f, Offset(x, 132f))
        rect(x - 7f, 132f, 14f, 32f, shade)
    }
    for ((x, y) in listOf(0f to 129f, 60f to 149f, 116f to 165f, 333f to 153f, 398f to 118f)) {
        drawCircle(shade, 44f, Offset(x, y))
        drawCircle(violet, 33f, Offset(x + 13, y + 23))
        drawCircle(Color(0xFF484283), 36f, Offset(x - 15, y + 41))
    }
    drawRect(violet, Offset(0f, 161f), Size(400f, 27f))

    val flight = Path().apply {
        moveTo(-4f, 22f)
        cubicTo(41f, 9f, 89f, 75f, 62f, 77f)
        cubicTo(26f, 77f, 95f, 43f, 122f, 46f)
    }
    drawPath(flight, shade, style = Stroke(1.5f, pathEffect = PathEffect.dashPathEffect(floatArrayOf(4f, 5f))))
    shape(Color.White) { moveTo(95f, 39f); lineTo(155f, 20f); lineTo(136f, 60f); close() }
    shape(shade) { moveTo(112f, 48f); lineTo(155f, 20f); lineTo(119f, 51f); lineTo(114f, 61f); close() }
    shape(lilac) { moveTo(114f, 61f); lineTo(119f, 51f); lineTo(125f, 54f); close() }
}
