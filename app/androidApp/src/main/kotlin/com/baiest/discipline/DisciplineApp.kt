package com.baiest.discipline

import android.app.Application
import com.baiest.discipline.data.AppDatabase
import com.baiest.discipline.data.buildDatabase
import com.baiest.discipline.di.sharedModule
import com.baiest.discipline.i18n.Strings
import com.baiest.discipline.reminders.AlarmScheduler
import com.baiest.discipline.reminders.Notifier
import com.baiest.discipline.reminders.ReminderSync
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import org.koin.android.ext.android.get
import org.koin.android.ext.koin.androidContext
import org.koin.core.context.startKoin
import org.koin.dsl.module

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
                    single { AlarmScheduler(get(), get(), get()) }
                    single { ReminderSync(get(), get()) }
                },
                sharedModule,
            )
        }
        get<Notifier>().createChannels()
        get<ReminderSync>().start(appScope)
    }
}
