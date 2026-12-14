// Package week implements Teamboard's week and overdue rules. A "week" is
// identified by its start date (YYYY-MM-DD) in the configured time zone.
package week

import (
	"fmt"
	"strings"
	"time"
)

// DateLayout is how dates travel through the API and the database.
const DateLayout = "2006-01-02"

// Config holds the week rules derived from the application configuration.
type Config struct {
	Location  *time.Location
	WeekStart time.Weekday
	WorkDays  map[time.Weekday]bool
}

// New builds a Config from the configured day names. The caller (config
// loading) validates the names first, but New still reports errors so it can
// be used on its own.
func New(loc *time.Location, weekStart string, workDays []string) (Config, error) {
	if loc == nil {
		loc = time.UTC
	}
	start, err := ParseDay(weekStart)
	if err != nil {
		return Config{}, err
	}
	days := make(map[time.Weekday]bool, len(workDays))
	for _, name := range workDays {
		day, err := ParseDay(name)
		if err != nil {
			return Config{}, err
		}
		days[day] = true
	}
	if len(days) == 0 {
		return Config{}, fmt.Errorf("work days must not be empty")
	}
	return Config{Location: loc, WeekStart: start, WorkDays: days}, nil
}

// ParseDay maps a full English weekday name to a time.Weekday.
func ParseDay(name string) (time.Weekday, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "sunday":
		return time.Sunday, nil
	case "monday":
		return time.Monday, nil
	case "tuesday":
		return time.Tuesday, nil
	case "wednesday":
		return time.Wednesday, nil
	case "thursday":
		return time.Thursday, nil
	case "friday":
		return time.Friday, nil
	case "saturday":
		return time.Saturday, nil
	default:
		return 0, fmt.Errorf("unknown day %q", name)
	}
}

// DayName returns the full English name of a weekday.
func DayName(d time.Weekday) string {
	return [...]string{"sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday"}[d]
}

// Start returns midnight of the first day of the week containing t, in the
// configured location.
func (c Config) Start(t time.Time) time.Time {
	local := t.In(c.Location)
	date := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, c.Location)
	delta := (int(date.Weekday()) - int(c.WeekStart) + 7) % 7
	return date.AddDate(0, 0, -delta)
}

// Key returns the week identifier (the start date) containing t.
func (c Config) Key(t time.Time) string {
	return c.Start(t).Format(DateLayout)
}

// Today returns the local calendar date of t as a date string.
func (c Config) Today(t time.Time) string {
	local := t.In(c.Location)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, c.Location).Format(DateLayout)
}

// ParseDate parses a date string as midnight in the configured location.
func (c Config) ParseDate(s string) (time.Time, error) {
	d, err := time.ParseInLocation(DateLayout, s, c.Location)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q (want YYYY-MM-DD)", s)
	}
	return d, nil
}

// ValidDate reports whether s is a well-formed date.
func (c Config) ValidDate(s string) bool {
	_, err := c.ParseDate(s)
	return err == nil
}

// KeyForDate snaps a date string to the start of its week.
func (c Config) KeyForDate(s string) (string, error) {
	d, err := c.ParseDate(s)
	if err != nil {
		return "", err
	}
	return c.Key(d), nil
}

// IsWorkday reports whether t falls on a configured working day.
func (c Config) IsWorkday(t time.Time) bool {
	return c.WorkDays[t.In(c.Location).Weekday()]
}

// Overdue reports whether a task is overdue: it has a due date strictly
// before today (in the configured time zone) and is not done.
func (c Config) Overdue(dueDate *string, done bool, now time.Time) bool {
	if dueDate == nil || *dueDate == "" || done {
		return false
	}
	due, err := c.ParseDate(*dueDate)
	if err != nil {
		return false
	}
	today, err := c.ParseDate(c.Today(now))
	if err != nil {
		return false
	}
	return due.Before(today)
}
