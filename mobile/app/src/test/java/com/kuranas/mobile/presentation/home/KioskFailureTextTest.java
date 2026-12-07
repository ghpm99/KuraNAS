package com.kuranas.mobile.presentation.home;

import static org.junit.Assert.assertEquals;

import com.kuranas.mobile.domain.error.AppError;

import org.junit.Test;

public class KioskFailureTextTest {

    private static final String ACCESS_DENIED = "access-denied";
    private static final String OFFLINE = "offline";

    @Test
    public void showsTheServerMessageAsIsWhenTheServerSentOne() {
        AppError blocked = AppError.fromFailedResponse(403,
                "{\"error\":\"Acesso negado: o IP 192.168.0.40 nao esta na lista\",\"ip\":\"192.168.0.40\"}");

        assertEquals("Acesso negado: o IP 192.168.0.40 nao esta na lista",
                KioskFailureText.describe(blocked, ACCESS_DENIED, OFFLINE));
    }

    @Test
    public void fallsBackToTheAccessDeniedTextForA403WithoutBody() {
        AppError blocked = AppError.fromFailedResponse(403, null);

        assertEquals(ACCESS_DENIED, KioskFailureText.describe(blocked, ACCESS_DENIED, OFFLINE));
    }

    @Test
    public void showsOfflineForNetworkAndOtherFailures() {
        assertEquals(OFFLINE, KioskFailureText.describe(
                AppError.networkUnavailable(new Exception("down")), ACCESS_DENIED, OFFLINE));
        assertEquals(OFFLINE, KioskFailureText.describe(
                AppError.fromFailedResponse(502, "<html>bad gateway</html>"), ACCESS_DENIED, OFFLINE));
    }
}
