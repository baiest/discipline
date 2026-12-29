package com.baiest.discipline.service

import com.baiest.discipline.data.AppDatabase
import com.baiest.discipline.data.TagEntity
import com.baiest.discipline.data.TaskEntity
import com.baiest.discipline.data.TaskTagEntity
import com.baiest.discipline.data.TaskWithTags
import com.baiest.discipline.data.tx
import com.baiest.discipline.domain.Limits
import com.baiest.discipline.domain.ProgressKind
import com.baiest.discipline.domain.Recurrence
import com.baiest.discipline.domain.Rules
import com.baiest.discipline.domain.TaskStatus
import com.baiest.discipline.domain.ValidationError
import com.baiest.discipline.domain.validate
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.map
import kotlinx.datetime.Instant
import kotlin.time.Duration.Companion.minutes

class TaskService(
    private val db: AppDatabase,
    private val log: ActivityLog,
    private val settings: SettingsService,
    private val clock: AppClock,
) {
    private val dao get() = db.tasks()

    /** Today's list by time, undated last: open and already done. */
    fun observeToday(): Flow<List<TaskWithTags>> {
        val now = clock.now()
        val tz = clock.zone()
        val start = Rules.startOfDay(now, tz).toEpochMilliseconds()
        val end = Rules.endOfDay(now, tz).toEpochMilliseconds()
        return combine(dao.observeForDay(start, end), db.tags().observeTaskTagNames()) { tasks, links ->
            val byTask = links.groupBy({ it.taskId }, { it.name })
            tasks.map { TaskWithTags(it, byTask[it.id].orEmpty()) }
        }
    }

    fun observeUpcoming(): Flow<List<TaskEntity>> =
        dao.observeUpcoming(Rules.endOfDay(clock.now(), clock.zone()).toEpochMilliseconds())

    /** All open tasks with their tags, for the "all missions" screen. */
    fun observeAllOpen(): Flow<List<TaskWithTags>> =
        combine(dao.observeAllOpen(), db.tags().observeTaskTagNames()) { tasks, links ->
            val byTask = links.groupBy({ it.taskId }, { it.name })
            tasks.map { TaskWithTags(it, byTask[it.id].orEmpty()) }
        }

    suspend fun get(id: Long): TaskEntity? = dao.get(id)

    fun observeTags(): Flow<List<String>> = db.tags().observeAll().map { tags -> tags.map { it.name } }

    suspend fun tagsFor(id: Long): List<String> = db.tags().namesFor(id)

    suspend fun create(
        title: String,
        dueAt: Instant?,
        recurrence: Recurrence,
        tags: List<String> = emptyList(),
        description: String = "",
    ): Long {
        val clean = title.trim()
        validate(clean.isNotEmpty(), ValidationError.EMPTY_TITLE)
        val now = clock.now().toEpochMilliseconds()
        return db.tx {
            val id = dao.insert(
                TaskEntity(
                    title = clean, description = description,
                    recurrence = recurrence.name, dueAt = dueAt?.toEpochMilliseconds(),
                    createdAt = now, updatedAt = now,
                )
            )
            setTagsInTx(id, tags)
            id
        }
    }

    suspend fun update(id: Long, title: String, dueAt: Instant?, recurrence: Recurrence, tags: List<String>) {
        validate(title.isNotBlank(), ValidationError.EMPTY_TITLE)
        db.tx {
            val t = dao.get(id) ?: return@tx
            val dueChanged = t.dueAt != dueAt?.toEpochMilliseconds()
            dao.update(
                t.copy(
                    title = title.trim(), recurrence = recurrence.name,
                    dueAt = dueAt?.toEpochMilliseconds(),
                    remindedAt = if (dueChanged) null else t.remindedAt,
                    nagCount = if (dueChanged) 0 else t.nagCount,
                    updatedAt = clock.now().toEpochMilliseconds(),
                )
            )
            setTagsInTx(id, tags)
        }
    }

    private suspend fun setTagsInTx(taskId: Long, tags: List<String>) {
        db.tags().unlinkAll(taskId)
        tags.map { it.trim().removePrefix("#").lowercase() }.filter { it.isNotEmpty() }.distinct().forEach { name ->
            val tagId = db.tags().byName(name)?.id ?: db.tags().insert(TagEntity(name = name))
            db.tags().link(TaskTagEntity(taskId, tagId))
        }
    }

    /**
     * Completes a task from any status except DONE. Opens the undo window and, for recurring
     * tasks, creates the next occurrence. Returns false when there was nothing to complete.
     */
    suspend fun complete(id: Long): Boolean {
        val s = settings.get()
        val now = clock.now()
        val tz = clock.zone()
        return db.tx {
            val t = dao.get(id) ?: return@tx false
            if (t.status == TaskStatus.DONE.name) return@tx false
            val recurrence = Recurrence.valueOf(t.recurrence)
            var nextId: Long? = null
            if (recurrence.isRecurring) {
                val prevDue = t.dueAt?.let { Instant.fromEpochMilliseconds(it) }
                val next = Rules.nextOccurrence(prevDue, recurrence, now, tz)
                nextId = dao.insert(
                    t.copy(
                        id = 0, status = TaskStatus.PENDING.name, dueAt = next.toEpochMilliseconds(),
                        completedAt = null, remindedAt = null, nagCount = 0, undoExpiresAt = null,
                        nextOccurrenceId = null, createdAt = now.toEpochMilliseconds(), updatedAt = now.toEpochMilliseconds(),
                    )
                )
                db.tags().namesFor(t.id).forEach { name ->
                    db.tags().byName(name)?.let { tag -> db.tags().link(TaskTagEntity(nextId, tag.id)) }
                }
            }
            dao.update(
                t.copy(
                    status = TaskStatus.DONE.name,
                    completedAt = now.toEpochMilliseconds(),
                    undoExpiresAt = (now + s.undoMinutes.minutes).toEpochMilliseconds(),
                    nextOccurrenceId = nextId,
                    updatedAt = now.toEpochMilliseconds(),
                )
            )
            log.record(ProgressKind.TASK, t.title, now, t.id)
            true
        }
    }

    /** Reopens a task completed within the undo window; also removes the occurrence it spawned. */
    suspend fun undo(id: Long, ignoreWindow: Boolean = false): Boolean {
        val now = clock.now()
        return db.tx {
            val t = dao.get(id) ?: return@tx false
            if (t.status != TaskStatus.DONE.name) return@tx false
            val expires = t.undoExpiresAt
            if (!ignoreWindow && (expires == null || now.toEpochMilliseconds() > expires)) return@tx false
            t.nextOccurrenceId?.let { dao.delete(it) }
            dao.update(
                t.copy(
                    status = TaskStatus.PENDING.name, completedAt = null, undoExpiresAt = null,
                    remindedAt = null, nagCount = 0, nextOccurrenceId = null, updatedAt = now.toEpochMilliseconds(),
                )
            )
            log.record(ProgressKind.UNDO, t.title, now, t.id)
            true
        }
    }

    /** "Ahora no puedo": pending → failed; counts as not done today. */
    suspend fun fail(id: Long) {
        db.tx {
            val t = dao.get(id) ?: return@tx
            if (t.status != TaskStatus.PENDING.name && t.status != TaskStatus.OVERDUE.name) return@tx
            dao.update(t.copy(status = TaskStatus.FAILED.name, updatedAt = clock.now().toEpochMilliseconds()))
        }
    }

    suspend fun snooze(id: Long, minutes: Int = Limits.SNOOZE_MINUTES) {
        val now = clock.now()
        db.tx {
            val t = dao.get(id) ?: return@tx
            dao.update(
                t.copy(
                    status = TaskStatus.PENDING.name,
                    dueAt = (now + minutes.minutes).toEpochMilliseconds(),
                    remindedAt = null, nagCount = 0, updatedAt = now.toEpochMilliseconds(),
                )
            )
        }
    }

    suspend fun delete(id: Long) {
        db.tx { dao.delete(id) }
    }
}
