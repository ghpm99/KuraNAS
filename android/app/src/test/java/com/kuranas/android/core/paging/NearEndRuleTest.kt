package com.kuranas.android.core.paging

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class NearEndRuleTest {
    @Test
    fun `last visible item within the prefetch distance is near the end`() {
        assertTrue(isNearEndOfList(lastVisibleIndex = 40, totalItemsCount = 50))
        assertTrue(isNearEndOfList(lastVisibleIndex = 49, totalItemsCount = 50))
    }

    @Test
    fun `last visible item far from the end is not near the end`() {
        assertFalse(isNearEndOfList(lastVisibleIndex = 10, totalItemsCount = 50))
    }

    @Test
    fun `short list is always near the end`() {
        assertTrue(isNearEndOfList(lastVisibleIndex = 0, totalItemsCount = 3))
    }
}
