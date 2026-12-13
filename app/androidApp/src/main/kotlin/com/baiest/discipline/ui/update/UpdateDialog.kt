package com.baiest.discipline.ui.update

import android.text.format.Formatter
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.baiest.discipline.R
import com.baiest.discipline.ui.theme.Quest
import com.baiest.discipline.update.AppRelease
import com.baiest.discipline.update.UpdateError
import com.baiest.discipline.update.UpdateState
import com.baiest.discipline.update.Updater
import org.koin.compose.koinInject

/** App-wide dialog for an available update; shown for every state that has a release attached. */
@Composable
fun UpdateDialog(updater: Updater = koinInject()) {
    val state by updater.state.collectAsState()
    val context = LocalContext.current
    val release: AppRelease = when (val s = state) {
        is UpdateState.Available -> s.release
        is UpdateState.Downloading -> s.release
        is UpdateState.NeedsPermission -> s.release
        is UpdateState.Installing -> s.release
        is UpdateState.Failed -> s.release ?: return
        else -> return
    }
    val busy = state is UpdateState.Downloading || state is UpdateState.Installing

    AlertDialog(
        onDismissRequest = { if (!busy) updater.dismiss() },
        containerColor = Quest.Surface,
        titleContentColor = Quest.Text,
        textContentColor = Quest.Text,
        title = { Text(stringResource(R.string.update_title, release.version)) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
                when (val s = state) {
                    is UpdateState.Downloading -> {
                        LinearProgressIndicator(
                            progress = { s.progress },
                            modifier = Modifier.fillMaxWidth(),
                            color = Quest.Xp,
                            trackColor = Quest.SurfaceHigh,
                        )
                        Text(stringResource(R.string.update_downloading, (s.progress * 100).toInt()), color = Quest.TextMuted)
                    }
                    is UpdateState.Installing -> Text(stringResource(R.string.update_installing), color = Quest.TextMuted)
                    is UpdateState.NeedsPermission -> Text(stringResource(R.string.update_permission))
                    is UpdateState.Failed -> Text(
                        stringResource(
                            when (s.error) {
                                UpdateError.NETWORK -> R.string.update_error_network
                                UpdateError.BAD_APK -> R.string.update_error_bad_apk
                                UpdateError.INSTALL -> R.string.update_error_install
                            },
                        ),
                        color = Quest.Rescue,
                    )
                    else -> {
                        Text(
                            release.notes.ifBlank { stringResource(R.string.update_body_default) },
                            modifier = Modifier.heightIn(max = 280.dp).verticalScroll(rememberScrollState()),
                        )
                        if (release.size > 0) {
                            Text(
                                stringResource(R.string.update_size, Formatter.formatShortFileSize(context, release.size)),
                                style = MaterialTheme.typography.bodySmall,
                                color = Quest.TextMuted,
                            )
                        }
                    }
                }
            }
        },
        confirmButton = {
            when (state) {
                is UpdateState.Available -> UpdateButton(stringResource(R.string.update_now)) { updater.install(release) }
                is UpdateState.NeedsPermission ->
                    UpdateButton(stringResource(R.string.update_permission_button)) { context.startActivity(updater.installPermissionIntent()) }
                is UpdateState.Failed -> UpdateButton(stringResource(R.string.update_retry)) { updater.install(release) }
                else -> Unit
            }
        },
        dismissButton = {
            if (!busy) {
                TextButton(updater::dismiss) {
                    Text(stringResource(if (state is UpdateState.Available) R.string.update_later else R.string.update_close))
                }
            }
        },
    )
}

@Composable
private fun UpdateButton(label: String, onClick: () -> Unit) {
    Button(onClick, colors = ButtonDefaults.buttonColors(containerColor = Quest.Xp, contentColor = Quest.Text)) { Text(label) }
}
