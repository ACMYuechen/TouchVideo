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
import com.touchvideo.app.video.DraftStore
import com.touchvideo.app.video.UploadRepository
import com.touchvideo.app.video.UploadViewModel
import com.touchvideo.app.video.createUploadApi

class MainActivity : ComponentActivity() {
    private val account by viewModels<AccountViewModel> {
        viewModelFactory {
            initializer {
                AccountViewModel(AccountRepository(createAccountApi(), DeviceSessionStore(application)))
            }
        }
    }

    private val uploads by viewModels<UploadViewModel> {
        viewModelFactory {
            initializer {
                val drafts = DraftStore(application.noBackupFilesDir.resolve("uploads"))
                UploadViewModel(UploadRepository(createUploadApi(), DeviceSessionStore(application), drafts))
            }
        }
    }

    override fun onStop() {
        if (!isChangingConfigurations) {
            uploads.closePlayer()
            uploads.cancelTransfer()
        }
        super.onStop()
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        setContent { AccountScreen(account, uploads) }
    }
}
