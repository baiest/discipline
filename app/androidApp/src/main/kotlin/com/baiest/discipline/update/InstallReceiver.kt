package com.baiest.discipline.update

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.pm.PackageInstaller
import android.util.Log
import androidx.core.content.IntentCompat
import org.koin.core.context.GlobalContext

/** Result of a PackageInstaller session started by [Updater]. */
class InstallReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        when (val status = intent.getIntExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_FAILURE)) {
            PackageInstaller.STATUS_PENDING_USER_ACTION -> {
                // The system asks the user to confirm the update.
                IntentCompat.getParcelableExtra(intent, Intent.EXTRA_INTENT, Intent::class.java)
                    ?.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                    ?.let(context::startActivity)
            }
            PackageInstaller.STATUS_SUCCESS -> Unit // The process is replaced; MY_PACKAGE_REPLACED re-arms alarms.
            else -> {
                Log.w("Updater", "install failed: status=$status")
                GlobalContext.getOrNull()?.get<Updater>()?.onInstallFailed()
            }
        }
    }
}
