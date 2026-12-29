package reports

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ornixlabs-collab/amal-jamaat/server/internal/rules"
)

// maxReportDays bounds a group report's range.
const maxReportDays = 31

// MemberScore is one person's total over a group report's range.
type MemberScore struct {
	AccountID   string      `json:"account_id"`
	DisplayName string      `json:"display_name"`
	GroupID     string      `json:"group_id"`
	Score       rules.Score `json:"score"`
	DaysActive  int         `json:"days_active"`
}

// SubGroupScore totals one direct sub-group and everything below it.
type SubGroupScore struct {
	ID      string      `json:"id"`
	Name    string      `json:"name"`
	Members int         `json:"members"`
	Score   rules.Score `json:"score"`
}

// GroupReport is a group's scores over a range of days.
type GroupReport struct {
	GroupID   string          `json:"group_id"`
	From      string          `json:"from"`
	To        string          `json:"to"`
	Score     rules.Score     `json:"score"`
	Members   []MemberScore   `json:"members"`
	SubGroups []SubGroupScore `json:"sub_groups"`
}

// GroupReport totals everyone in the group and below it, the people who
// may need a kind word first. It shows scores only, so it is not written
// to anyone's view log; opening one member's day is.
func (s *Service) GroupReport(ctx context.Context, viewerID, groupID, fromStr, toStr string) (GroupReport, error) {
	from, to, err := reportRange(fromStr, toStr)
	if err != nil {
		return GroupReport{}, err
	}
	if err := s.groups.CanManage(ctx, viewerID, groupID); err != nil {
		return GroupReport{}, err
	}
	members, err := s.subtreeMembers(ctx, groupID)
	if err != nil {
		return GroupReport{}, err
	}
	rep := GroupReport{GroupID: groupID, From: fromStr, To: toStr, Members: members}
	ids := make([]string, len(members))
	for i, m := range members {
		ids[i] = m.AccountID
	}
	items, err := s.itemsForAccounts(ctx, ids)
	if err != nil {
		return GroupReport{}, err
	}
	logs, err := s.logsForAccounts(ctx, ids, from.AddDate(0, 0, -6), to)
	if err != nil {
		return GroupReport{}, err
	}
	for i := range rep.Members {
		m := &rep.Members[i]
		if err := scoreMember(m, items[m.AccountID], logs[m.AccountID], from, to); err != nil {
			return GroupReport{}, err
		}
		rep.Score = add(rep.Score, m.Score)
	}
	slices.SortStableFunc(rep.Members, func(a, b MemberScore) int {
		return cmp.Or(cmp.Compare(ratio(a.Score), ratio(b.Score)), cmp.Compare(a.DisplayName, b.DisplayName))
	})
	rep.SubGroups, err = s.subGroupScores(ctx, groupID, rep.Members)
	return rep, err
}

func reportRange(fromStr, toStr string) (time.Time, time.Time, error) {
	from, errF := time.Parse(dayLayout, fromStr)
	to, errT := time.Parse(dayLayout, toStr)
	if errF != nil || errT != nil || to.Before(from) || to.Sub(from) >= maxReportDays*24*time.Hour {
		return time.Time{}, time.Time{}, ErrInvalid
	}
	return from, to, nil
}

func add(a, b rules.Score) rules.Score {
	return rules.Score{Done: a.Done + b.Done, Total: a.Total + b.Total}
}

// ratio sorts a score with nothing due as 0, so it comes first.
func ratio(s rules.Score) float64 {
	if s.Total == 0 {
		return 0
	}
	return float64(s.Done) / float64(s.Total)
}

// subtreeMembers lists each person once, in the shallowest group where
// they sit under groupID.
func (s *Service) subtreeMembers(ctx context.Context, groupID string) ([]MemberScore, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT ON (m.account_id) m.account_id, m.display_name, m.group_id
		FROM memberships m JOIN group_paths p ON p.descendant_id = m.group_id
		WHERE p.ancestor_id = $1
		ORDER BY m.account_id, p.depth`, groupID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (MemberScore, error) {
		var m MemberScore
		err := r.Scan(&m.AccountID, &m.DisplayName, &m.GroupID)
		return m, err
	})
}

func scoreMember(m *MemberScore, items []Item, logs []rules.Log, from, to time.Time) error {
	ruleItems := toRuleItems(items)
	active := map[string]bool{}
	for _, l := range logs {
		if !mustDay(l.Date).Before(from) && (l.Done || l.Count > 0) {
			active[l.Date] = true
		}
	}
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		sc, err := rules.DayScore(ruleItems, logs, d.Format(dayLayout), weekStartsOn)
		if err != nil {
			return err
		}
		m.Score = add(m.Score, sc)
	}
	m.DaysActive = len(active)
	return nil
}

func mustDay(s string) time.Time {
	d, _ := time.Parse(dayLayout, s)
	return d
}

// logsForAccounts reads every listed account's logs in one query.
func (s *Service) logsForAccounts(ctx context.Context, ids []string, from, to time.Time) (map[string][]rules.Log, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT account_id, item_id, to_char(day, 'YYYY-MM-DD'), done, count FROM daily_logs
		WHERE account_id = ANY($1) AND day BETWEEN $2 AND $3`, ids, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]rules.Log{}
	for rows.Next() {
		var acct string
		var l rules.Log
		if err := rows.Scan(&acct, &l.Item, &l.Date, &l.Done, &l.Count); err != nil {
			return nil, err
		}
		out[acct] = append(out[acct], l)
	}
	return out, rows.Err()
}

// itemsForAccounts reads every listed account's items in one query: the
// lists of their groups and the groups above, and their own items.
func (s *Service) itemsForAccounts(ctx context.Context, ids []string) (map[string][]Item, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT acct, id, name, kind, target, schedule, days, required FROM (
			SELECT m.account_id AS acct, i.id, i.name, i.kind, i.target, i.schedule, i.days, i.required
			FROM memberships m
			JOIN group_paths p ON p.descendant_id = m.group_id
			JOIN amal_items i ON i.group_id = p.ancestor_id
			WHERE m.account_id = ANY($1) AND NOT i.deleted
			UNION
			SELECT i.account_id, i.id, i.name, i.kind, i.target, i.schedule, i.days, i.required
			FROM amal_items i WHERE i.account_id = ANY($1) AND NOT i.deleted
		) x ORDER BY acct, required DESC, name, id`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]Item{}
	for rows.Next() {
		var acct, kind, schedule string
		var it Item
		if err := rows.Scan(&acct, &it.ID, &it.Name, &kind, &it.Target, &schedule, &it.Days, &it.Required); err != nil {
			return nil, err
		}
		it.Kind, it.Schedule = rulesKind(kind), rulesSchedule(schedule)
		out[acct] = append(out[acct], it)
	}
	return out, rows.Err()
}

func toRuleItems(items []Item) []rules.Item {
	out := make([]rules.Item, 0, len(items))
	for _, it := range items {
		out = append(out, rules.Item{ID: it.ID, Schedule: it.Schedule, Days: it.Days, Kind: it.Kind, Target: it.Target})
	}
	return out
}

// subGroupScores totals each direct sub-group from the members already
// scored, by which sub-group's subtree their group lies in.
func (s *Service) subGroupScores(ctx context.Context, groupID string, members []MemberScore) ([]SubGroupScore, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT c.id, c.name, p.descendant_id FROM groups c
		JOIN group_paths p ON p.ancestor_id = c.id
		WHERE c.parent_id = $1 ORDER BY c.name, c.id`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var subs []SubGroupScore
	under := map[string]int{} // descendant group -> index in subs
	for rows.Next() {
		var id, name, desc string
		if err := rows.Scan(&id, &name, &desc); err != nil {
			return nil, err
		}
		if len(subs) == 0 || subs[len(subs)-1].ID != id {
			subs = append(subs, SubGroupScore{ID: id, Name: name})
		}
		under[desc] = len(subs) - 1
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, m := range members {
		if i, ok := under[m.GroupID]; ok {
			subs[i].Members++
			subs[i].Score = add(subs[i].Score, m.Score)
		}
	}
	if subs == nil {
		subs = []SubGroupScore{}
	}
	return subs, nil
}
