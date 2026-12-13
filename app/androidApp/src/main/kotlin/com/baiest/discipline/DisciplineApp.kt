package com.baiest.discipline

import android.app.Application
import com.baiest.discipline.data.AppDatabase
import com.baiest.discipline.data.buildDatabase
import com.baiest.discipline.di.sharedModule
import org.koin.android.ext.koin.androidContext
import org.koin.core.context.startKoin
import org.koin.dsl.module

class DisciplineApp : Application() {
    override fun onCreate() {
        super.onCreate()
        startKoin {
            androidContext(this@DisciplineApp)
            modules(
                module { single<AppDatabase> { buildDatabase(get()) } },
                sharedModule,
            )
        }
    }
}
