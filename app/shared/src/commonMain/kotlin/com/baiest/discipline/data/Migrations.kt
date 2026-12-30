package com.baiest.discipline.data

import androidx.room.migration.Migration
import androidx.sqlite.SQLiteConnection
import androidx.sqlite.execSQL

/**
 * v2 replaces XP with constancy. Additive only: the old points columns stay (unused) so nobody's
 * data is rewritten. Pomodoro blocks used to be derived from points (5 per block); they get their own column.
 */
val MIGRATION_1_2 = object : Migration(1, 2) {
    override fun migrate(connection: SQLiteConnection) {
        connection.execSQL("CREATE TABLE IF NOT EXISTS `days` (`date` TEXT NOT NULL, `done` REAL NOT NULL, `total` INTEGER NOT NULL, PRIMARY KEY(`date`))")
        connection.execSQL("ALTER TABLE `progress` ADD COLUMN `amount` INTEGER NOT NULL DEFAULT 1")
        connection.execSQL("UPDATE `progress` SET `amount` = `points` / 5 WHERE `kind` = 'POMODORO'")
        connection.execSQL("ALTER TABLE `habit_sessions` ADD COLUMN `createdAt` INTEGER NOT NULL DEFAULT 0")
    }
}

/** v3 lets the session and pomodoro timers be paused. */
val MIGRATION_2_3 = object : Migration(2, 3) {
    override fun migrate(connection: SQLiteConnection) {
        connection.execSQL("ALTER TABLE `habit_sessions` ADD COLUMN `pausedAt` INTEGER")
        connection.execSQL("ALTER TABLE `pomodoro` ADD COLUMN `pausedAt` INTEGER")
    }
}
