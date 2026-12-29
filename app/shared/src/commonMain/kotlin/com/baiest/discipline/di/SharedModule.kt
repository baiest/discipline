package com.baiest.discipline.di

import com.baiest.discipline.service.ActivityLog
import com.baiest.discipline.service.AppClock
import com.baiest.discipline.service.DayService
import com.baiest.discipline.service.Engine
import com.baiest.discipline.service.HabitService
import com.baiest.discipline.service.SettingsService
import com.baiest.discipline.service.StatsService
import com.baiest.discipline.service.SystemAppClock
import com.baiest.discipline.service.TaskService
import com.baiest.discipline.data.SchedulingChanges
import org.koin.dsl.module

/** Shared services. The platform module must provide an AppDatabase. */
val sharedModule = module {
    single<AppClock> { SystemAppClock }
    single { SettingsService(get()) }
    single { ActivityLog(get()) }
    single { TaskService(get(), get(), get(), get()) }
    single { HabitService(get(), get(), get(), get()) }
    single { DayService(get(), get()) }
    single { StatsService(get(), get(), get()) }
    single { Engine(get(), get(), get(), get(), get(), get()) }
    single { SchedulingChanges(get()) }
}
