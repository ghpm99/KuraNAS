# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

The current Android client: Kotlin + Jetpack Compose (Material 3), `applicationId com.kuranas.android`. Standalone Gradle project (wrapper: Gradle 9.9.3, AGP 9.5 with built-in Kotlin 2.4). `minSdk 33`, `targetSdk 37`, `compileSdk 37.2`, JVM target 11. Supersedes the Java client in `../mobile`.

## Commands (`cd android`)

- `./gradlew :app:assembleDebug` — build the debug APK (debug `applicationId` is suffixed `.debug`).
- `./gradlew :app:testDebugUnitTest` — JVM unit tests.
- Single test: `./gradlew :app:testDebugUnitTest --tests "com.kuranas.android.*"`.

## Stack (`app/build.gradle.kts`, version catalog)

Hilt (DI, KSP), Retrofit 3 + OkHttp 5 + `kotlinx.serialization` (JSON), Coroutines, Media3 ExoPlayer (`exoplayer`, `ui`, `session`, `hls` — audio/video/HLS), DataStore (preferences + `security.crypto`), Coil 3, WorkManager, Navigation Compose. Tests: JUnit, MockK, Turbine, `okhttp mockwebserver`, coroutines-test.

## Architecture

- `core/{network,server,ui,discovery,client,paging}` — infrastructure.
- `feature/<name>/{data,ui}` — one ViewModel + Compose screen per screen. Features: `files`, `music` (also `playback`), `video`, `images`, `home`, `connection`, `search`, `documents`, `ingest`, `trash`, `diary`, `notifications`, `jobs`, `settings`, `transfers`, `cameraupload`.
- `navigation/` — bottom bar (Início, Arquivos, Fotos, Música, Vídeos, "Mais"), one graph per destination, `MoreEntry` lists the other ten screens; `ui/theme/`.

## Server selection is dynamic — there is no compile-time backend URL

This is the key thing to understand before touching networking (`core/network/NetworkModule.kt`):
- `core/server/ServerStore` persists the chosen server in DataStore (`ServerState`).
- `NetworkModule` installs an OkHttp **interceptor** (`provideServerInterceptor`) that, on every call, reads `ServerStore.serverUrl` and rewrites the request's `scheme`/`host`/`port`. Retrofit's `baseUrl` is a throwaway `http://localhost:8000/` placeholder.
- If no server is set (or the value is invalid), the interceptor **proceeds without rewriting and never throws** — throwing from an interceptor would crash the app.
- `core/discovery` finds servers on the LAN two ways at once: mDNS `_kuranas._tcp.` (`NsdDiscovery`) and a UDP broadcast of `KURANAS_DISCOVER` to port 19520 (`UdpDiscovery`). `ServerSearch` combines them (10 s cap) and only lists a candidate after `GET /api/v1/health` answers within 3 s (`core/server/ServerHealthChecker`). On startup `ServerReconnection` re-confirms the saved server and, if it is gone, searches again and saves the new address.

OkHttp timeouts: connect 30s, read/write 60s. `HttpLoggingInterceptor` logs bodies only when `BuildConfig.DEBUG`.

The shared API plumbing (`AppResult`, `SafeApiCall`, `PageDto`, `MimeType`) lives in `core/network/`; feature `data` layers build on it.

## Transfers and camera upload

- `feature/transfers`: queue persisted in Room (`KuranasDatabase`, `TransferEntity`/`TransferDao`) and executed by WorkManager (`UploadTransferWorker`, `DownloadTransferWorker`). Upload is chunked with SHA-256 (`ChunkedUploader`) and resumable; download streams to disk (`feature/files/data/download/StreamingDownloader`) with progress. Batch notifications and a foreground service (`data` sync) keep long transfers alive.
- Uploads start from the file picker in Files and from the share target (`ShareTargetActivity`, `SEND`/`SEND_MULTIPLE`).
- `feature/cameraupload`: periodic `CameraSyncWorker` scans MediaStore (`READ_MEDIA_IMAGES`/`READ_MEDIA_VIDEO`) and enqueues uploads; Wi-Fi-only and charging-only constraints come from `CameraUploadSettings`.

## User-facing text goes through i18n (mandatory)

No literal string may reach a Composable the user sees. Use `stringResource(R.string.key)` (and `pluralStringResource` / formatted args where needed); add the term to `app/src/main/res/values/strings.xml` (plus `values-en`, `values-pt-rBR` as locales are added — Android picks by device locale). The existing literal `Text("…")` call sites are debt to migrate as screens are touched. **Backend messages** (`AppResult` errors surfaced from `SafeApiCall`) are already translated server-side — display them as received; do **not** add a parallel `strings.xml` entry for them. So each screen mixes app-owned text (`strings.xml`) with server text (verbatim) — this "mix simples" is intentional. Full cross-app rule in the root `CLAUDE.md` → "No user-facing literal strings".
</content>
