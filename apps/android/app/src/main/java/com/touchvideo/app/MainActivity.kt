package com.touchvideo.app

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.viewModels
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import com.touchvideo.app.account.AccountRepository
import com.touchvideo.app.account.AccountViewModel
import com.touchvideo.app.account.createAccountApi
import com.touchvideo.app.session.DeviceSessionStore
import com.touchvideo.app.ui.AccountScreen

class MainActivity : ComponentActivity() {
    private val account by viewModels<AccountViewModel> {
        viewModelFactory {
            initializer {
                AccountViewModel(AccountRepository(createAccountApi(), DeviceSessionStore(application)))
            }
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        setContent { AccountScreen(account) }
    }
}
