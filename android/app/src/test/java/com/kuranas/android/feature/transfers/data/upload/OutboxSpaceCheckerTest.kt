package com.kuranas.android.feature.transfers.data.upload

import org.junit.Assert.assertEquals
import org.junit.Assert.assertThrows
import org.junit.Test
import java.io.File

class OutboxSpaceCheckerTest {

    private val margin = 100L
    private val directory = File("outbox")

    private fun checkerWithFreeSpace(freeBytes: Long) = OutboxSpaceChecker({ freeBytes }, margin)

    @Test
    fun `passes when free space exceeds size plus margin`() {
        checkerWithFreeSpace(1_000).requireRoomFor("a.bin", 500, directory)
    }

    @Test
    fun `passes when free space is exactly size plus margin`() {
        checkerWithFreeSpace(600).requireRoomFor("a.bin", 500, directory)
    }

    @Test
    fun `fails reporting name required and available when space is short`() {
        val failure = assertThrows(InsufficientDeviceSpaceException::class.java) {
            checkerWithFreeSpace(599).requireRoomFor("a.bin", 500, directory)
        }

        assertEquals("a.bin", failure.fileName)
        assertEquals(600L, failure.requiredBytes)
        assertEquals(599L, failure.availableBytes)
    }

    @Test
    fun `unknown size never blocks`() {
        checkerWithFreeSpace(0).requireRoomFor("a.bin", -1, directory)
        checkerWithFreeSpace(0).requireRoomFor("a.bin", 0, directory)
    }
}
