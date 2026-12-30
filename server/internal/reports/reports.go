// Package reports keeps amal lists and day reports, and lets admins read
// the reports of the people under them. Every opening of someone else's
// report is written to the view log that person can read.
package reports

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ornixlabs-collab/amal-jamaat/server/internal/groups"
	"github.com/ornixlabs-collab/amal-jamaat/server/internal/rules"
)

const (
	// MaxPushLogs bounds one sync request.
	MaxPushLogs = 500
	// oldestDay is how far back a phone may still change a day.
	oldestDay = 400 * 24 * time.Hour
	// clockSkew is how far ahead of the server a phone's clock may run.
	clockSkew   = 5 * time.Minute
	maxItemName = 80
	maxTarget   = 100000
	maxCount    = 1000000
	dayLayout   = "2006-01-02"
	// weekStartsOn matches the app's default journal week (Saturday).
	weekStartsOn = 6
)

var (
	ErrInvalid   = errors.New("reports: invalid input")
	ErrForbidden = groups.ErrForbidden
	ErrTooMany   = errors.New("reports: too many logs in one request")
)

// Item is one amal on a list.
type Item struct {
	ID       string
	Name     string
	Kind     rules.Kind
	Target   int
	Schedule rules.Schedule
	Days     []int
	Required bool
	Deleted  bool
	Key      string // one of the app's standard amal, or ""
	Category string
	Own      bool // the member's own shared item, not a group's
}

// Log is one change from a phone.
type Log struct {
	ItemID    string
	Day       string
	Done      bool
	Count     int
	Jamaat    bool
	ChangedAt time.Time
}

// PushResult counts what happened to each pushed log.
type PushResult struct {
	Accepted int `json:"accepted"`
	Stale    int `json:"stale"`
	Rejected int `json:"rejected"`
}

// Entry is one line of a day report.
type Entry struct {
	ItemID string `json:"item_id"`
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Target int    `json:"target"`
	Done   bool   `json:"done"`
	Count  int    `json:"count"`
	Jamaat bool   `json:"jamaat"`
}

// Report is one account's day.
type Report struct {
	AccountID string      `json:"account_id"`
	Day       string      `json:"day"`
	Score     rules.Score `json:"score"`
	Entries   []Entry     `json:"entries"`
}

// View is one opening of a report by someone else.
type View struct {
	ViewerID string `json:"viewer_id"`
	// ViewerName is the viewer's name in the nearest group at or above one
	// of the member's groups ("" for an Owner or Deputy outside them).
	ViewerName string `json:"viewer_name"`
	// ViewerRole is "admin", "owner", "deputy" or "" (account gone).
	ViewerRole string    `json:"viewer_role"`
	Day        string    `json:"day"`
	At         time.Time `json:"at"`
}

// Service runs list, sync and report actions.
type Service struct {
	pool   *pgxpool.Pool
	groups *groups.Service
	now    func() time.Time
}

// NewService builds a Service on the groups service's access rules.
func NewService(pool *pgxpool.Pool, g *groups.Service, now func() time.Time) *Service {
	return &Service{pool: pool, groups: g, now: now}
}

func newItemID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func validItemID(id string) bool {
	if n := len(id); n < 8 || n > 64 {
		return false
	}
	return strings.Trim(id, "abcdefghijklmnopqrstuvwxyz0123456789-") == ""
}

// clean checks an item and returns it tidied.
// Categories are the app's amal sections; an item without one goes to tazkiyah.
var categories = []string{"fard_salah", "jumuah", "sunnah_salah", "quran", "dhikr", "ilm_huquq", "tazkiyah"}

var validKey = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

func clean(it Item) (Item, error) {
	it.Name = strings.TrimSpace(it.Name)
	if it.Category == "" {
		it.Category = "tazkiyah"
	}
	if !slices.Contains(categories, it.Category) || (it.Key != "" && !validKey.MatchString(it.Key)) {
		return it, ErrInvalid
	}
	if n := utf8.RuneCountInString(it.Name); n == 0 || n > maxItemName {
		return it, ErrInvalid
	}
	switch it.Kind {
	case rules.Check:
		it.Target = 1
	case rules.Counter:
		if it.Target < 1 || it.Target > maxTarget {
			return it, ErrInvalid
		}
	default:
		return it, ErrInvalid
	}
	switch it.Schedule {
	case rules.Daily, rules.Weekly:
		it.Days = []int{}
	case rules.Days:
		if len(it.Days) == 0 || slices.ContainsFunc(it.Days, func(d int) bool { return d < 0 || d > 6 }) {
			return it, ErrInvalid
		}
	default:
		return it, ErrInvalid
	}
	return it, nil
}

func (s *Service) inTx(ctx context.Context, fn func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, s.pool, fn)
}
