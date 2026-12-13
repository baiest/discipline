package com.baiest.discipline.update

import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.PackageInstaller
import android.net.Uri
import android.os.Build
import android.provider.Settings
import android.util.Log
import androidx.core.content.pm.PackageInfoCompat
import com.baiest.discipline.BuildConfig
import com.baiest.discipline.domain.AppVersion
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import java.io.File
import java.net.HttpURLConnection
import java.net.URL
import java.util.concurrent.TimeUnit

/** A release on GitHub newer than the installed build. */
data class AppRelease(val version: String, val code: Int, val notes: String, val apkUrl: String, val size: Long)

enum class UpdateError { NETWORK, BAD_APK, INSTALL }

sealed interface UpdateState {
    data object Idle : UpdateState
    data object Checking : UpdateState
    data object UpToDate : UpdateState
    data class Available(val release: AppRelease) : UpdateState
    data class Downloading(val release: AppRelease, val progress: Float) : UpdateState
    /** Android needs "install unknown apps" for this app before it can install the APK. */
    data class NeedsPermission(val release: AppRelease) : UpdateState
    data class Installing(val release: AppRelease) : UpdateState
    data class Failed(val error: UpdateError, val release: AppRelease?) : UpdateState
}

/**
 * Self-update from GitHub Releases: the newest non-draft, non-prerelease release whose tag is
 * `app-vX.Y.Z` and that carries an `.apk` asset. Releases are uploaded by hand; every APK must be
 * signed with the same key, otherwise Android refuses to install it over the current app.
 */
class Updater(private val context: Context, private val scope: CoroutineScope) {
    private val _state = MutableStateFlow<UpdateState>(UpdateState.Idle)
    val state: StateFlow<UpdateState> = _state.asStateFlow()

    private val prefs = context.getSharedPreferences("updater", Context.MODE_PRIVATE)
    private val json = Json { ignoreUnknownKeys = true }
    private val dir get() = File(context.cacheDir, "updates")
    private var job: Job? = null

    val currentCode: Int get() = AppVersion.code(BuildConfig.VERSION_NAME) ?: 0

    /** Automatic check, at most once a day and only in release builds. */
    fun checkIfDue() {
        if (BuildConfig.DEBUG) return
        val last = prefs.getLong(KEY_LAST_CHECK, 0)
        if (System.currentTimeMillis() - last < TimeUnit.HOURS.toMillis(20)) return
        check(manual = false)
    }

    fun check(manual: Boolean = true) {
        if (job?.isActive == true) return
        job = scope.launch {
            if (manual) _state.value = UpdateState.Checking
            val result = runCatching { withContext(Dispatchers.IO) { latestRelease() } }
                .onFailure { Log.w(TAG, "check failed", it) }
            prefs.edit().putLong(KEY_LAST_CHECK, System.currentTimeMillis()).apply()
            val release = result.getOrNull()
            _state.value = when {
                result.isFailure -> if (manual) UpdateState.Failed(UpdateError.NETWORK, null) else UpdateState.Idle
                release != null && release.code > currentCode -> UpdateState.Available(release)
                manual -> UpdateState.UpToDate
                else -> UpdateState.Idle
            }
            if (_state.value !is UpdateState.Available) dir.deleteRecursively()
        }
    }

    /** Back from the "install unknown apps" screen: carry on if the user allowed it. */
    fun onResume() {
        val s = _state.value
        if (s is UpdateState.NeedsPermission && canInstall()) install(s.release) else checkIfDue()
    }

    private fun canInstall() =
        Build.VERSION.SDK_INT < Build.VERSION_CODES.O || context.packageManager.canRequestPackageInstalls()

    fun dismiss() {
        job?.cancel()
        _state.value = UpdateState.Idle
    }

    /** Downloads the APK, checks it is really an update of this app, then hands it to the installer. */
    fun install(release: AppRelease) {
        if (job?.isActive == true) return
        if (!canInstall()) {
            _state.value = UpdateState.NeedsPermission(release)
            return
        }
        job = scope.launch {
            _state.value = UpdateState.Downloading(release, 0f)
            val apk = runCatching { withContext(Dispatchers.IO) { download(release) } }.getOrElse {
                Log.w(TAG, "download failed", it)
                _state.value = UpdateState.Failed(UpdateError.NETWORK, release)
                return@launch
            }
            if (!isUpdateOfThisApp(apk, release)) {
                apk.delete()
                _state.value = UpdateState.Failed(UpdateError.BAD_APK, release)
                return@launch
            }
            _state.value = UpdateState.Installing(release)
            runCatching { withContext(Dispatchers.IO) { commit(apk) } }
                .onFailure {
                    Log.w(TAG, "install failed", it)
                    _state.value = UpdateState.Failed(UpdateError.INSTALL, release)
                }
        }
    }

    /** Settings screen where the user allows this app to install APKs. */
    fun installPermissionIntent(): Intent =
        Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES, Uri.parse("package:${context.packageName}"))
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)

    /** Called by [InstallReceiver] when the system installer gives up or the user cancels. */
    internal fun onInstallFailed() {
        val release = (_state.value as? UpdateState.Installing)?.release
        _state.value = UpdateState.Failed(UpdateError.INSTALL, release)
    }

    private fun latestRelease(): AppRelease? {
        val url = URL("https://api.github.com/repos/${BuildConfig.GITHUB_REPO}/releases?per_page=30")
        val conn = (url.openConnection() as HttpURLConnection).apply {
            connectTimeout = 15_000
            readTimeout = 15_000
            setRequestProperty("Accept", "application/vnd.github+json")
            setRequestProperty("X-GitHub-Api-Version", "2022-11-28")
        }
        try {
            if (conn.responseCode != HttpURLConnection.HTTP_OK) error("GitHub HTTP ${conn.responseCode}")
            val releases = json.decodeFromString<List<GhRelease>>(conn.inputStream.bufferedReader().use { it.readText() })
            return releases.asSequence()
                .filter { !it.draft && !it.prerelease }
                .mapNotNull { r ->
                    val version = AppVersion.fromTag(r.tag, BuildConfig.RELEASE_TAG_PREFIX) ?: return@mapNotNull null
                    val asset = r.assets.firstOrNull { it.name.endsWith(".apk", ignoreCase = true) } ?: return@mapNotNull null
                    AppRelease(version, AppVersion.code(version)!!, r.body.orEmpty().trim(), asset.url, asset.size)
                }
                .maxByOrNull { it.code }
        } finally {
            conn.disconnect()
        }
    }

    private fun download(release: AppRelease): File {
        dir.deleteRecursively()
        dir.mkdirs()
        val target = File(dir, "discipline-${release.version}.apk")
        // GitHub redirects asset downloads to its CDN (https → https, followed automatically).
        val conn = (URL(release.apkUrl).openConnection() as HttpURLConnection).apply {
            connectTimeout = 15_000
            readTimeout = 30_000
            instanceFollowRedirects = true
        }
        try {
            if (conn.responseCode != HttpURLConnection.HTTP_OK) error("Download HTTP ${conn.responseCode}")
            val total = conn.contentLengthLong.takeIf { it > 0 } ?: release.size
            conn.inputStream.use { input ->
                target.outputStream().use { output ->
                    val buffer = ByteArray(64 * 1024)
                    var done = 0L
                    while (true) {
                        val n = input.read(buffer)
                        if (n < 0) break
                        output.write(buffer, 0, n)
                        done += n
                        if (total > 0) _state.value = UpdateState.Downloading(release, (done.toFloat() / total).coerceIn(0f, 1f))
                    }
                }
            }
        } finally {
            conn.disconnect()
        }
        return target
    }

    private fun isUpdateOfThisApp(apk: File, release: AppRelease): Boolean {
        val info = context.packageManager.getPackageArchiveInfo(apk.path, 0) ?: return false
        return info.packageName == context.packageName &&
            PackageInfoCompat.getLongVersionCode(info) == release.code.toLong() &&
            release.code > currentCode
    }

    private fun commit(apk: File) {
        val installer = context.packageManager.packageInstaller
        val params = PackageInstaller.SessionParams(PackageInstaller.SessionParams.MODE_FULL_INSTALL).apply {
            setAppPackageName(context.packageName)
            setSize(apk.length())
        }
        val id = installer.createSession(params)
        installer.openSession(id).use { session ->
            apk.inputStream().use { input ->
                session.openWrite("update.apk", 0, apk.length()).use { out ->
                    input.copyTo(out)
                    session.fsync(out)
                }
            }
            val flags = PendingIntent.FLAG_UPDATE_CURRENT or
                (if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) PendingIntent.FLAG_MUTABLE else 0)
            val callback = PendingIntent.getBroadcast(context, id, Intent(context, InstallReceiver::class.java), flags)
            session.commit(callback.intentSender)
        }
    }

    private companion object {
        const val KEY_LAST_CHECK = "last_check"
        const val TAG = "Updater"
    }
}

@Serializable
private data class GhRelease(
    @SerialName("tag_name") val tag: String,
    val body: String? = null,
    val draft: Boolean = false,
    val prerelease: Boolean = false,
    val assets: List<GhAsset> = emptyList(),
)

@Serializable
private data class GhAsset(
    val name: String,
    @SerialName("browser_download_url") val url: String,
    val size: Long = 0,
)

