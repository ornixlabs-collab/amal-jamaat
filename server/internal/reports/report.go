package reports

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ornixlabs-collab/amal-jamaat/server/internal/rules"
)

const maxViews = 200

// DayReport returns target's day, scored by the shared rules. The viewer
// must be allowed by the group tree; a view of someone else is logged.
func (s *Service) DayReport(ctx context.Context, viewerID, targetID, dayStr string) (Report, error) {
	day, err := time.Parse(dayLayout, dayStr)
	if err != nil {
		return Report{}, ErrInvalid
	}
	ok, err := s.groups.CanViewReport(ctx, viewerID, targetID)
	if err != nil {
		return Report{}, err
	}
	if !ok {
		return Report{}, ErrForbidden
	}
	items, err := s.ItemsFor(ctx, targetID)
	if err != nil {
		return Report{}, err
	}
	logs, err := s.weekLogs(ctx, targetID, day)
	if err != nil {
		return Report{}, err
	}
	rep, err := build(targetID, dayStr, items, logs)
	if err != nil {
		return Report{}, err
	}
	if viewerID != targetID {
		if _, err := s.pool.Exec(ctx, `INSERT INTO report_views (viewer_id, target_id, day, viewed_at) VALUES ($1, $2, $3, $4)`,
			viewerID, targetID, day, s.now()); err != nil {
			return Report{}, err
		}
	}
	return rep, nil
}

type storedLog struct {
	rules.Log
	jamaat bool
}

// weekLogs reads the six days before day and day itself, enough for a
// weekly item done earlier in the same journal week.
func (s *Service) weekLogs(ctx context.Context, accountID string, day time.Time) ([]storedLog, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT item_id, to_char(day, 'YYYY-MM-DD'), done, count, jamaat FROM daily_logs
		WHERE account_id = $1 AND day BETWEEN $2 AND $3`, accountID, day.AddDate(0, 0, -6), day)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (storedLog, error) {
		var l storedLog
		err := r.Scan(&l.Item, &l.Date, &l.Done, &l.Count, &l.jamaat)
		return l, err
	})
}

func build(accountID, day string, items []Item, logs []storedLog) (Report, error) {
	ruleItems := make([]rules.Item, 0, len(items))
	for _, it := range items {
		ruleItems = append(ruleItems, rules.Item{ID: it.ID, Schedule: it.Schedule, Days: it.Days, Kind: it.Kind, Target: it.Target})
	}
	ruleLogs := make([]rules.Log, 0, len(logs))
	today := map[string]storedLog{}
	for _, l := range logs {
		ruleLogs = append(ruleLogs, l.Log)
		if l.Date == day {
			today[l.Item] = l
		}
	}
	score, err := rules.DayScore(ruleItems, ruleLogs, day, weekStartsOn)
	if err != nil {
		return Report{}, err
	}
	entries := make([]Entry, 0, len(items))
	for i, it := range items {
		l := today[it.ID]
		entries = append(entries, Entry{
			ItemID: it.ID, Name: it.Name, Kind: string(it.Kind), Target: it.Target,
			Done: rules.IsDone(ruleItems[i], l.Log), Count: l.Count, Jamaat: l.jamaat,
		})
	}
	return Report{AccountID: accountID, Day: day, Score: score, Entries: entries}, nil
}

// ViewsOf lists who opened the account's reports, newest first.
func (s *Service) ViewsOf(ctx context.Context, accountID string, limit int) ([]View, error) {
	if limit < 1 || limit > maxViews {
		limit = maxViews
	}
	rows, err := s.pool.Query(ctx, `
		SELECT coalesce(v.viewer_id, ''), to_char(v.day, 'YYYY-MM-DD'), v.viewed_at,
			coalesce((SELECT m.display_name FROM memberships m
				JOIN group_paths p ON p.ancestor_id = m.group_id
				JOIN memberships t ON t.group_id = p.descendant_id AND t.account_id = v.target_id
				WHERE m.account_id = v.viewer_id ORDER BY p.depth LIMIT 1), ''),
			coalesce((SELECT CASE WHEN bool_or(role = 'owner') THEN 'owner' ELSE 'deputy' END
				FROM platform_roles WHERE account_id = v.viewer_id HAVING count(*) > 0), '')
		FROM report_views v
		WHERE v.target_id = $1 ORDER BY v.viewed_at DESC, v.id DESC LIMIT $2`, accountID, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (View, error) {
		var v View
		var platformRole string
		err := r.Scan(&v.ViewerID, &v.Day, &v.At, &v.ViewerName, &platformRole)
		switch {
		case v.ViewerName != "":
			v.ViewerRole = "admin"
		default:
			v.ViewerRole = platformRole
		}
		return v, err
	})
}
