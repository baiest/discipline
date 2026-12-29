package com.baiest.discipline.data

import androidx.room.Dao
import androidx.room.Insert
import androidx.room.OnConflictStrategy
import androidx.room.Query
import androidx.room.Update
import androidx.room.Upsert
import kotlinx.coroutines.flow.Flow

@Dao
interface TaskDao {
    @Insert suspend fun insert(task: TaskEntity): Long
    @Update suspend fun update(task: TaskEntity)
    @Query("DELETE FROM tasks WHERE id = :id") suspend fun delete(id: Long)
    @Query("SELECT * FROM tasks WHERE id = :id") suspend fun get(id: Long): TaskEntity?

    /**
     * Everything the Today list shows: open tasks (no due date, or due before end of day) and the ones
     * done that day. One query on purpose: as two flows, a task being completed is briefly in both.
     */
    @Query(
        """SELECT * FROM tasks
           WHERE (status IN ('PENDING','OVERDUE') AND (dueAt IS NULL OR dueAt < :endOfDay))
              OR (status = 'DONE' AND completedAt >= :startOfDay AND completedAt < :endOfDay)
           ORDER BY dueAt IS NULL, dueAt ASC, id ASC"""
    )
    fun observeForDay(startOfDay: Long, endOfDay: Long): Flow<List<TaskEntity>>

    @Query(
        """SELECT * FROM tasks
           WHERE status IN ('PENDING','OVERDUE')
             AND (dueAt IS NULL OR dueAt < :endOfDay)
           ORDER BY dueAt IS NULL, dueAt ASC, id ASC"""
    )
    suspend fun openForDay(endOfDay: Long): List<TaskEntity>

    /** Every open task (any date, or none), soonest first; no-date tasks last. Backs the "all missions" list. */
    @Query("SELECT * FROM tasks WHERE status IN ('PENDING','OVERDUE') ORDER BY dueAt IS NULL, dueAt ASC, id ASC")
    fun observeAllOpen(): Flow<List<TaskEntity>>

    /**
     * How a day's tasks went. Unmet: dated tasks that counted for the day and were not done in it (still
     * open, given up that day, or finished only later). Undated tasks never count against a day.
     */
    @Query(
        """SELECT
             (SELECT COUNT(*) FROM tasks WHERE status = 'DONE' AND completedAt >= :start AND completedAt < :end) AS done,
             (SELECT COUNT(*) FROM tasks WHERE dueAt IS NOT NULL AND dueAt < :end AND createdAt < :end
                AND (status IN ('PENDING','OVERDUE')
                OR (status = 'DONE' AND completedAt >= :end)
                OR (status = 'FAILED' AND updatedAt >= :start AND updatedAt < :end))) AS unmet"""
    )
    fun observeDayCounts(start: Long, end: Long): Flow<DayTaskCounts>

    @Query(
        """SELECT
             (SELECT COUNT(*) FROM tasks WHERE status = 'DONE' AND completedAt >= :start AND completedAt < :end) AS done,
             (SELECT COUNT(*) FROM tasks WHERE dueAt IS NOT NULL AND dueAt < :end AND createdAt < :end
                AND (status IN ('PENDING','OVERDUE')
                OR (status = 'DONE' AND completedAt >= :end)
                OR (status = 'FAILED' AND updatedAt >= :start AND updatedAt < :end))) AS unmet"""
    )
    suspend fun dayCounts(start: Long, end: Long): DayTaskCounts

    @Query("SELECT * FROM tasks WHERE status IN ('PENDING','OVERDUE') AND dueAt >= :endOfDay ORDER BY dueAt ASC")
    fun observeUpcoming(endOfDay: Long): Flow<List<TaskEntity>>

    /** First reminder: due, pending, not yet reminded. */
    @Query("SELECT * FROM tasks WHERE status = 'PENDING' AND remindedAt IS NULL AND dueAt IS NOT NULL AND dueAt <= :now")
    suspend fun dueForReminder(now: Long): List<TaskEntity>

    /** Candidates for a nag (interval check happens in code because it depends on recurrence). */
    @Query("SELECT * FROM tasks WHERE status = 'PENDING' AND remindedAt IS NOT NULL AND nagCount < :maxNags")
    suspend fun nagCandidates(maxNags: Int): List<TaskEntity>

    @Query("SELECT MIN(dueAt) FROM tasks WHERE status = 'PENDING' AND remindedAt IS NULL AND dueAt IS NOT NULL")
    suspend fun nextUnremindedDue(): Long?

    /** Recurring tasks past due and already reminded (for the morning nag). */
    @Query("SELECT * FROM tasks WHERE status = 'PENDING' AND recurrence != 'NONE' AND dueAt < :now AND remindedAt IS NOT NULL")
    suspend fun stalledRecurring(now: Long): List<TaskEntity>

    @Query("SELECT * FROM tasks WHERE status = 'PENDING' AND dueAt IS NOT NULL AND dueAt < :now")
    suspend fun pendingPastDue(now: Long): List<TaskEntity>

    @Query("SELECT * FROM tasks WHERE status = 'OVERDUE' OR (status = 'FAILED' AND recurrence != 'NONE')")
    suspend fun revivable(): List<TaskEntity>

    @Query("SELECT COUNT(*) FROM tasks WHERE status = 'DONE'")
    suspend fun countAllDone(): Int

    @Query("SELECT * FROM tasks ORDER BY id")
    suspend fun all(): List<TaskEntity>
}

data class DayTaskCounts(val done: Int, val unmet: Int)

@Dao
interface TagDao {
    @Insert(onConflict = OnConflictStrategy.IGNORE) suspend fun insert(tag: TagEntity): Long
    @Query("SELECT * FROM tags WHERE name = :name") suspend fun byName(name: String): TagEntity?
    @Query("SELECT * FROM tags ORDER BY name") fun observeAll(): Flow<List<TagEntity>>
    @Query("DELETE FROM tags WHERE name = :name") suspend fun deleteByName(name: String)
    @Insert(onConflict = OnConflictStrategy.IGNORE) suspend fun link(link: TaskTagEntity)
    @Query("DELETE FROM task_tags WHERE taskId = :taskId") suspend fun unlinkAll(taskId: Long)
    @Query("SELECT t.name FROM tags t JOIN task_tags tt ON tt.tagId = t.id WHERE tt.taskId = :taskId ORDER BY t.name")
    suspend fun namesFor(taskId: Long): List<String>
    @Query("SELECT tt.taskId AS taskId, t.name AS name FROM task_tags tt JOIN tags t ON t.id = tt.tagId")
    fun observeTaskTagNames(): Flow<List<TaskTagName>>
}

data class TaskTagName(val taskId: Long, val name: String)

@Dao
interface ProgressDao {
    @Insert suspend fun insert(p: ProgressEntity): Long
    @Query("SELECT * FROM progress WHERE createdAt >= :from ORDER BY createdAt")
    fun observeSince(from: Long): Flow<List<ProgressEntity>>
    @Query("SELECT * FROM progress WHERE createdAt >= :from AND createdAt < :to")
    suspend fun between(from: Long, to: Long): List<ProgressEntity>
    @Query("SELECT COUNT(*) FROM progress WHERE kind = :kind")
    suspend fun countKind(kind: String): Int
    @Query("SELECT COUNT(*) FROM progress WHERE kind = :kind AND createdAt >= :from AND createdAt < :to")
    suspend fun countKindBetween(kind: String, from: Long, to: Long): Int
    @Query("SELECT * FROM progress WHERE kind = :kind AND createdAt >= :from ORDER BY createdAt DESC, id DESC LIMIT 1")
    suspend fun latestOfKind(kind: String, from: Long): ProgressEntity?
    @Query("DELETE FROM progress WHERE id = :id")
    suspend fun delete(id: Long)
}

@Dao
interface DayDao {
    @Upsert suspend fun upsert(day: DayEntity)
    @Insert(onConflict = OnConflictStrategy.IGNORE) suspend fun insertIfMissing(day: DayEntity)
    @Query("SELECT * FROM days ORDER BY date") fun observeAll(): Flow<List<DayEntity>>
    @Query("SELECT * FROM days ORDER BY date") suspend fun all(): List<DayEntity>
}

@Dao
interface StatsDao {
    @Query("SELECT * FROM stats WHERE id = 1") suspend fun get(): StatsEntity?
    @Query("SELECT * FROM stats WHERE id = 1") fun observe(): Flow<StatsEntity?>
    @Upsert suspend fun upsert(stats: StatsEntity)
}

@Dao
interface MetaDao {
    @Query("SELECT value FROM meta WHERE `key` = :key") suspend fun get(key: String): String?
    @Upsert suspend fun put(entry: MetaEntity)
    @Query("SELECT * FROM meta") fun observeAll(): Flow<List<MetaEntity>>
    @Query("SELECT * FROM meta") suspend fun all(): List<MetaEntity>
}

@Dao
interface HabitDao {
    @Query("SELECT * FROM hydration WHERE id = 1") suspend fun hydration(): HydrationEntity?
    @Query("SELECT * FROM hydration WHERE id = 1") fun observeHydration(): Flow<HydrationEntity?>
    @Upsert suspend fun upsertHydration(h: HydrationEntity)

    @Insert suspend fun insertSession(s: HabitSessionEntity): Long
    @Update suspend fun updateSession(s: HabitSessionEntity)
    @Query("DELETE FROM habit_sessions WHERE id = :id") suspend fun deleteSession(id: Long)
    @Query("SELECT * FROM habit_sessions WHERE id = :id") suspend fun session(id: Long): HabitSessionEntity?
    @Query("SELECT * FROM habit_sessions WHERE type = :type AND name = :name") suspend fun sessionByName(type: String, name: String): HabitSessionEntity?
    @Query("SELECT * FROM habit_sessions ORDER BY time") fun observeSessions(): Flow<List<HabitSessionEntity>>
    @Query("SELECT * FROM habit_sessions") suspend fun sessions(): List<HabitSessionEntity>

    @Insert suspend fun insertPomodoro(p: PomodoroEntity): Long
    @Update suspend fun updatePomodoro(p: PomodoroEntity)
    @Query("DELETE FROM pomodoro") suspend fun clearPomodoro()
    @Query("SELECT * FROM pomodoro ORDER BY id DESC LIMIT 1") suspend fun pomodoro(): PomodoroEntity?
    @Query("SELECT * FROM pomodoro ORDER BY id DESC LIMIT 1") fun observePomodoro(): Flow<PomodoroEntity?>
}
