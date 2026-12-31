package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/ornixlabs-collab/amal-jamaat/server/internal/groups"
)

const (
	defaultLogLimit = 50
	maxLogLimit     = 200
)

func (h *handlers) groupRoutes(r chi.Router) {
	r.Get("/me/groups", h.myGroups)
	r.Post("/groups", h.createGroup)
	r.Get("/groups", h.allGroups)
	r.Post("/groups/{id}/move", h.moveGroup)
	r.Post("/groups/{id}/freeze", h.freezeGroup)
	r.Delete("/groups/{id}", h.disbandGroup)
	r.Put("/groups/{id}/members/{account}", h.putMember)
	r.Delete("/groups/{id}/members/{account}", h.removeMember)
	r.Post("/groups/{id}/leave", h.leaveGroup)
	r.Post("/groups/{id}/invites", h.createInvite)
	r.Post("/invites/redeem", h.redeemInvite)
	r.Put("/platform-roles/{account}/{role}", h.grantRole)
	r.Delete("/platform-roles/{account}/{role}", h.revokeRole)
	r.Get("/platform-roles", h.platformRoles)
	r.Get("/role-log", h.roleLog)
	r.Get("/settings", h.getSettings)
	r.Put("/settings", h.putSettings)
	r.Get("/notices", h.notices)
	r.Post("/notices", h.createNotice)
	r.Delete("/notices/{id}", h.deleteNotice)
}

// writeGroupError maps a groups error to a status and a stable code.
func writeGroupError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, groups.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "not allowed")
	case errors.Is(err, groups.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "no such group")
	case errors.Is(err, groups.ErrInvalid):
		writeError(w, http.StatusBadRequest, "invalid", "a value is missing or too long")
	case errors.Is(err, groups.ErrLastOwner):
		writeError(w, http.StatusConflict, "last_owner", "the platform must keep at least one owner")
	case errors.Is(err, groups.ErrCycle):
		writeError(w, http.StatusConflict, "cycle", "a group cannot move under itself")
	case errors.Is(err, groups.ErrFrozen):
		writeError(w, http.StatusConflict, "frozen", "the group is frozen")
	case errors.Is(err, groups.ErrInviteInvalid):
		writeError(w, http.StatusNotFound, "invite_invalid", "invite unknown, used up or expired")
	default:
		writeError(w, http.StatusInternalServerError, "internal", "something went wrong")
	}
}

// decode reads a JSON object body into dst and answers 400 on failure.
func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "body must be a JSON object")
		return false
	}
	return true
}

func done(w http.ResponseWriter, err error) {
	if err != nil {
		writeGroupError(w, err)
		return
	}
	writeData(w, map[string]any{"ok": true})
}

func (h *handlers) myGroups(w http.ResponseWriter, r *http.Request) {
	list, err := h.groups.MyGroups(r.Context(), accountFrom(r))
	if err != nil {
		writeGroupError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(list))
	for _, g := range list {
		out = append(out, map[string]any{
			"id": g.ID, "name": g.Name, "parent_id": g.ParentID, "frozen": g.Frozen,
			"role": string(g.Role), "display_name": g.DisplayName,
		})
	}
	writeData(w, map[string]any{"groups": out})
}

// allGroups: every group, for Owners and Deputies.
func (h *handlers) allGroups(w http.ResponseWriter, r *http.Request) {
	list, err := h.groups.AllGroups(r.Context(), accountFrom(r))
	if err != nil {
		writeGroupError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(list))
	for _, g := range list {
		out = append(out, map[string]any{"id": g.ID, "name": g.Name, "parent_id": g.ParentID, "frozen": g.Frozen, "members": g.Members})
	}
	writeData(w, map[string]any{"groups": out})
}

func (h *handlers) createGroup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		ParentID string `json:"parent_id"`
	}
	if !decode(w, r, &req) {
		return
	}
	g, err := h.groups.CreateGroup(r.Context(), accountFrom(r), req.Name, req.ParentID)
	if err != nil {
		writeGroupError(w, err)
		return
	}
	writeData(w, map[string]any{"id": g.ID, "name": g.Name, "parent_id": g.ParentID})
}

func (h *handlers) moveGroup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ParentID string `json:"parent_id"`
	}
	if !decode(w, r, &req) {
		return
	}
	done(w, h.groups.MoveGroup(r.Context(), accountFrom(r), chi.URLParam(r, "id"), req.ParentID))
}

func (h *handlers) freezeGroup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Frozen bool `json:"frozen"`
	}
	if !decode(w, r, &req) {
		return
	}
	done(w, h.groups.SetFrozen(r.Context(), accountFrom(r), chi.URLParam(r, "id"), req.Frozen))
}

func (h *handlers) disbandGroup(w http.ResponseWriter, r *http.Request) {
	done(w, h.groups.DisbandGroup(r.Context(), accountFrom(r), chi.URLParam(r, "id")))
}

func (h *handlers) putMember(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DisplayName string `json:"display_name"`
		Role        string `json:"role"`
	}
	if !decode(w, r, &req) {
		return
	}
	done(w, h.groups.AddMember(r.Context(), accountFrom(r), chi.URLParam(r, "id"),
		chi.URLParam(r, "account"), req.DisplayName, groups.GroupRole(req.Role)))
}

func (h *handlers) createInvite(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Uses     int `json:"uses"`
		TTLHours int `json:"ttl_hours"`
	}
	if !decode(w, r, &req) {
		return
	}
	ttl := time.Duration(req.TTLHours) * time.Hour
	inv, err := h.groups.CreateInvite(r.Context(), accountFrom(r), chi.URLParam(r, "id"), req.Uses, ttl)
	if err != nil {
		writeGroupError(w, err)
		return
	}
	writeData(w, map[string]any{"code": inv.Code, "expires_at": inv.ExpiresAt.Format(time.RFC3339)})
}

func (h *handlers) redeemInvite(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code        string `json:"code"`
		DisplayName string `json:"display_name"`
	}
	if !decode(w, r, &req) {
		return
	}
	done(w, h.groups.RedeemInvite(r.Context(), accountFrom(r), req.Code, req.DisplayName))
}

func parseRole(w http.ResponseWriter, r *http.Request) (groups.PlatformRole, bool) {
	role := groups.PlatformRole(chi.URLParam(r, "role"))
	if role != groups.Owner && role != groups.Deputy {
		writeGroupError(w, groups.ErrInvalid)
		return "", false
	}
	return role, true
}

func (h *handlers) grantRole(w http.ResponseWriter, r *http.Request) {
	if role, ok := parseRole(w, r); ok {
		done(w, h.groups.GrantPlatformRole(r.Context(), accountFrom(r), chi.URLParam(r, "account"), role))
	}
}

func (h *handlers) revokeRole(w http.ResponseWriter, r *http.Request) {
	if role, ok := parseRole(w, r); ok {
		done(w, h.groups.RevokePlatformRole(r.Context(), accountFrom(r), chi.URLParam(r, "account"), role))
	}
}

func (h *handlers) roleLog(w http.ResponseWriter, r *http.Request) {
	limit := defaultLogLimit
	if n, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && n > 0 {
		limit = min(n, maxLogLimit)
	}
	entries, err := h.groups.RoleLog(r.Context(), accountFrom(r), limit)
	if err != nil {
		writeGroupError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(entries))
	for _, e := range entries {
		out = append(out, map[string]any{
			"actor_id": e.ActorID, "target_id": e.TargetID, "action": e.Action,
			"detail": e.Detail, "at": e.At.UTC().Format(time.RFC3339),
		})
	}
	writeData(w, map[string]any{"entries": out})
}

func writeLeft(w http.ResponseWriter, deleted bool, err error) {
	if err != nil {
		writeGroupError(w, err)
		return
	}
	writeData(w, map[string]any{"ok": true, "account_deleted": deleted})
}

// leaveGroup: leaving the last group deletes the account and its data.
func (h *handlers) leaveGroup(w http.ResponseWriter, r *http.Request) {
	deleted, err := h.groups.LeaveGroup(r.Context(), accountFrom(r), chi.URLParam(r, "id"))
	writeLeft(w, deleted, err)
}

func (h *handlers) removeMember(w http.ResponseWriter, r *http.Request) {
	deleted, err := h.groups.RemoveMember(r.Context(), accountFrom(r), chi.URLParam(r, "id"), chi.URLParam(r, "account"))
	writeLeft(w, deleted, err)
}

// getSettings: Owners and Deputies only.
func (h *handlers) getSettings(w http.ResponseWriter, r *http.Request) {
	if !h.groups.HasPlatformRole(r.Context(), accountFrom(r), groups.Owner) && !h.groups.HasPlatformRole(r.Context(), accountFrom(r), groups.Deputy) {
		writeGroupError(w, groups.ErrForbidden)
		return
	}
	st, err := h.groups.Settings(r.Context())
	if err != nil {
		writeGroupError(w, err)
		return
	}
	writeData(w, st)
}

func (h *handlers) putSettings(w http.ResponseWriter, r *http.Request) {
	var st groups.Settings
	if !decode(w, r, &st) {
		return
	}
	done(w, h.groups.UpdateSettings(r.Context(), accountFrom(r), st))
}

// notices: every signed-in account sees the live notices.
func (h *handlers) notices(w http.ResponseWriter, r *http.Request) {
	list, err := h.groups.ActiveNotices(r.Context())
	if err != nil {
		writeGroupError(w, err)
		return
	}
	if list == nil {
		list = []groups.Notice{}
	}
	writeData(w, map[string]any{"notices": list})
}

func (h *handlers) createNotice(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title string    `json:"title"`
		Body  string    `json:"body"`
		Until time.Time `json:"until"`
	}
	if !decode(w, r, &req) {
		return
	}
	n, err := h.groups.CreateNotice(r.Context(), accountFrom(r), req.Title, req.Body, req.Until)
	if err != nil {
		writeGroupError(w, err)
		return
	}
	writeData(w, n)
}

func (h *handlers) deleteNotice(w http.ResponseWriter, r *http.Request) {
	done(w, h.groups.DeleteNotice(r.Context(), accountFrom(r), chi.URLParam(r, "id")))
}

func (h *handlers) platformRoles(w http.ResponseWriter, r *http.Request) {
	holders, err := h.groups.PlatformRoleHolders(r.Context(), accountFrom(r))
	if err != nil {
		writeGroupError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(holders))
	for _, x := range holders {
		out = append(out, map[string]any{
			"account_id": x.AccountID, "role": string(x.Role), "display_name": x.DisplayName,
			"given_by": x.GivenBy, "given_at": x.GivenAt.UTC().Format(time.RFC3339),
		})
	}
	writeData(w, map[string]any{"holders": out})
}
