package com.baiest.discipline.data

import androidx.room.Room
import androidx.sqlite.driver.bundled.BundledSQLiteDriver
import androidx.sqlite.execSQL
import kotlinx.coroutines.runBlocking
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import java.io.File
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull

class MigrationTest {

    /** Builds a v1 file from the exported schema, so the test uses exactly what is on users' phones. */
    private fun createV1(file: File, vararg inserts: String) {
        val schema = Json.parseToJsonElement(File("schemas/com.baiest.discipline.data.AppDatabase/1.json").readText())
            .jsonObject.getValue("database").jsonObject
        val connection = BundledSQLiteDriver().open(file.absolutePath)
        for (entity in schema.getValue("entities").jsonArray.map { it.jsonObject }) {
            val table = entity.getValue("tableName").jsonPrimitive.content
            val indices = entity["indices"]?.jsonArray.orEmpty().map { it.jsonObject }
            (listOf(entity) + indices).forEach {
                connection.execSQL(it.getValue("createSql").jsonPrimitive.content.replace("\${TABLE_NAME}", table))
            }
        }
        schema.getValue("setupQueries").jsonArray.forEach { connection.execSQL(it.jsonPrimitive.content) }
        inserts.forEach { connection.execSQL(it) }
        connection.execSQL("PRAGMA user_version = 1")
        connection.close()
    }

    @Test fun v1DataSurvives() = runBlocking {
        val file = File.createTempFile("discipline", ".db").apply { delete() }
        createV1(
            file,
            "INSERT INTO tasks (id, title, description, points, status, recurrence, nagCount, createdAt, updatedAt) VALUES (1, 'Leer', '', 20, 'PENDING', 'DAILY', 0, 5, 5)",
            "INSERT INTO progress (taskId, kind, subject, points, createdAt) VALUES (1, 'TASK', 'Leer', 20, 10), (NULL, 'POMODORO', '', 15, 11)",
            "INSERT INTO stats VALUES (1, 35, 35, 4, 9)",
            "INSERT INTO habit_sessions (type, name, time, durationMinutes, enabled) VALUES ('EXERCISE', 'Gym', '07:00', 20, 1)",
            "INSERT INTO pomodoro (totalBlocks, currentBlock, phase, phaseStartedAt, createdAt) VALUES (2, 1, 'FOCUS', 7, 7)",
        )
        val db = Room.databaseBuilder<AppDatabase>(file.absolutePath)
            .setDriver(BundledSQLiteDriver())
            .addMigrations(MIGRATION_1_2, MIGRATION_2_3)
            .build()
        try {
            assertEquals("Leer", db.tasks().get(1)?.title)
            assertEquals(listOf("TASK" to 1, "POMODORO" to 3), db.progress().between(0, 100).map { it.kind to it.amount })
            assertEquals(StatsEntity(points = 35, lifetimeXp = 35, streak = 4, bestStreak = 9), db.stats().get())
            assertEquals(0, db.habits().sessions().single().createdAt)
            assertNull(db.habits().sessions().single().pausedAt)
            assertEquals(PomodoroEntity(id = 1, totalBlocks = 2, phase = "FOCUS", phaseStartedAt = 7, createdAt = 7), db.habits().pomodoro())
            assertEquals(emptyList(), db.days().all())
        } finally {
            db.close()
            listOf("", "-wal", "-shm", ".lck").forEach { File(file.absolutePath + it).delete() }
        }
    }
}
