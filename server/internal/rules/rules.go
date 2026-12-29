// Package rules holds the day-score and streak rules shared with the phone
// app and the Flutter app. rules/day-rules.json is the source of truth; the
// tests here run every case in it.
package rules

import (
	"fmt"
	"slices"
	"time"
)

// Schedule says on which days an amal is due.
type Schedule string

const (
	Daily  Schedule = "daily"
	Weekly Schedule = "weekly"
	Days   Schedule = "days"
)

// Kind says how an amal is marked done.
type Kind string

const (
	Check   Kind = "check"
	Counter Kind = "counter"
)

const dateLayout = "2006-01-02"

// Item is one amal. Days lists weekdays (0 = Sunday ... 6 = Saturday) for
// the Days schedule. An empty Kind means Check.
type Item struct {
	ID       string   `json:"id"`
	Schedule Schedule `json:"schedule"`
	Days     []int    `json:"days"`
	Kind     Kind     `json:"kind"`
	Target   int      `json:"target"`
}

// Log is one day's mark for an item. Date is Y-m-d in the member's time zone.
type Log struct {
	Item  string `json:"item"`
	Date  string `json:"date"`
	Done  bool   `json:"done"`
	Count int    `json:"count"`
}

// Score is a day's done amal over due amal.
type Score struct {
	Done  int `json:"done"`
	Total int `json:"total"`
}

// StreakResult is an amal's current run and its best run ever.
type StreakResult struct {
	Current int `json:"current"`
	Best    int `json:"best"`
}

func parseDate(s string) (time.Time, error) {
	d, err := time.Parse(dateLayout, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("rules: date %q is not Y-m-d: %w", s, err)
	}
	return d, nil
}

// IsDue reports whether item is due on day.
func IsDue(item Item, day time.Time) bool {
	if item.Schedule == Days {
		return slices.Contains(item.Days, int(day.Weekday()))
	}
	return true
}

// IsDone reports whether log marks item done.
func IsDone(item Item, log Log) bool {
	if item.Kind == Counter {
		return log.Count >= item.Target
	}
	return log.Done
}

// weekStart is the first day of the journal week containing day.
func weekStart(day time.Time, startsOn int) time.Time {
	back := (int(day.Weekday()) - startsOn + 7) % 7
	return day.AddDate(0, 0, -back)
}

// DayScore counts the items due on date and how many of them are done. A
// weekly item done on any day of the journal week counts as done all week.
func DayScore(items []Item, logs []Log, date string, weekStartsOn int) (Score, error) {
	day, err := parseDate(date)
	if err != nil {
		return Score{}, err
	}
	start := weekStart(day, weekStartsOn)
	end := start.AddDate(0, 0, 6)

	var score Score
	for _, item := range items {
		if !IsDue(item, day) {
			continue
		}
		score.Total++
		if doneOn(item, logs, day, start, end) {
			score.Done++
		}
	}
	return score, nil
}

func doneOn(item Item, logs []Log, day, weekFrom, weekTo time.Time) bool {
	for _, log := range logs {
		if log.Item != item.ID || !IsDone(item, log) {
			continue
		}
		logDay, err := parseDate(log.Date)
		if err != nil {
			continue
		}
		if logDay.Equal(day) {
			return true
		}
		if item.Schedule == Weekly && !logDay.Before(weekFrom) && !logDay.After(weekTo) {
			return true
		}
	}
	return false
}

// ItemStreak counts only the days item is due. Today never breaks the
// current run while it is open. Weekly items have no streak.
func ItemStreak(item Item, logs []Log, today string) (StreakResult, error) {
	end, err := parseDate(today)
	if err != nil {
		return StreakResult{}, err
	}
	if item.Schedule == Weekly {
		return StreakResult{}, nil
	}

	done := map[time.Time]bool{}
	var first time.Time
	for _, log := range logs {
		if log.Item != item.ID || !IsDone(item, log) {
			continue
		}
		d, err := parseDate(log.Date)
		if err != nil {
			return StreakResult{}, err
		}
		done[d] = true
		if first.IsZero() || d.Before(first) {
			first = d
		}
	}
	if len(done) == 0 {
		return StreakResult{}, nil
	}

	var dueDays []time.Time
	for d := first; !d.After(end); d = d.AddDate(0, 0, 1) {
		if IsDue(item, d) {
			dueDays = append(dueDays, d)
		}
	}

	var result StreakResult
	run := 0
	for _, d := range dueDays {
		if done[d] {
			run++
		} else {
			run = 0
		}
		result.Best = max(result.Best, run)
	}
	for i := len(dueDays) - 1; i >= 0; i-- {
		d := dueDays[i]
		if done[d] {
			result.Current++
		} else if !d.Equal(end) {
			break
		}
	}
	return result, nil
}
