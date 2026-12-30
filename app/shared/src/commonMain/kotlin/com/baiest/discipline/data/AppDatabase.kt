package com.baiest.discipline.data

import androidx.room.ConstructedBy
import androidx.room.Database
import androidx.room.RoomDatabase
import androidx.room.RoomDatabaseConstructor
import androidx.room.immediateTransaction
import androidx.room.useWriterConnection

@Database(
    entities = [
        TaskEntity::class, TagEntity::class, TaskTagEntity::class, ProgressEntity::class,
        StatsEntity::class, MetaEntity::class, HydrationEntity::class, HabitSessionEntity::class,
        PomodoroEntity::class, DayEntity::class,
    ],
    version = 3,
    exportSchema = true,
)
@ConstructedBy(AppDatabaseConstructor::class)
abstract class AppDatabase : RoomDatabase() {
    abstract fun tasks(): TaskDao
    abstract fun tags(): TagDao
    abstract fun progress(): ProgressDao
    abstract fun stats(): StatsDao
    abstract fun meta(): MetaDao
    abstract fun habits(): HabitDao
    abstract fun days(): DayDao

    companion object {
        const val FILE_NAME = "discipline.db"
    }
}

// Room generates the actual implementations.
@Suppress("NO_ACTUAL_FOR_EXPECT", "KotlinNoActualForExpect")
expect object AppDatabaseConstructor : RoomDatabaseConstructor<AppDatabase> {
    override fun initialize(): AppDatabase
}

/** Runs [block] in a single write transaction. Call only from top-level service methods (no nesting). */
suspend fun <T> AppDatabase.tx(block: suspend () -> T): T =
    useWriterConnection { it.immediateTransaction { block() } }

/** Emits whenever a table that affects reminder timing changes (first emission = current state). */
class SchedulingChanges(private val db: AppDatabase) {
    fun flow(): kotlinx.coroutines.flow.Flow<Set<String>> =
        db.invalidationTracker.createFlow("tasks", "hydration", "habit_sessions", "pomodoro", "meta")
}
