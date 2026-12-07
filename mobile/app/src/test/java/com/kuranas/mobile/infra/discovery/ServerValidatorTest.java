package com.kuranas.mobile.infra.discovery;

import org.junit.Test;

import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertTrue;

public class ServerValidatorTest {

    @Test
    public void validateReturnsFalseForUnreachableHost() {
        ServerValidator validator = new ServerValidator();
        boolean result = validator.validate("http://192.0.2.1:8000");
        assertFalse(result);
    }

    @Test
    public void validateReturnsFalseForInvalidUrl() {
        ServerValidator validator = new ServerValidator();
        boolean result = validator.validate("not-a-valid-url");
        assertFalse(result);
    }

    @Test
    public void validateReturnsFalseForEmptyUrl() {
        ServerValidator validator = new ServerValidator();
        boolean result = validator.validate("");
        assertFalse(result);
    }

    @Test
    public void healthWithTheKuraNASSignatureIsAccepted() {
        assertTrue(ServerValidator.isKuraNASHealthResponse(200, "{\"service\":\"kuranas\",\"status\":\"ok\"}"));
    }

    @Test
    public void healthWithoutTheSignatureIsRejected() {
        assertFalse(ServerValidator.isKuraNASHealthResponse(200, "{\"status\":\"ok\"}"));
        assertFalse(ServerValidator.isKuraNASHealthResponse(200, null));
    }

    @Test
    public void whitelistBlockIsAcceptedSoTheBlockedPanelReachesTheScreenWithTheServerMessage() {
        String blockBody = "{\"error\":\"Acesso negado: o IP 172.21.13.211 nao esta na lista\",\"ip\":\"172.21.13.211\"}";

        assertTrue(ServerValidator.isKuraNASHealthResponse(403, blockBody));
    }

    @Test
    public void forbiddenWithoutTheWhitelistShapeIsRejected() {
        assertFalse(ServerValidator.isKuraNASHealthResponse(403, null));
        assertFalse(ServerValidator.isKuraNASHealthResponse(403, "  "));
        assertFalse(ServerValidator.isKuraNASHealthResponse(403, "<html>Forbidden</html>"));
        assertFalse(ServerValidator.isKuraNASHealthResponse(403, "{\"error\":\"forbidden\"}"));
        assertFalse(ServerValidator.isKuraNASHealthResponse(403, "{\"ip\":\"10.0.0.2\"}"));
    }

    @Test
    public void otherStatusesAreRejected() {
        assertFalse(ServerValidator.isKuraNASHealthResponse(404, "kuranas"));
        assertFalse(ServerValidator.isKuraNASHealthResponse(500, "{\"error\":\"x\",\"ip\":\"1.2.3.4\"}"));
    }
}
