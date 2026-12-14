package week

import (
	"testing"
	"time"
)

func mustConfig(t *testing.T, tz, weekStart string, workDays []string) Config {
	t.Helper()
	loc, err := time.LoadLocation(tz)
	if err != nil {
		t.Fatalf("load location %s: %v", tz, err)
	}
	cfg, err := New(loc, weekStart, workDays)
	if err != nil {
		t.Fatalf("new week config: %v", err)
	}
	return cfg
}

func TestParseDay(t *testing.T) {
	for i, name := range []string{"sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday"} {
		day, err := ParseDay(name)
		if err != nil || int(day) != i {
			t.Fatalf("ParseDay(%q) = %v, %v", name, day, err)
		}
		if got := DayName(day); got != name {
			t.Fatalf("DayName(%v) = %q, want %q", day, got, name)
		}
	}
	if _, err := ParseDay("funday"); err == nil {
		t.Fatal("unknown day should fail")
	}
	if _, err := New(time.UTC, "sunday", nil); err == nil {
		t.Fatal("empty work days should fail")
	}
	if _, err := New(time.UTC, "funday", []string{"sunday"}); err == nil {
		t.Fatal("invalid week start should fail")
	}
}

func TestStart(t *testing.T) {
	cfg := mustConfig(t, "UTC", "sunday", []string{"sunday"})
	cases := []struct {
		in   string
		want string
	}{
		{"2026-12-14T09:00:00Z", "2026-12-13"}, // Monday -> previous Sunday
		{"2026-12-13T00:00:00Z", "2026-12-13"}, // Sunday itself
		{"2026-12-19T23:59:59Z", "2026-12-13"}, // Saturday -> same week
		{"2026-01-01T10:00:00Z", "2025-12-28"}, // year boundary
	}
	for _, c := range cases {
		in, _ := time.Parse(time.RFC3339, c.in)
		if got := cfg.Start(in).Format(DateLayout); got != c.want {
			t.Errorf("Start(%s) = %s, want %s", c.in, got, c.want)
		}
	}

	mondayCfg := mustConfig(t, "UTC", "monday", []string{"monday"})
	in, _ := time.Parse(time.RFC3339, "2026-12-14T09:00:00Z") // Monday
	if got := mondayCfg.Start(in).Format(DateLayout); got != "2026-12-14" {
		t.Errorf("monday week start = %s", got)
	}
}

func TestStartTimeZoneEdges(t *testing.T) {
	// 2026-01-03 20:00 UTC is Saturday in UTC but Sunday 02:00 in Dhaka.
	moment := time.Date(2026, 1, 3, 20, 0, 0, 0, time.UTC)

	utcCfg := mustConfig(t, "UTC", "sunday", []string{"sunday"})
	if got := utcCfg.Start(moment).Format(DateLayout); got != "2025-12-28" {
		t.Errorf("UTC week start = %s, want 2025-12-28", got)
	}

	dhakaCfg := mustConfig(t, "Asia/Dhaka", "sunday", []string{"sunday"})
	if got := dhakaCfg.Start(moment).Format(DateLayout); got != "2026-01-04" {
		t.Errorf("Dhaka week start = %s, want 2026-01-04", got)
	}

	// The same calendar date near midnight belongs to different weeks.
	late := time.Date(2026, 1, 4, 0, 30, 0, 0, dhakaCfg.Location) // Sunday 00:30 Dhaka
	if got := dhakaCfg.Key(late); got != "2026-01-04" {
		t.Errorf("Dhaka key = %s", got)
	}
	if got := utcCfg.Key(late); got != "2025-12-28" {
		t.Errorf("UTC key for same instant = %s, want 2025-12-28", got)
	}
}

func TestKeyForDateAndValidation(t *testing.T) {
	cfg := mustConfig(t, "Asia/Dhaka", "sunday", []string{"sunday"})
	key, err := cfg.KeyForDate("2026-12-16")
	if err != nil || key != "2026-12-13" {
		t.Fatalf("KeyForDate = %q, %v", key, err)
	}
	if _, err := cfg.KeyForDate("16-12-2026"); err == nil {
		t.Fatal("bad date should fail")
	}
	if cfg.ValidDate("2026-02-30") {
		t.Fatal("2026-02-30 is not a real date")
	}
	if !cfg.ValidDate("2026-02-28") {
		t.Fatal("2026-02-28 should be valid")
	}
}

func TestIsWorkday(t *testing.T) {
	cfg := mustConfig(t, "UTC", "sunday", []string{"sunday", "monday", "tuesday", "wednesday", "thursday"})
	cases := map[string]bool{
		"2026-12-13": true,  // Sunday
		"2026-12-17": true,  // Thursday
		"2026-12-18": false, // Friday
		"2026-12-19": false, // Saturday
	}
	for date, want := range cases {
		d, _ := time.Parse(DateLayout, date)
		if got := cfg.IsWorkday(d); got != want {
			t.Errorf("IsWorkday(%s) = %v, want %v", date, got, want)
		}
	}
}

func TestOverdue(t *testing.T) {
	cfg := mustConfig(t, "Asia/Dhaka", "sunday", []string{"sunday"})
	now := time.Date(2026, 12, 14, 10, 0, 0, 0, cfg.Location) // Monday
	str := func(s string) *string { return &s }

	cases := []struct {
		name string
		due  *string
		done bool
		want bool
	}{
		{"no due date", nil, false, false},
		{"empty due date", str(""), false, false},
		{"yesterday", str("2026-12-13"), false, true},
		{"today", str("2026-12-14"), false, false},
		{"tomorrow", str("2026-12-15"), false, false},
		{"yesterday but done", str("2026-12-13"), true, false},
		{"invalid due date", str("not-a-date"), false, false},
	}
	for _, c := range cases {
		if got := cfg.Overdue(c.due, c.done, now); got != c.want {
			t.Errorf("%s: Overdue = %v, want %v", c.name, got, c.want)
		}
	}

	// Time zone edge: 23:30 UTC on Dec 13 is already Dec 14 in Dhaka,
	// so a task due Dec 13 is overdue in Dhaka but not in UTC.
	lateUTC := time.Date(2026, 12, 13, 23, 30, 0, 0, time.UTC)
	utcCfg := mustConfig(t, "UTC", "sunday", []string{"sunday"})
	if cfg.Overdue(str("2026-12-13"), false, lateUTC) != true {
		t.Error("due 2026-12-13 should be overdue in Dhaka at 2026-12-14 05:30 local")
	}
	if utcCfg.Overdue(str("2026-12-13"), false, lateUTC) != false {
		t.Error("due 2026-12-13 should not be overdue in UTC at 2026-12-13 23:30")
	}
}

func TestToday(t *testing.T) {
	cfg := mustConfig(t, "Asia/Dhaka", "sunday", []string{"sunday"})
	// 20:00 UTC on Jan 3 is Jan 4 in Dhaka.
	moment := time.Date(2026, 1, 3, 20, 0, 0, 0, time.UTC)
	if got := cfg.Today(moment); got != "2026-01-04" {
		t.Fatalf("Today = %s, want 2026-01-04", got)
	}
}
