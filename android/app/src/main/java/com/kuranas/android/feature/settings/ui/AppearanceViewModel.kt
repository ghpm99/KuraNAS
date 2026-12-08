package com.kuranas.android.feature.settings.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kuranas.android.feature.settings.data.AppearancePreferences
import com.kuranas.android.feature.settings.data.AppearanceRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.launch
import javax.inject.Inject

@HiltViewModel
class AppearanceViewModel @Inject constructor(
    private val repository: AppearanceRepository,
) : ViewModel() {

    val appearance: Flow<AppearancePreferences> = repository.appearance

    fun refresh() {
        viewModelScope.launch { repository.refresh() }
    }
}
