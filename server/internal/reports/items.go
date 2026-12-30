package reports

import (
	"context"

	"github.com/jackc/pgx/v5"
)

const itemColumns = `i.id, i.name, i.kind, i.target, i.schedule, i.days, i.required, coalesce(i.key, ''), i.category, i.account_id IS NOT NULL`

// visibleItems: own items, and the lists of every group the account is in
// and of every group above those.
const visibleItems = `
	SELECT ` + itemColumns + ` FROM amal_items i
	WHERE NOT i.deleted AND (i.account_id = $1 OR i.group_id IN (
		SELECT p.ancestor_id FROM memberships m
		JOIN group_paths p ON p.descendant_id = m.group_id
		WHERE m.account_id = $1))
	ORDER BY i.required DESC, i.name, i.id`

// PutGroupItem adds an item to a group's list, or changes it. Admins at or
// above the group, Owners and Deputies.
func (s *Service) PutGroupItem(ctx context.Context, actorID, groupID string, it Item) (Item, error) {
	it, err := clean(it)
	if err != nil {
		return Item{}, err
	}
	if err := s.groups.CanManage(ctx, actorID, groupID); err != nil {
		return Item{}, err
	}
	if it.ID == "" {
		if it.ID, err = newItemID(); err != nil {
			return Item{}, err
		}
	} else if !validItemID(it.ID) {
		return Item{}, ErrInvalid
	}
	tag, err := s.pool.Exec(ctx, `
		INSERT INTO amal_items (id, group_id, name, kind, target, schedule, days, required, key, category, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, nullif($9, ''), $10, $11)
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, kind = EXCLUDED.kind, target = EXCLUDED.target,
			schedule = EXCLUDED.schedule, days = EXCLUDED.days, required = EXCLUDED.required,
			key = EXCLUDED.key, category = EXCLUDED.category, deleted = false, updated_at = EXCLUDED.updated_at
		WHERE amal_items.group_id = EXCLUDED.group_id`,
		it.ID, groupID, it.Name, string(it.Kind), it.Target, string(it.Schedule), it.Days, it.Required, it.Key, it.Category, s.now())
	if err == nil && tag.RowsAffected() == 0 {
		return Item{}, ErrForbidden
	}
	return it, err
}

// DeleteOwnItem erases a member's own shared item and every log of it:
// turning sharing off leaves nothing of it on the server.
func (s *Service) DeleteOwnItem(ctx context.Context, accountID, itemID string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM amal_items WHERE id = $1 AND account_id = $2`, itemID, accountID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrForbidden
	}
	return err
}

// DeleteGroupItem takes an item off a group's list. Logs stay, so older
// reports keep their history, but the item no longer counts.
func (s *Service) DeleteGroupItem(ctx context.Context, actorID, groupID, itemID string) error {
	if err := s.groups.CanManage(ctx, actorID, groupID); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, `UPDATE amal_items SET deleted = true, updated_at = $3 WHERE id = $1 AND group_id = $2`,
		itemID, groupID, s.now())
	return err
}

// PutOwnItem adds or changes one of the account's own shared items. The
// phone chooses the id, so an item made offline keeps it.
func (s *Service) PutOwnItem(ctx context.Context, accountID string, it Item) (Item, error) {
	it, err := clean(it)
	if err != nil {
		return Item{}, err
	}
	if !validItemID(it.ID) {
		return Item{}, ErrInvalid
	}
	it.Required, it.Key = false, "" // own items are the member's own, never a standard amal
	tag, err := s.pool.Exec(ctx, `
		INSERT INTO amal_items (id, account_id, name, kind, target, schedule, days, category, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, kind = EXCLUDED.kind, target = EXCLUDED.target,
			schedule = EXCLUDED.schedule, days = EXCLUDED.days, category = EXCLUDED.category,
			deleted = false, updated_at = EXCLUDED.updated_at
		WHERE amal_items.account_id = EXCLUDED.account_id`,
		it.ID, accountID, it.Name, string(it.Kind), it.Target, string(it.Schedule), it.Days, it.Category, s.now())
	if err == nil && tag.RowsAffected() == 0 {
		return Item{}, ErrForbidden
	}
	return it, err
}

// ItemsFor lists every item that counts for the account.
func (s *Service) ItemsFor(ctx context.Context, accountID string) ([]Item, error) {
	rows, err := s.pool.Query(ctx, visibleItems, accountID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanItem)
}

func scanItem(r pgx.CollectableRow) (Item, error) {
	var it Item
	var kind, schedule string
	err := r.Scan(&it.ID, &it.Name, &kind, &it.Target, &schedule, &it.Days, &it.Required, &it.Key, &it.Category, &it.Own)
	it.Kind, it.Schedule = rulesKind(kind), rulesSchedule(schedule)
	return it, err
}
