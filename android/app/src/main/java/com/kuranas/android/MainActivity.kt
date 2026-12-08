package com.kuranas.android

import android.Manifest
import android.content.pm.PackageManager
import android.content.Intent
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.viewModels
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.core.content.ContextCompat
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.kuranas.android.core.server.ServerConnectionMonitor
import com.kuranas.android.feature.ingest.ui.IngestIntents
import com.kuranas.android.feature.transfers.ui.TransfersIntents
import com.kuranas.android.feature.settings.data.AppearanceRepository
import com.kuranas.android.feature.settings.ui.AppearanceViewModel
import com.kuranas.android.navigation.KuranasRoot
import com.kuranas.android.ui.theme.KuranasTheme
import dagger.hilt.android.AndroidEntryPoint
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import javax.inject.Inject

@AndroidEntryPoint
class MainActivity : ComponentActivity() {

    private val requestNotifications =
        registerForActivityResult(ActivityResultContracts.RequestPermission()) { /* nada a fazer */ }

    @Inject
    lateinit var appearanceRepository: AppearanceRepository

    @Inject
    lateinit var serverConnectionMonitor: ServerConnectionMonitor

    private var shouldOpenTransfers by mutableStateOf(false)
    private var requestedIngestUrl by mutableStateOf<String?>(null)

    private val appearanceViewModel: AppearanceViewModel by viewModels()

    override fun onStart() {
        super.onStart()
        appearanceViewModel.refresh()
        serverConnectionMonitor.start()
    }

    override fun onStop() {
        serverConnectionMonitor.stop()
        super.onStop()
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        if (TransfersIntents.requestsOpenTransfers(intent)) shouldOpenTransfers = true
        IngestIntents.requestedIngestUrl(intent)?.let { requestedIngestUrl = it }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        val initialAppearance = runBlocking { appearanceRepository.appearance.first() }
        ensureNotificationPermission()
        if (savedInstanceState == null) shouldOpenTransfers = TransfersIntents.requestsOpenTransfers(intent)
        if (savedInstanceState == null) requestedIngestUrl = IngestIntents.requestedIngestUrl(intent)
        setContent {
            val appearance by appearanceViewModel.appearance.collectAsStateWithLifecycle(initialAppearance)
            KuranasTheme(appearance) {
                KuranasRoot(
                    modifier = Modifier.fillMaxSize(),
                    shouldOpenTransfers = shouldOpenTransfers,
                    onOpenTransfersHandled = { shouldOpenTransfers = false },
                    requestedIngestUrl = requestedIngestUrl,
                    onIngestUrlHandled = { requestedIngestUrl = null },
                )
            }
        }
    }

    /**
     * minSdk 33 sempre exige POST_NOTIFICATIONS em runtime; sem ela o foreground service de
     * mídia não consegue exibir a notificação com os controles de reprodução.
     */
    private fun ensureNotificationPermission() {
        val granted = ContextCompat.checkSelfPermission(this, Manifest.permission.POST_NOTIFICATIONS) ==
            PackageManager.PERMISSION_GRANTED
        if (!granted) requestNotifications.launch(Manifest.permission.POST_NOTIFICATIONS)
    }
}
