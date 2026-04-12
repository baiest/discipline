package messages

import (
	"embed"
	"log"
	"os"
	"strings"

	"github.com/BurntSushi/toml"
)

//go:embed locales
var localeFS embed.FS

// loc is the package-level locale loaded once at init time.
var loc locale

type locale struct {
	Buttons     buttonsLocale
	Errors      errorsLocale
	Tasks       tasksLocale
	Addtask     addtaskLocale
	Deltask     deltaskLocale
	Done        doneLocale
	Fail        failLocale
	Start       startLocale
	Status      statusLocale
	Report      reportLocale
	Greeting    greetingLocale
	Nag         nagLocale
	Hydration   hydrationLocale
	Exercise    exerciseLocale
	ExerciseCmd exerciseCmdLocale
	Reading     readingLocale
	ReadingCmd  readingCmdLocale
	Pomodoro    pomodoroLocale
	Water       waterLocale
	Link        linkLocale
}

type buttonsLocale struct {
	Done            string `toml:"done"`
	CantDoNow       string `toml:"cant_do_now"`
	Undo            string `toml:"undo"`
	Cancel          string `toml:"cancel"`
	YesDone         string `toml:"yes_done"`
	StartExercise   string `toml:"start_exercise"`
	SilenceExercise string `toml:"silence_exercise"`
	StartReading    string `toml:"start_reading"`
	SilenceReading  string `toml:"silence_reading"`
	PomodoroStart   string `toml:"pomodoro_start"`
	WaterDrank      string `toml:"water_drank"`
	WaterSnooze     string `toml:"water_snooze"`
	ConfirmTask     string `toml:"confirm_task"`
	CancelTask      string `toml:"cancel_task"`
}

type errorsLocale struct {
	InvalidTaskID    string `toml:"invalid_task_id"`
	CouldNotComplete string `toml:"could_not_complete"`
	CouldNotDelete   string `toml:"could_not_delete"`
	Generic          string `toml:"generic"`
	UnknownCommand   string `toml:"unknown_command"`
}

type tasksLocale struct {
	Reminder        string `toml:"reminder"`
	Empty           string `toml:"empty"`
	Header          string `toml:"header"`
	Footer          string `toml:"footer"`
	NoRecent        string `toml:"no_recent"`
	RecentHeader    string `toml:"recent_header"`
	InvalidPosition string `toml:"invalid_position"`
}

type addtaskLocale struct {
	ErrRead            string `toml:"err_read"`
	ErrParse           string `toml:"err_parse"`
	Confirm            string `toml:"confirm"`
	Cancelled          string `toml:"cancelled"`
	PreviewHeader      string `toml:"preview_header"`
	CreatedHeader      string `toml:"created_header"`
	CancelledEdit      string `toml:"cancelled_edit"`
	RecurrenceDaily    string `toml:"recurrence_daily"`
	RecurrenceWeekly   string `toml:"recurrence_weekly"`
	RecurrenceBiweekly string `toml:"recurrence_biweekly"`
	RecurrenceMonthly  string `toml:"recurrence_monthly"`
}

type deltaskLocale struct {
	Usage   string `toml:"usage"`
	Deleted string `toml:"deleted"`
}

type doneLocale struct {
	Completed           string `toml:"completed"`
	Undone              string `toml:"undone"`
	UndoExpired         string `toml:"undo_expired"`
	Usage               string `toml:"usage"`
	TaskDone            string `toml:"task_done"`
	UndoneToast         string `toml:"undone_toast"`
	Cancelled           string `toml:"cancelled"`
	CancelledToast      string `toml:"cancelled_toast"`
	ErrNotFound         string `toml:"err_not_found"`
	ErrCouldNotUndo     string `toml:"err_could_not_undo"`
	ErrNotYours         string `toml:"err_not_yours"`
	ErrTaskNotFound     string `toml:"err_task_not_found"`
	ErrInvalidID        string `toml:"err_invalid_id"`
	ErrCouldNotComplete string `toml:"err_could_not_complete"`
}

type failLocale struct {
	Acknowledged string `toml:"acknowledged"`
	ErrCouldNot  string `toml:"err_could_not"`
	Toast        string `toml:"toast"`
}

type startLocale struct {
	Welcome string `toml:"welcome"`
}

type statusLocale struct {
	Header              string `toml:"header"`
	Points              string `toml:"points"`
	Streak              string `toml:"streak"`
	PendingTasks        string `toml:"pending_tasks"`
	WaterWithNext       string `toml:"water_with_next"`
	Water               string `toml:"water"`
	ExerciseInProgress  string `toml:"exercise_in_progress"`
	ExerciseCompleting  string `toml:"exercise_completing"`
	ExerciseDone        string `toml:"exercise_done"`
	ExercisePending     string `toml:"exercise_pending"`
	Pomodoro            string `toml:"pomodoro"`
}

type reportLocale struct {
	Weekly    string `toml:"weekly"`
	WeeklyJob string `toml:"weekly_job"`
}

type greetingLocale struct {
	MorningWithTasks      []string `toml:"morning_with_tasks"`
	MorningNoTasks        []string `toml:"morning_no_tasks"`
	NightWithPending      []string `toml:"night_with_pending"`
	NightNoPending        []string `toml:"night_no_pending"`
	NightNoPendingNoPoints []string `toml:"night_no_pending_no_points"`
}

type nagLocale struct {
	Gentle     []string `toml:"gentle"`
	Pressure   []string `toml:"pressure"`
	Aggressive []string `toml:"aggressive"`
	Savage     []string `toml:"savage"`
	Overdue    []string `toml:"overdue"`
	MorningNag []string `toml:"morning_nag"`
}

type hydrationLocale struct {
	Reminder string `toml:"reminder"`
}

type exerciseLocale struct {
	Reminder string `toml:"reminder"`
	Complete string `toml:"complete"`
}

type readingLocale struct {
	Reminder string `toml:"reminder"`
	Complete string `toml:"complete"`
}

type exerciseCmdLocale struct {
	AddUsage            string `toml:"add_usage"`
	RemoveUsage         string `toml:"remove_usage"`
	EnableUsage         string `toml:"enable_usage"`
	DisableUsage        string `toml:"disable_usage"`
	UsageGeneral        string `toml:"usage_general"`
	NoSessions          string `toml:"no_sessions"`
	SessionEnabled      string `toml:"session_enabled"`
	SessionDisabled     string `toml:"session_disabled"`
	SessionAdded        string `toml:"session_added"`
	SessionRemoved      string `toml:"session_removed"`
	SessionStarted      string `toml:"session_started"`
	SkippedToday        string `toml:"skipped_today"`
	ListHeader          string `toml:"list_header"`
	ListFooter          string `toml:"list_footer"`
	ErrInvalidTime      string `toml:"err_invalid_time"`
	ErrInvalidDuration  string `toml:"err_invalid_duration"`
	ErrInvalidSession   string `toml:"err_invalid_session"`
	ErrSessionNotFound  string `toml:"err_session_not_found"`
	ErrGeneric          string `toml:"err_generic"`
	GoToast             string `toml:"go_toast"`
	SeeYouToast         string `toml:"see_you_toast"`
}

type readingCmdLocale struct {
	AddUsage            string `toml:"add_usage"`
	RemoveUsage         string `toml:"remove_usage"`
	EnableUsage         string `toml:"enable_usage"`
	DisableUsage        string `toml:"disable_usage"`
	UsageGeneral        string `toml:"usage_general"`
	NoSessions          string `toml:"no_sessions"`
	SessionEnabled      string `toml:"session_enabled"`
	SessionDisabled     string `toml:"session_disabled"`
	SessionAdded        string `toml:"session_added"`
	SessionRemoved      string `toml:"session_removed"`
	SessionStarted      string `toml:"session_started"`
	SkippedToday        string `toml:"skipped_today"`
	ListHeader          string `toml:"list_header"`
	ListFooter          string `toml:"list_footer"`
	ErrInvalidTime      string `toml:"err_invalid_time"`
	ErrInvalidSession   string `toml:"err_invalid_session"`
	ErrSessionNotFound  string `toml:"err_session_not_found"`
	ErrGeneric          string `toml:"err_generic"`
	GoToast             string `toml:"go_toast"`
	SeeYouToast         string `toml:"see_you_toast"`
}

type pomodoroLocale struct {
	Usage           string `toml:"usage"`
	UsageGeneral    string `toml:"usage_general"`
	SessionStarted  string `toml:"session_started"`
	FocusBlock      string `toml:"focus_block"`
	BreakTime       string `toml:"break_time"`
	NextBlock       string `toml:"next_block"`
	SessionComplete string `toml:"session_complete"`
	FocusToast      string `toml:"focus_toast"`
	ErrInvalid      string `toml:"err_invalid"`
}

type waterLocale struct {
	Usage               string `toml:"usage"`
	GoalSet             string `toml:"goal_set"`
	GlassLogged         string `toml:"glass_logged"`
	GoalComplete        string `toml:"goal_complete"`
	CallbackGlassLogged string `toml:"callback_glass_logged"`
	DrankToast          string `toml:"drank_toast"`
	ReminderToast       string `toml:"reminder_toast"`
	ErrInvalidNumber    string `toml:"err_invalid_number"`
	ErrTracking         string `toml:"err_tracking"`
	ErrGeneric          string `toml:"err_generic"`
}

type linkLocale struct {
	NotConfigured string `toml:"not_configured"`
	WithCallback  string `toml:"with_callback"`
	WithURL       string `toml:"with_url"`
	BtnDashboard  string `toml:"btn_dashboard"`
}

// fileTargets maps each TOML filename to its destination struct field.
var fileTargets = map[string]any{
	"buttons.toml":      &loc.Buttons,
	"errors.toml":       &loc.Errors,
	"tasks.toml":        &loc.Tasks,
	"addtask.toml":      &loc.Addtask,
	"deltask.toml":      &loc.Deltask,
	"done.toml":         &loc.Done,
	"fail.toml":         &loc.Fail,
	"start.toml":        &loc.Start,
	"status.toml":       &loc.Status,
	"report.toml":       &loc.Report,
	"greeting.toml":     &loc.Greeting,
	"nag.toml":          &loc.Nag,
	"hydration.toml":    &loc.Hydration,
	"exercise.toml":     &loc.Exercise,
	"exercise_cmd.toml": &loc.ExerciseCmd,
	"reading.toml":      &loc.Reading,
	"reading_cmd.toml":  &loc.ReadingCmd,
	"pomodoro.toml":     &loc.Pomodoro,
	"water.toml":        &loc.Water,
	"link.toml":         &loc.Link,
}

// localeChain builds the fallback chain for a locale tag.
// "es-CO" → ["en", "es", "es-CO"]
// "es"    → ["en", "es"]
// "en"    → ["en"]
func localeChain(tag string) []string {
	parts := strings.SplitN(tag, "-", 2)
	chain := []string{"en"}
	if parts[0] != "en" {
		chain = append(chain, parts[0])
	}
	if len(parts) == 2 {
		chain = append(chain, tag)
	}
	return chain
}

func init() {
	tag := os.Getenv("LOCALE")
	if tag == "" {
		tag = "es"
	}

	for _, layer := range localeChain(tag) {
		for file, dst := range fileTargets {
			path := "locales/" + layer + "/" + file
			data, err := localeFS.ReadFile(path)
			if err != nil {
				// File absent in this layer — keep values from previous layer.
				continue
			}
			if _, err := toml.Decode(string(data), dst); err != nil {
				log.Fatalf("locale: decode %s: %v", path, err)
			}
		}
	}
}
