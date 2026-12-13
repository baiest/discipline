package com.baiest.discipline.domain

import kotlin.random.Random

/**
 * Spanish copy, ported from the Go bot's Spanish locale TOML files (internal/messages/locales/es).
 * Placeholders: {n} = user name, {t} = task title, {c} = count, {p} = points.
 */
object Copy {
    private val gentle = listOf(
        "⏰ {n}, ¿todavía no empezaste «{t}»? El tiempo corre.",
        "👀 {n}... «{t}» está ahí esperándote.",
        "📌 {n}, pusiste esta tarea por algo. «{t}» — ve a hacerla.",
        "🔔 Oye {n}, «{t}» no se va a hacer sola.",
        "🤔 {n}, no has tocado «{t}» todavía. ¿Todo bien?",
        "💭 {n}, recuerda por qué agregaste «{t}». Esa razón sigue existiendo.",
        "🙃 {n}, pequeño check-in — «{t}» sigue pendiente.",
    )
    private val pressure = listOf(
        "😒 {n}, «{t}» sigue sin hacerse. ¿Qué pasa?",
        "⚡ {n}, dijiste que harías «{t}». ¿Fue una mentira que te contaste?",
        "😐 {n}... «{t}». Sigue. Sin. Hacerse.",
        "🫵 {n}, sigues esquivando «{t}». Eso es un patrón. Cámbialo.",
        "💀 {n}, la procrastinación tiene un costo. «{t}» lleva demasiado tiempo ignorada.",
        "😤 {n}, esto ya cansa. «{t}» — hazla de una vez.",
        "📉 {n}, cada hora que ignoras «{t}» se siente más difícil. Empieza ya.",
    )
    private val aggressive = listOf(
        "🔥 {n}, ¿qué está pasando?! «{t}» SIGUE pendiente.",
        "😠 {n}, estás evitando activamente «{t}» y los dos lo sabemos.",
        "💢 {n}, no voy a fingir que esto está bien. Haz «{t}». Ya.",
        "🤦 {n}, esto es doloroso de ver. «{t}» no es tan difícil.",
        "😡 {n}, deja de poner excusas y termina «{t}».",
        "⛔ {n}, te estás saboteando ignorando «{t}».",
        "🚨 {n}, estás a punto de dejar que «{t}» venza. ¿Es eso lo que quieres?",
    )
    private val savage = listOf(
        "💀 {n}, esto es vergonzoso. «{t}» lleva demasiado tiempo ignorada.",
        "🪦 {n}, tu disciplina está en soporte vital. Haz «{t}» o admite que no lo harás.",
        "😤 {n}, tu yo del futuro va a estar furioso contigo por culpa de «{t}».",
        "🧨 {n}, esta es tu ÚLTIMA oportunidad antes de que «{t}» venza.",
        "🫠 {n}, te has rendido con «{t}». Demuéstrame que me equivoco. Ahora.",
        "😮‍💨 {n}, te lo he recordado una y otra vez. «{t}» sigue ahí. Haz algo.",
        "🔴 {n}, un recordatorio más ignorado y «{t}» vence.",
    )
    private val morningNag = listOf(
        "🌅 Buenos días {n}. «{t}» sigue pendiente desde ayer. Hoy es el día.",
        "☀️ {n}, nueva mañana, mismo pendiente: «{t}». Sin excusas.",
        "🔔 {n}, arrancamos el día con «{t}» en la lista. Ciérrala hoy.",
        "🌄 Otro día, {n}. «{t}» no se va a hacer sola. Empieza cuando puedas.",
        "⏰ {n}, recordatorio matutino: «{t}» sigue esperando. Dale.",
    )
    private val overdue = listOf(
        "☠️ {n}, se acabó. Ignoraste «{t}» demasiadas veces. Ahora es una misión de rescate — sigue en tu lista.",
        "🪦 Game over por ahora, {n}. «{t}» quedó vencida. Todavía está ahí esperando.",
        "😤 {n}, ya no te voy a molestar con «{t}». Aún puedes hacerla — tú decides.",
        "🔕 Bien {n}, mensaje recibido. «{t}» está vencida. La pelota está en tu cancha.",
    )
    private val morningWithTasks = listOf(
        "☀️ ¡Buenos días, {n}! Tienes {c} misión(es) esperando — ¡a darle!",
        "🌅 ¡Despierta, {n}! {c} misión(es) en el tablero. Elige una y empieza. 🚀",
        "⚡ ¡Buenos días, {n}! {c} misión(es) te esperan. Cada una es un voto por quien quieres ser. 🏆",
        "🔥 ¡Arriba, {n}! {c} misión(es) hoy. La disciplina le gana al talento. 💯",
    )
    private val morningNoTasks = listOf(
        "☀️ ¡Buenos días, {n}! Tu lista está limpia 🎉 Agrega un nuevo reto.",
        "✨ ¡Buenos días, {n}! Lista en cero. Gran comienzo 💪",
    )
    private val nightWithPending = listOf(
        "🌙 ¡Buenas noches, {n}! Hoy ganaste {p} XP 🏆 Quedan {c} misión(es); mañana es otra oportunidad. 😴",
        "🌙 Hora de descansar, {n}. +{p} XP hoy 💪 Aún tienes {c} misión(es). Recarga y vuelve más fuerte. 🔋",
    )
    private val nightNoPending = listOf(
        "🌙 ¡Lo aplastaste hoy, {n}! {p} XP y todas las misiones listas 🎉 Descansa.",
        "🌙 ¡Día perfecto, {n}! {p} XP en el banco y lista limpia 🌟 Dulces sueños.",
    )
    private val nightNothing = listOf(
        "🌙 ¡Buenas noches, {n}! Mañana es un lienzo nuevo. Descansa y vuelve a ganar XP 💪",
        "🌙 Toda gran racha empieza en algún lugar, {n}. Mañana das el primer paso 🚀",
    )
    private val celebrations = listOf("¡Vamos! 🔥", "¡Imparable! ⚡", "¡Eso es! 💪", "¡Crack! 🏆", "¡Así se hace! 🎯")

    private fun fill(template: String, name: String, title: String = "", count: Int = 0, points: Int = 0): String =
        template.replace("{n}", name.ifBlank { "Campeón" })
            .replace("{t}", title)
            .replace("{c}", count.toString())
            .replace("{p}", points.toString())

    private fun <T> List<T>.pick(random: Random): T = this[random.nextInt(size)]

    fun scolding(level: Int, name: String, title: String, random: Random = Random.Default): String {
        val pool = when (level) { 0 -> gentle; 1 -> pressure; 2 -> aggressive; else -> savage }
        return fill(pool.pick(random), name, title)
    }

    fun taskOverdue(name: String, title: String, random: Random = Random.Default) = fill(overdue.pick(random), name, title)
    fun morningNag(name: String, title: String, random: Random = Random.Default) = fill(morningNag.pick(random), name, title)
    fun taskDue(title: String, points: Int) = "⏰ Es hora: «$title» · +$points XP te esperan"

    fun goodMorning(name: String, pending: Int, random: Random = Random.Default) =
        if (pending > 0) fill(morningWithTasks.pick(random), name, count = pending)
        else fill(morningNoTasks.pick(random), name)

    fun goodNight(name: String, pending: Int, todayPoints: Int, random: Random = Random.Default) = when {
        pending > 0 -> fill(nightWithPending.pick(random), name, count = pending, points = todayPoints)
        todayPoints > 0 -> fill(nightNoPending.pick(random), name, points = todayPoints)
        else -> fill(nightNothing.pick(random), name)
    }

    fun dailySummary(pending: Int) =
        if (pending == 0) "Sin misiones pendientes. ¡Día libre para conquistar algo nuevo!"
        else "Tienes $pending misión(es) para hoy. ¡A por ellas!"

    fun weeklyReport(weekXp: Int, streak: Int, done: Int, pending: Int) =
        "📊 Tu semana: +$weekXp XP · 🔥 $streak días · ✅ $done misiones · ⏳ $pending pendientes"

    fun hydration(current: Int, goal: Int) = "💧 Hora de hidratarte · Vaso ${current + 1}/$goal"
    fun exerciseReminder(name: String, minutes: Int) = "🏃 Hora de ejercitar ($name) · $minutes min · +${Limits.EXERCISE_POINTS} XP"
    fun readingReminder(name: String, minutes: Int) = "📖 Hora de leer ($name) · $minutes min · +${Limits.READING_POINTS} XP"
    fun habitDone(label: String, minutes: Int, points: Int) = "🎉 ¡$label completado! $minutes min listos · +$points XP"
    fun pomodoroBreak(block: Int, total: Int) = "☕ ¡Descanso! Bloque $block/$total listo. ${Limits.POMODORO_BREAK_MINUTES} min, te lo ganaste."
    fun pomodoroNext(block: Int, total: Int) = "🍅 Bloque $block/$total listo para empezar. ¿Le damos?"
    fun pomodoroDone(blocks: Int, points: Int) = "🎉 ¡Sesión completa! $blocks bloques · +$points XP"
    fun celebration(random: Random = Random.Default) = celebrations.pick(random)
}
