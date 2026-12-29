package rules

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// sharedRules mirrors rules/day-rules.json, which the phone app (PHP) and the
// Flutter app (Dart) run too.
type sharedRules struct {
	Version  int `json:"version"`
	DayScore []struct {
		Name         string `json:"name"`
		Date         string `json:"date"`
		WeekStartsOn int    `json:"week_starts_on"`
		Items        []Item `json:"items"`
		Logs         []Log  `json:"logs"`
		Expect       Score  `json:"expect"`
	} `json:"day_score"`
	Streak []struct {
		Name   string         `json:"name"`
		Today  string         `json:"today"`
		Item   Item           `json:"item"`
		DoneOn []string       `json:"done_on"`
		Counts map[string]int `json:"counts"`
		Expect StreakResult   `json:"expect"`
	} `json:"streak"`
}

func loadShared(t *testing.T) sharedRules {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "rules", "day-rules.json"))
	if err != nil {
		t.Fatalf("read shared rules: %v", err)
	}
	var r sharedRules
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatalf("parse shared rules: %v", err)
	}
	if r.Version != 1 {
		t.Fatalf("shared rules version = %d, want 1", r.Version)
	}
	return r
}

func TestDayScoreMatchesSharedRules(t *testing.T) {
	for _, c := range loadShared(t).DayScore {
		t.Run(c.Name, func(t *testing.T) {
			got, err := DayScore(c.Items, c.Logs, c.Date, c.WeekStartsOn)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.Expect {
				t.Errorf("DayScore = %+v, want %+v", got, c.Expect)
			}
		})
	}
}

func TestStreakMatchesSharedRules(t *testing.T) {
	for _, c := range loadShared(t).Streak {
		t.Run(c.Name, func(t *testing.T) {
			var logs []Log
			for _, d := range c.DoneOn {
				logs = append(logs, Log{Item: c.Item.ID, Date: d, Done: true})
			}
			for d, n := range c.Counts {
				logs = append(logs, Log{Item: c.Item.ID, Date: d, Count: n})
			}
			got, err := ItemStreak(c.Item, logs, c.Today)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.Expect {
				t.Errorf("ItemStreak = %+v, want %+v", got, c.Expect)
			}
		})
	}
}

func TestRejectsBadDates(t *testing.T) {
	if _, err := DayScore(nil, nil, "25-12-2026", 6); err == nil {
		t.Error("DayScore accepted a malformed date")
	}
	if _, err := ItemStreak(Item{ID: "a", Schedule: Daily}, nil, "nope"); err == nil {
		t.Error("ItemStreak accepted a malformed date")
	}
}
