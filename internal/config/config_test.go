package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func setEnv(t *testing.T, kvs map[string]string) {
	t.Helper()
	for k, v := range kvs {
		t.Setenv(k, v)
	}
}

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"TELEGRAM_TOKEN", "DATABASE_URL", "DATABASE_DRIVER", "DEBUG",
		"TIMEZONE", "ALLOWED_USER_IDS", "REMINDER_TIME",
		"MAX_SCHEDULER_JOBS", "NAG_AFTER_MINUTES", "MAX_NAGS",
	} {
		os.Unsetenv(k)
	}
}

func TestLoad_MissingToken(t *testing.T) {
	clearEnv(t)
	c := require.New(t)
	_, err := Load()
	c.Error(err)
	c.Contains(err.Error(), "TELEGRAM_TOKEN")
}

func TestLoad_Defaults(t *testing.T) {
	clearEnv(t)
	c := require.New(t)
	setEnv(t, map[string]string{"TELEGRAM_TOKEN": "tok123"})

	cfg, err := Load()
	c.NoError(err)
	c.Equal("tok123", cfg.TelegramToken)
	c.Equal("discipline.db", cfg.DatabaseURL)
	c.Equal("sqlite", cfg.DatabaseDriver)
	c.False(cfg.Debug)
	c.Equal("UTC", cfg.Timezone)
	c.Empty(cfg.AllowedUserIDs)
	c.Equal(8, cfg.ReminderHour)
	c.Equal(0, cfg.ReminderMinute)
	c.Equal(12, cfg.MaxSchedulerJobs)
	c.Equal(15, cfg.NagAfterMinutes)
	c.Equal(3, cfg.MaxNags)
}

func TestLoad_AllEnvVars(t *testing.T) {
	clearEnv(t)
	c := require.New(t)
	setEnv(t, map[string]string{
		"TELEGRAM_TOKEN":     "mytoken",
		"DATABASE_URL":       "test.db",
		"DATABASE_DRIVER":    "postgres",
		"DEBUG":              "true",
		"TIMEZONE":           "America/Lima",
		"ALLOWED_USER_IDS":   "111, 222, 333",
		"REMINDER_TIME":      "09:30",
		"MAX_SCHEDULER_JOBS": "20",
		"NAG_AFTER_MINUTES":  "10",
		"MAX_NAGS":           "5",
	})

	cfg, err := Load()
	c.NoError(err)
	c.Equal("mytoken", cfg.TelegramToken)
	c.Equal("test.db", cfg.DatabaseURL)
	c.Equal("postgres", cfg.DatabaseDriver)
	c.True(cfg.Debug)
	c.Equal("America/Lima", cfg.Timezone)
	c.Equal([]int64{111, 222, 333}, cfg.AllowedUserIDs)
	c.Equal(9, cfg.ReminderHour)
	c.Equal(30, cfg.ReminderMinute)
	c.Equal(20, cfg.MaxSchedulerJobs)
	c.Equal(10, cfg.NagAfterMinutes)
	c.Equal(5, cfg.MaxNags)
}

func TestLoad_InvalidAllowedUserIDs(t *testing.T) {
	clearEnv(t)
	c := require.New(t)
	setEnv(t, map[string]string{
		"TELEGRAM_TOKEN":   "tok",
		"ALLOWED_USER_IDS": "123,abc",
	})
	_, err := Load()
	c.Error(err)
	c.Contains(err.Error(), "abc")
}

func TestLoad_AllowedUserIDs_EmptyParts(t *testing.T) {
	clearEnv(t)
	c := require.New(t)
	setEnv(t, map[string]string{
		"TELEGRAM_TOKEN":   "tok",
		"ALLOWED_USER_IDS": "111,,222,",
	})
	cfg, err := Load()
	c.NoError(err)
	c.Equal([]int64{111, 222}, cfg.AllowedUserIDs)
}

func TestLoad_InvalidReminderTime(t *testing.T) {
	clearEnv(t)
	c := require.New(t)

	cases := []string{"bad", "25:00", "12:60", "ab:cd"}
	for _, v := range cases {
		setEnv(t, map[string]string{
			"TELEGRAM_TOKEN": "tok",
			"REMINDER_TIME":  v,
		})
		_, err := Load()
		c.Error(err, "expected error for REMINDER_TIME=%q", v)
	}
}

func TestLoad_InvalidMaxSchedulerJobs(t *testing.T) {
	clearEnv(t)
	c := require.New(t)
	setEnv(t, map[string]string{
		"TELEGRAM_TOKEN":     "tok",
		"MAX_SCHEDULER_JOBS": "0",
	})
	_, err := Load()
	c.Error(err)
}

func TestLoad_InvalidNagAfterMinutes(t *testing.T) {
	clearEnv(t)
	c := require.New(t)
	setEnv(t, map[string]string{
		"TELEGRAM_TOKEN":    "tok",
		"NAG_AFTER_MINUTES": "-1",
	})
	_, err := Load()
	c.Error(err)
}

func TestLoad_InvalidMaxNags(t *testing.T) {
	clearEnv(t)
	c := require.New(t)
	setEnv(t, map[string]string{
		"TELEGRAM_TOKEN": "tok",
		"MAX_NAGS":       "notanum",
	})
	_, err := Load()
	c.Error(err)
}

func BenchmarkLoad(b *testing.B) {
	for _, k := range []string{
		"TELEGRAM_TOKEN", "DATABASE_URL", "DATABASE_DRIVER", "DEBUG",
		"TIMEZONE", "ALLOWED_USER_IDS", "REMINDER_TIME",
		"MAX_SCHEDULER_JOBS", "NAG_AFTER_MINUTES", "MAX_NAGS",
	} {
		os.Unsetenv(k)
	}
	os.Setenv("TELEGRAM_TOKEN", "bench-token")
	os.Setenv("ALLOWED_USER_IDS", "111,222,333,444,555")
	os.Setenv("REMINDER_TIME", "09:30")
	defer func() {
		os.Unsetenv("TELEGRAM_TOKEN")
		os.Unsetenv("ALLOWED_USER_IDS")
		os.Unsetenv("REMINDER_TIME")
	}()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = Load()
	}
}
