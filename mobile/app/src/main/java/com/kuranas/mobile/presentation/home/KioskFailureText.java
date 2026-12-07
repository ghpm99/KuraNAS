package com.kuranas.mobile.presentation.home;

import com.kuranas.mobile.domain.error.AppError;

/**
 * Picks the text a kiosk panel shows when a poll fails: the server's own
 * translated message when it sent one (a blocked IP gets "access denied" with
 * its address), a generic access-denied text for a 401/403 without a body,
 * and the offline text for everything else.
 */
final class KioskFailureText {

    private KioskFailureText() {
    }

    static String describe(AppError failure, String accessDeniedText, String offlineText) {
        if (failure.hasServerMessage()) {
            return failure.getServerMessage();
        }
        if (failure.getType() == AppError.Type.UNAUTHORIZED) {
            return accessDeniedText;
        }
        return offlineText;
    }
}
