package com.touchvideo.app.ui

import org.junit.Assert.assertEquals
import org.junit.Test

class AuthorPreviewTest {
    @Test fun subSecondClipKeepsMilliseconds() {
        assertEquals("0.000 / 0.757 秒", playbackTime(0, 757))
        assertEquals("0.076 / 0.757 秒", playbackTime(76, 757))
        assertEquals("0.001 / 0.001 秒", playbackTime(1, 1))
    }

    @Test fun longerClipsUseWholeSecondsAndBoundPosition() {
        assertEquals("0 / 1 秒", playbackTime(-1, 1000))
        assertEquals("6 / 9 秒", playbackTime(6200, 9056))
        assertEquals("9 / 9 秒", playbackTime(10000, 9056))
    }
}
