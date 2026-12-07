/**
 * Reads the translated `error` text the KuraNAS server sends in a failed response
 * body (`{"error": "...", ...}`), or null when the body is empty, not JSON or has none.
 */
export function extractServerErrorMessage(bodyText) {
  if (!bodyText) return null;
  try {
    const payload = JSON.parse(bodyText);
    const serverMessage = typeof payload?.error === "string" ? payload.error.trim() : "";
    return serverMessage || null;
  } catch {
    return null;
  }
}

async function readBodyText(response) {
  try {
    if (typeof response.text === "function") return (await response.text()) || "";
    if (typeof response.json === "function") return JSON.stringify(await response.json());
  } catch {
    return "";
  }
  return "";
}

/**
 * Describes a non-2xx response for the user: the server's own translated message
 * when it sent one (e.g. the IP whitelist's 403 with the blocked address), otherwise
 * whatever describeWithoutServerMessage builds from the raw body text.
 */
export async function describeFailedResponse(response, describeWithoutServerMessage) {
  const bodyText = await readBodyText(response);
  return extractServerErrorMessage(bodyText) || describeWithoutServerMessage(bodyText);
}
