package com.kuranas.mobile.infra.discovery;

import org.json.JSONException;
import org.json.JSONObject;

import java.io.BufferedReader;
import java.io.IOException;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.net.HttpURLConnection;
import java.net.URL;

public class ServerValidator {

    private static final int VALIDATION_TIMEOUT_MS = 3000;
    private static final String HEALTH_PATH = "/api/v1/health";
    private static final String HEALTH_SIGNATURE = "kuranas";

    public boolean validate(String candidateUrl) {
        HttpURLConnection connection = null;
        try {
            String url = candidateUrl + HEALTH_PATH;
            connection = (HttpURLConnection) new URL(url).openConnection();
            connection.setConnectTimeout(VALIDATION_TIMEOUT_MS);
            connection.setReadTimeout(VALIDATION_TIMEOUT_MS);
            connection.setRequestMethod("GET");

            int responseCode = connection.getResponseCode();
            InputStream bodyStream = responseCode == HttpURLConnection.HTTP_OK
                    ? connection.getInputStream()
                    : connection.getErrorStream();
            return isKuraNASHealthResponse(responseCode, readBody(bodyStream));
        } catch (Exception e) {
            return false;
        } finally {
            if (connection != null) {
                connection.disconnect();
            }
        }
    }

    /**
     * Tells whether a {@code /health} answer comes from a KuraNAS server: a 200 whose
     * body carries the KuraNAS signature, or the IP whitelist's 403 ({@code {"error", "ip"}}),
     * which proves the server is there and only this device is not allowed yet.
     */
    static boolean isKuraNASHealthResponse(int responseCode, String body) {
        if (responseCode == HttpURLConnection.HTTP_OK) {
            return body != null && body.toLowerCase().contains(HEALTH_SIGNATURE);
        }
        if (responseCode == HttpURLConnection.HTTP_FORBIDDEN) {
            return isWhitelistBlockBody(body);
        }
        return false;
    }

    private static boolean isWhitelistBlockBody(String body) {
        if (body == null || body.trim().isEmpty()) {
            return false;
        }
        try {
            JSONObject blockPayload = new JSONObject(body);
            return !blockPayload.optString("error", "").trim().isEmpty()
                    && !blockPayload.optString("ip", "").trim().isEmpty();
        } catch (JSONException notJson) {
            return false;
        }
    }

    private static String readBody(InputStream bodyStream) throws IOException {
        if (bodyStream == null) {
            return null;
        }
        BufferedReader reader = new BufferedReader(new InputStreamReader(bodyStream));
        try {
            StringBuilder body = new StringBuilder();
            String line;
            while ((line = reader.readLine()) != null) {
                body.append(line);
            }
            return body.toString();
        } finally {
            reader.close();
        }
    }
}
