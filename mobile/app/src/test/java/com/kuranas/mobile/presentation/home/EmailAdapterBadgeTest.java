package com.kuranas.mobile.presentation.home;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertNull;

import com.kuranas.mobile.R;
import com.kuranas.mobile.domain.model.EmailItem;

import org.junit.Test;

public class EmailAdapterBadgeTest {

    private static EmailItem email(String importance, String verdict, String status) {
        return new EmailItem("", "a@x.com", "assunto", "", "", importance, verdict, "", status);
    }

    @Test
    public void prefilteredSpamShowsTheSpamBadgeAndTheWarningMarker() {
        EmailItem spam = email("", "", "prefiltered_spam");

        assertEquals("KIOSK_SPAM", EmailAdapter.badgeKeyOf(spam));
        assertEquals(R.color.warning, EmailAdapter.markerColor(spam));
    }

    @Test
    public void highImportanceLegitimateShowsTheImportantBadge() {
        EmailItem important = email("high", "legitimate", "analyzed");

        assertEquals("KIOSK_IMPORTANCE_HIGH", EmailAdapter.badgeKeyOf(important));
        assertEquals(R.color.accent, EmailAdapter.markerColor(important));
    }

    @Test
    public void flaggedMessagesNeverShowTheImportantBadge() {
        assertNull(EmailAdapter.badgeKeyOf(email("high", "suspicious", "analyzed")));
        assertEquals(R.color.error, EmailAdapter.markerColor(email("high", "malicious", "analyzed")));
    }

    @Test
    public void plainMessageHasNoBadge() {
        EmailItem plain = email("normal", "legitimate", "analyzed");

        assertNull(EmailAdapter.badgeKeyOf(plain));
        assertEquals(R.color.surface, EmailAdapter.markerColor(plain));
    }
}
