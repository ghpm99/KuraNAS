package com.kuranas.android.feature.images.ui

import com.kuranas.android.feature.images.data.ImageLibraryItemDto
import java.time.LocalDate
import java.time.OffsetDateTime
import java.time.ZoneOffset
import java.time.format.DateTimeParseException

data class ImageDayGroup(
    val day: LocalDate?,
    val images: List<ImageLibraryItemDto>,
)

fun groupImagesByDay(images: List<ImageLibraryItemDto>): List<ImageDayGroup> =
    images.groupBy { it.takenDay() }.map { (day, imagesOfDay) -> ImageDayGroup(day, imagesOfDay) }

private fun ImageLibraryItemDto.takenDay(): LocalDate? = takenAt?.let { takenAtText ->
    try {
        OffsetDateTime.parse(takenAtText).withOffsetSameInstant(ZoneOffset.UTC).toLocalDate()
    } catch (_: DateTimeParseException) {
        null
    }
}
