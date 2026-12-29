package com.baiest.discipline

import android.app.Application
import com.baiest.discipline.data.AppDatabase
import com.baiest.discipline.data.buildDatabase
import com.baiest.discipline.di.sharedModule
import com.baiest.discipline.i18n.Strings
import com.baiest.discipline.reminders.AlarmScheduler
import com.baiest.discipline.reminders.Notifier
import com.baiest.discipline.reminders.ReminderSync
import com.baiest.discipline.reminders.Speaker
import com.baiest.discipline.ui.theme.ThemePrefs
import com.baiest.discipline.update.Updater
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import org.koin.android.ext.android.get
import org.koin.android.ext.koin.androidContext
import org.koin.core.context.startKoin
import org.koin.core.module.dsl.viewModel
import org.koin.dsl.module
import com.baiest.discipline.ui.habits.HabitsViewModel
import com.baiest.discipline.ui.pomodoro.PomodoroViewModel
import com.baiest.discipline.ui.habits.SessionTimerViewModel
import com.baiest.discipline.ui.progress.ProgressViewModel
import com.baiest.discipline.ui.settings.SettingsViewModel
import com.baiest.discipline.ui.today.TodayViewModel

class DisciplineApp : Application() {
    /** Lives as long as the process; used for background sync, never for UI work. */
    val appScope = CoroutineScope(SupervisorJob() + Dispatchers.Default)

    override fun onCreate() {
        super.onCreate()
        startKoin {
            androidContext(this@DisciplineApp)
            modules(
                module {
                    single<AppDatabase> { buildDatabase(get()) }
                    single { Strings(get()) }
                    single { Notifier(get(), get()) }
                    single { Speaker(get()) }
                    single { ThemePrefs(get()) }
                    single { AlarmScheduler(get(), get(), get(), get(), get()) }
                    single { ReminderSync(get(), get()) }
                    single { Updater(get(), appScope) }
                    viewModel { TodayViewModel(get(), get(), get(), get(), get()) }
                    viewModel { HabitsViewModel(get(), get()) }
                    viewModel { PomodoroViewModel(get(), get()) }
                    viewModel { SessionTimerViewModel(get(), get()) }
                    viewModel { ProgressViewModel(get()) }
                    viewModel { SettingsViewModel(get()) }
                },
                sharedModule,
            )
        }
        get<Notifier>().createChannels()
        get<ReminderSync>().start(appScope)
    }
}
