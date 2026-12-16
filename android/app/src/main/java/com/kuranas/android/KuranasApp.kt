package com.kuranas.android

import android.app.Application
import androidx.hilt.work.HiltWorkerFactory
import androidx.work.Configuration
import coil3.ImageLoader
import coil3.PlatformContext
import coil3.SingletonImageLoader
import coil3.disk.DiskCache
import coil3.memory.MemoryCache
import com.kuranas.android.core.network.AndroidNetworkErrorTexts
import com.kuranas.android.core.network.NetworkErrorTextsRegistry
import com.kuranas.android.feature.cameraupload.data.CameraUploadStartup
import dagger.hilt.android.HiltAndroidApp
import javax.inject.Inject
import okio.Path.Companion.toOkioPath

@HiltAndroidApp
class KuranasApp : Application(), SingletonImageLoader.Factory, Configuration.Provider {

    @Inject
    lateinit var hiltWorkerFactory: HiltWorkerFactory

    @Inject
    lateinit var cameraUploadStartup: CameraUploadStartup

    @Inject
    lateinit var networkErrorTexts: AndroidNetworkErrorTexts

    override fun onCreate() {
        super.onCreate()
        NetworkErrorTextsRegistry.install(networkErrorTexts)
        cameraUploadStartup.reapplySchedule()
    }

    override val workManagerConfiguration: Configuration
        get() = Configuration.Builder()
            .setWorkerFactory(hiltWorkerFactory)
            .build()

    override fun newImageLoader(context: PlatformContext): ImageLoader =
        ImageLoader.Builder(context)
            .memoryCache {
                MemoryCache.Builder()
                    .maxSizePercent(context, 0.25)
                    .build()
            }
            .diskCache {
                DiskCache.Builder()
                    .directory(cacheDir.resolve("image_cache").toOkioPath())
                    .maxSizePercent(0.02)
                    .build()
            }
            .build()
}
