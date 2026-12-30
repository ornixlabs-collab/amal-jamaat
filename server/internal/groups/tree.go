package groups

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// CreateGroup: top-level groups by Owners and Deputies; sub-groups by them
// or by an admin at or above the parent.
func (s *Service) CreateGroup(ctx context.Context, actorID, name, parentID string) (Group, error) {
	name, err := cleanName(name, maxGroupName)
	if err != nil {
		return Group{}, err
	}
	if parentID == "" && !s.mayCreateTopLevel(ctx, actorID) {
		return Group{}, ErrForbidden
	}
	if parentID != "" {
		if err := s.canManage(ctx, actorID, parentID); err != nil {
			return Group{}, err
		}
	}
	id, err := newID()
	if err != nil {
		return Group{}, err
	}
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO groups (id, name, parent_id, created_by) VALUES ($1, $2, nullif($3, ''), $4)`,
			id, name, parentID, actorID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO group_paths (ancestor_id, descendant_id, depth)
			SELECT $1, $1, 0
			UNION ALL
			SELECT ancestor_id, $1, depth + 1 FROM group_paths WHERE descendant_id = nullif($2, '')`,
			id, parentID)
		return err
	})
	if err != nil {
		return Group{}, err
	}
	return Group{ID: id, Name: name, ParentID: parentID}, nil
}

// MoveGroup puts a group, with everything below it, under a new parent.
// Owners, and Deputies while they may run groups.
func (s *Service) MoveGroup(ctx context.Context, actorID, groupID, newParentID string) error {
	if !s.staffMay(ctx, actorID, permGroups) {
		return ErrForbidden
	}
	if err := s.groupExists(ctx, groupID); err != nil {
		return err
	}
	if err := s.groupExists(ctx, newParentID); err != nil {
		return err
	}
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var cycle bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM group_paths WHERE ancestor_id = $1 AND descendant_id = $2)`,
			groupID, newParentID).Scan(&cycle); err != nil {
			return err
		}
		if cycle {
			return ErrCycle
		}
		// Cut the subtree's links to its old ancestors, then join it to the new ones.
		if _, err := tx.Exec(ctx, `
			DELETE FROM group_paths
			WHERE descendant_id IN (SELECT descendant_id FROM group_paths WHERE ancestor_id = $1)
			  AND ancestor_id NOT IN (SELECT descendant_id FROM group_paths WHERE ancestor_id = $1)`, groupID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO group_paths (ancestor_id, descendant_id, depth)
			SELECT up.ancestor_id, down.descendant_id, up.depth + down.depth + 1
			FROM group_paths up CROSS JOIN group_paths down
			WHERE up.descendant_id = $2 AND down.ancestor_id = $1`, groupID, newParentID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE groups SET parent_id = $2 WHERE id = $1`, groupID, newParentID)
		return err
	})
}

// SetFrozen makes a group read only, or lifts it. Owners, and Deputies
// while they may run groups.
func (s *Service) SetFrozen(ctx context.Context, actorID, groupID string, frozen bool) error {
	if !s.staffMay(ctx, actorID, permGroups) {
		return ErrForbidden
	}
	tag, err := s.pool.Exec(ctx, `UPDATE groups SET frozen = $2 WHERE id = $1`, groupID, frozen)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// DisbandGroup deletes a group, its sub-groups, memberships and invites.
// Owners only.
func (s *Service) DisbandGroup(ctx context.Context, actorID, groupID string) error {
	if !s.HasPlatformRole(ctx, actorID, Owner) {
		return ErrForbidden
	}
	tag, err := s.pool.Exec(ctx, `DELETE FROM groups WHERE id = $1`, groupID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// AddMember adds an account to a group, or changes its role there.
func (s *Service) AddMember(ctx context.Context, actorID, groupID, accountID, displayName string, role GroupRole) error {
	name, err := cleanName(displayName, maxDisplayName)
	if err != nil {
		return err
	}
	if role != Member && role != Admin {
		return ErrInvalid
	}
	if err := s.canManage(ctx, actorID, groupID); err != nil {
		return err
	}
	if role == Admin {
		if err := s.mayNameAdmin(ctx, actorID, groupID); err != nil {
			return err
		}
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO memberships (account_id, group_id, role, display_name) VALUES ($1, $2, $3, $4)
		ON CONFLICT (account_id, group_id) DO UPDATE SET role = EXCLUDED.role, display_name = EXCLUDED.display_name`,
		accountID, groupID, string(role), name)
	return err
}

// MyGroup is one of an account's memberships.
type MyGroup struct {
	Group
	Role        GroupRole
	DisplayName string
}

// MyGroups lists the groups an account belongs to, by name.
func (s *Service) MyGroups(ctx context.Context, accountID string) ([]MyGroup, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT g.id, g.name, coalesce(g.parent_id, ''), g.frozen, m.role, m.display_name
		FROM memberships m JOIN groups g ON g.id = m.group_id
		WHERE m.account_id = $1 ORDER BY g.name, g.id`, accountID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (MyGroup, error) {
		var g MyGroup
		var role string
		err := r.Scan(&g.ID, &g.Name, &g.ParentID, &g.Frozen, &role, &g.DisplayName)
		g.Role = GroupRole(role)
		return g, err
	})
}

// GroupSummary is one group in the staff's list of every group.
type GroupSummary struct {
	Group
	Members int
}

// AllGroups lists every group, parents before children, for Owners and
// Deputies: they can manage groups they are not members of.
func (s *Service) AllGroups(ctx context.Context, actorID string) ([]GroupSummary, error) {
	if !s.isPlatformStaff(ctx, actorID) {
		return nil, ErrForbidden
	}
	rows, err := s.pool.Query(ctx, `
		SELECT g.id, g.name, coalesce(g.parent_id, ''), g.frozen,
			(SELECT count(*) FROM memberships m WHERE m.group_id = g.id),
			(SELECT max(depth) FROM group_paths p WHERE p.descendant_id = g.id) AS depth
		FROM groups g ORDER BY depth, g.name, g.id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (GroupSummary, error) {
		var g GroupSummary
		var depth int
		err := r.Scan(&g.ID, &g.Name, &g.ParentID, &g.Frozen, &g.Members, &depth)
		return g, err
	})
}

// PlatformRoles lists the platform roles an account holds.
func (s *Service) PlatformRoles(ctx context.Context, accountID string) []PlatformRole {
	roles := []PlatformRole{}
	for _, r := range []PlatformRole{Owner, Deputy} {
		if s.HasPlatformRole(ctx, accountID, r) {
			roles = append(roles, r)
		}
	}
	return roles
}
