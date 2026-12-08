package com.kuranas.android.feature.settings.data

import com.kuranas.android.core.network.safeApiCall
import com.kuranas.android.core.server.ServerStore
import dagger.Binds
import dagger.Module
import dagger.Provides
import dagger.hilt.InstallIn
import dagger.hilt.components.SingletonComponent
import kotlinx.coroutines.flow.first
import javax.inject.Singleton

@Module
@InstallIn(SingletonComponent::class)
abstract class AppearanceBindingsModule {

    @Binds
    abstract fun bindAppearanceCache(cache: DataStoreAppearanceCache): AppearanceCache

    @Binds
    abstract fun bindPlayerPreferencesCache(cache: DataStorePlayerPreferencesCache): PlayerPreferencesCache
}

@Module
@InstallIn(SingletonComponent::class)
object AppearanceModule {

    @Provides
    @Singleton
    fun provideAppearanceRepository(
        cache: AppearanceCache,
        playerCache: PlayerPreferencesCache,
        serverStore: ServerStore,
        configApi: ConfigApi,
    ): AppearanceRepository = AppearanceRepository(
        cache = cache,
        playerCache = playerCache,
        hasServer = { serverStore.serverUrl.first() != null },
        fetchSettings = { safeApiCall { configApi.getSettings() } },
    )
}
