package com.kuranas.mobile.domain.error;

import org.json.JSONException;
import org.json.JSONObject;

public final class AppError {

    private static final String SERVER_ERROR_FIELD = "error";

    private final Type type;
    private final String message;
    private final Exception cause;
    private final String serverMessage;

    public AppError(Type type, String message) {
        this(type, message, null);
    }

    public AppError(Type type, String message, Exception cause) {
        this(type, message, cause, null);
    }

    private AppError(Type type, String message, Exception cause, String serverMessage) {
        this.type = type;
        this.message = message;
        this.cause = cause;
        this.serverMessage = serverMessage;
    }

    public Type getType() {
        return type;
    }

    public String getMessage() {
        return message;
    }

    public Exception getCause() {
        return cause;
    }

    /**
     * The message the server sent in its {@code {"error": "..."}} body, already
     * translated server-side and meant to be shown as-is; null when the body had none.
     */
    public String getServerMessage() {
        return serverMessage;
    }

    public boolean hasServerMessage() {
        return serverMessage != null;
    }

    public static AppError networkUnavailable(Exception cause) {
        return new AppError(Type.NETWORK_UNAVAILABLE, "Network unavailable", cause);
    }

    public static AppError timeout(Exception cause) {
        return new AppError(Type.TIMEOUT, "Request timed out", cause);
    }

    public static AppError serverError(int statusCode) {
        return new AppError(Type.SERVER_ERROR, "Server error: " + statusCode);
    }

    public static AppError invalidPayload(Exception cause) {
        return new AppError(Type.INVALID_PAYLOAD, "Invalid response data", cause);
    }

    public static AppError unknown(Exception cause) {
        return new AppError(Type.UNKNOWN, "An unexpected error occurred", cause);
    }

    public static AppError fromHttpResponse(int statusCode, Exception cause) {
        if (statusCode >= 500) {
            return serverError(statusCode);
        }
        if (statusCode == 401 || statusCode == 403) {
            return new AppError(Type.UNAUTHORIZED, "Unauthorized", cause);
        }
        if (statusCode == 404) {
            return new AppError(Type.SERVER_ERROR, "Not found");
        }
        return new AppError(Type.SERVER_ERROR, "HTTP " + statusCode, cause);
    }

    /**
     * Builds the error for a non-2xx response, keeping the server's translated
     * {@code error} message from the body when there is one.
     */
    public static AppError fromFailedResponse(int statusCode, String responseBody) {
        AppError statusError = fromHttpResponse(statusCode, null);
        return new AppError(statusError.type, statusError.message, statusError.cause, readServerMessage(responseBody));
    }

    private static String readServerMessage(String responseBody) {
        if (responseBody == null || responseBody.trim().isEmpty()) {
            return null;
        }
        try {
            String serverMessage = new JSONObject(responseBody).optString(SERVER_ERROR_FIELD, "").trim();
            return serverMessage.isEmpty() ? null : serverMessage;
        } catch (JSONException notJson) {
            return null;
        }
    }

    public enum Type {
        NETWORK_UNAVAILABLE,
        TIMEOUT,
        UNAUTHORIZED,
        SERVER_ERROR,
        INVALID_PAYLOAD,
        UNKNOWN
    }
}
