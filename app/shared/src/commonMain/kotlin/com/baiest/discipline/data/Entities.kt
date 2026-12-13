package com.baiest.discipline.data

import androidx.room.Entity
import androidx.room.ForeignKey
import androidx.room.Index
import androidx.room.PrimaryKey

// All instants are epoch milliseconds UTC. Enums are stored by name.

@Entity(tableName = "tasks", indices = [Index("status"), Index("dueAt")])
data class TaskEntity(
    @PrimaryKey(autoGenerate = true) val id: Long = 0,
    val title: String,
    val description: String = "",
    val points: Int = 10,
    val status: String = "PENDING",
    val recurrence: String = "NONE",
    val dueAt: Long? = null,
    val completedAt: Long? = null,
    val remindedAt: Long? = null,
    val nagCount: Int = 0,
    val undoExpiresAt: Long? = null,
    /** Id of the occurrence created when this recurring task was completed (deleted on undo). */
    val nextOccurrenceId: Long? = null,
    val createdAt: Long,
    val updatedAt: Long,
)

@Entity(tableName = "tags", indices = [Index(value = ["name"], unique = true)])
data class TagEntity(
    @PrimaryKey(autoGenerate = true) val id: Long = 0,
    val name: String,
    val color: String = "",
)

@Entity(
    tableName = "task_tags",
    primaryKeys = ["taskId", "tagId"],
    foreignKeys = [
        ForeignKey(TaskEntity::class, ["id"], ["taskId"], onDelete = ForeignKey.CASCADE),
        ForeignKey(TagEntity::class, ["id"], ["tagId"], onDelete = ForeignKey.CASCADE),
    ],
    indices = [Index("tagId")],
)
data class TaskTagEntity(val taskId: Long, val tagId: Long)

/** Immutable log of every points change. */
@Entity(
    tableName = "progress",
    foreignKeys = [ForeignKey(TaskEntity::class, ["id"], ["taskId"], onDelete = ForeignKey.SET_NULL)],
    indices = [Index("taskId"), Index("createdAt")],
)
data class ProgressEntity(
    @PrimaryKey(autoGenerate = true) val id: Long = 0,
    val taskId: Long? = null,
    val kind: String,
    /** What the entry refers to (task title, session name…); never localized text. Meaning comes from [kind]. */
    val subject: String = "",
    val points: Int,
    val createdAt: Long,
)

/** Single row (id = 1): the local player. */
@Entity(tableName = "stats")
data class StatsEntity(
    @PrimaryKey val id: Int = 1,
    val points: Int = 0,
    val lifetimeXp: Int = 0,
    val streak: Int = 0,
    val bestStreak: Int = 0,
)

/** Key/value store for settings and "last run" markers of daily jobs. */
@Entity(tableName = "meta")
data class MetaEntity(@PrimaryKey val key: String, val value: String)

/** Single row (id = 1). */
@Entity(tableName = "hydration")
data class HydrationEntity(
    @PrimaryKey val id: Int = 1,
    val dailyGoal: Int = 0,
    val currentCount: Int = 0,
    val lastResetDate: String = "",
    val bonusPaidDate: String = "",
    val nextRemindAt: Long? = null,
)

/** Exercise or reading slot (type = HabitType name). */
@Entity(tableName = "habit_sessions", indices = [Index(value = ["type", "name"], unique = true)])
data class HabitSessionEntity(
    @PrimaryKey(autoGenerate = true) val id: Long = 0,
    val type: String,
    val name: String,
    val time: String,
    val durationMinutes: Int,
    val enabled: Boolean = true,
    val nextRemindAt: Long? = null,
    val lastRemindedAt: Long? = null,
    val startedAt: Long? = null,
    val lastCompletedAt: Long? = null,
)

@Entity(tableName = "pomodoro")
data class PomodoroEntity(
    @PrimaryKey(autoGenerate = true) val id: Long = 0,
    val totalBlocks: Int,
    val currentBlock: Int = 1,
    val phase: String = "WAITING",
    val phaseStartedAt: Long,
    val createdAt: Long,
)

/** Task with its tag names, for lists. */
data class TaskWithTags(
    val task: TaskEntity,
    val tags: List<String>,
)
