# Discipline Quest — mobile app (local-first)

Gamified, offline-first replacement for the Flutter app in `../mobile`. All data lives on the
phone (SQLite via Room); reminders and nags run locally. No server or Telegram needed.

## Layout

| Module | What lives there |
|--------|------------------|
| `shared/` (Kotlin Multiplatform) | Domain rules, Room DB, services, reminder engine. `commonMain` has no `android.*` imports, so iOS later = add a target. |
| `androidApp/` | Compose UI, alarms/notifications, updater, (later) home-screen widget. |
| `design/stitch/` | Screens generated in Stitch (source of truth for the UI). |

Key shared types:
- `domain/Rules.kt`: pure business rules ported from the Go bot (recurrence, nag levels, quiet hours, streak, penalties, levels).
- `service/TaskService`, `HabitService`, `StatsService`, `SettingsService`: what the UI calls.
- `service/Engine`: replaces the Go scheduler jobs. The platform calls `tick()` when an alarm fires, shows the returned `Notice`s, then schedules one exact alarm at `nextWakeAt()`.

Reminders (`androidApp/reminders/`):
- `AlarmScheduler` keeps exactly one exact alarm armed at `Engine.nextWakeAt()`; `AlarmReceiver` runs `Engine.tick()`, posts the notices and re-arms.
- `ActionReceiver` handles notification buttons (done / snooze / can't, drink / snooze, start / skip session, next pomodoro block) without opening the app.
- `SystemEventReceiver` re-arms after reboot, app update, clock or timezone change. `ReminderSync` re-arms on DB changes while the process is alive.
- Debug builds show a "Probar recordatorio en 1 min" button to exercise the full loop.

UI (`androidApp/ui/`, Compose + Material 3):
- Bottom nav: Hoy · Hábitos · Progreso · Ajustes, plus a full-screen Pomodoro route. Screens follow `design/stitch/`.
- One ViewModel per screen, registered in Koin. Each re-queries on `currentDate()` so "today" never goes stale after midnight.
- `ui/theme/Theme.kt` holds the Stitch palette; `ui/components/` holds the shared cards, pills, rings and bars.

Translations (no hardcoded user-facing text):
- `shared` never builds strings. The engine returns `Notice(message = Message.TaskNag(level, name, title, variant), …)`; validation fails with `ValidationException(ValidationError.X)`; achievements are ids; progress rows store `kind` + `subject` (task title or session name), never a sentence.
- `androidApp/i18n/Strings` is the only place that turns those into text, using `res/values/strings.xml` (Spanish is the default locale). Phrasing variants are `string-array`s, counts are `plurals`.
- To add a language, copy `res/values/strings.xml` to `res/values-<lang>/strings.xml` and translate it. Keep the names and the `%N$` placeholders. No code changes are needed.
- New text goes in `strings.xml`. Never put user-facing string literals in Kotlin.

Behavior changes vs. the Go bot (intentional bug fixes):
- Undo deletes the next occurrence a recurring task created, and revokes today's chest.
- Undo rows never count as completions for the streak or stats.
- Hydration goal bonus is paid once per day (Go paid it on every glass after the goal).
- Stats count pomodoro and reading by `ProgressKind`, not by parsing descriptions.

## Build & test

Requires JDK 17+ (Android Studio's bundled JBR works) and the Android SDK (`local.properties`).

```bash
./gradlew :shared:jvmTest :shared:testDebugUnitTest   # business rules + DB-backed service tests
./gradlew :androidApp:assembleDebug                    # debug APK
```

The `jvm()` target in `shared` exists only to run service tests against an in-memory Room DB on the host.
