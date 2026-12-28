package com.kuranas.android.feature.images.ui

import com.kuranas.android.feature.images.data.ImageLibraryItemDto
import org.junit.Assert.assertEquals
import org.junit.Test
import java.time.LocalDate

class ImageDayGroupsTest {

    private fun image(fileId: Int, takenAt: String?) = ImageLibraryItemDto(fileId = fileId, takenAt = takenAt)

    @Test
    fun `groups images by the day they were taken keeping the server order`() {
        val groups = groupImagesByDay(
            listOf(
                image(4, "2022-11-26T23:59:59Z"),
                image(3, "2022-11-26T00:00:00Z"),
                image(2, "2022-11-25T12:00:00Z"),
            ),
        )

        assertEquals(listOf(LocalDate.of(2022, 11, 26), LocalDate.of(2022, 11, 25)), groups.map { it.day })
        assertEquals(listOf(listOf(4, 3), listOf(2)), groups.map { group -> group.images.map { it.fileId } })
    }

    @Test
    fun `images without a valid date share the undated group`() {
        val groups = groupImagesByDay(listOf(image(2, null), image(1, "yesterday")))

        assertEquals(listOf<LocalDate?>(null), groups.map { it.day })
        assertEquals(listOf(2, 1), groups.single().images.map { it.fileId })
    }
}
