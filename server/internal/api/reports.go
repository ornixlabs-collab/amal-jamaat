package api

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/ornixlabs-collab/amal-jamaat/server/internal/reports"
	"github.com/ornixlabs-collab/amal-jamaat/server/internal/rules"
)

func (h *handlers) reportRoutes(r chi.Router) {
	r.Get("/me/items", h.myItems)
	r.Put("/me/items/{item}", h.putOwnItem)
	r.Delete("/me/items/{item}", h.deleteOwnItem)
	r.Post("/groups/{id}/items", h.putGroupItem)
	r.Delete("/groups/{id}/items/{item}", h.deleteGroupItem)
	r.Post("/sync/logs", h.pushLogs)
	r.Get("/reports/{account}/{day}", h.dayReport)
	r.Get("/me/views", h.myViews)
	r.Get("/groups/{id}/report", h.groupReport)
	r.Get("/sync/changes", h.changes)
}

func writeReportError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, reports.ErrInvalid):
		writeError(w, http.StatusBadRequest, "invalid", "a value is missing or out of range")
	case errors.Is(err, reports.ErrTooMany):
		writeError(w, http.StatusRequestEntityTooLarge, "too_many", "send at most "+strconv.Itoa(reports.MaxPushLogs)+" logs at once")
	default:
		writeGroupError(w, err)
	}
}

type itemBody struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Target   int    `json:"target"`
	Schedule string `json:"schedule"`
	Days     []int  `json:"days"`
	Required bool   `json:"required"`
	Key      string `json:"key"`
	Category string `json:"category"`
}

func (b itemBody) item() reports.Item {
	return reports.Item{ID: b.ID, Name: b.Name, Kind: rules.Kind(b.Kind), Target: b.Target,
		Schedule: rules.Schedule(b.Schedule), Days: b.Days, Required: b.Required, Key: b.Key, Category: b.Category}
}

func itemJSON(it reports.Item) map[string]any {
	days := it.Days
	if days == nil {
		days = []int{}
	}
	return map[string]any{"id": it.ID, "name": it.Name, "kind": string(it.Kind), "target": it.Target,
		"schedule": string(it.Schedule), "days": days, "required": it.Required, "key": it.Key, "category": it.Category, "own": it.Own}
}

func (h *handlers) deleteOwnItem(w http.ResponseWriter, r *http.Request) {
	if err := h.reports.DeleteOwnItem(r.Context(), accountFrom(r), chi.URLParam(r, "item")); err != nil {
		writeReportError(w, err)
		return
	}
	writeData(w, map[string]any{"ok": true})
}

func (h *handlers) myItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.reports.ItemsFor(r.Context(), accountFrom(r))
	if err != nil {
		writeReportError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, it := range items {
		out = append(out, itemJSON(it))
	}
	writeData(w, map[string]any{"items": out})
}

func (h *handlers) putOwnItem(w http.ResponseWriter, r *http.Request) {
	var b itemBody
	if !decode(w, r, &b) {
		return
	}
	b.ID = chi.URLParam(r, "item")
	it, err := h.reports.PutOwnItem(r.Context(), accountFrom(r), b.item())
	if err != nil {
		writeReportError(w, err)
		return
	}
	writeData(w, itemJSON(it))
}

func (h *handlers) putGroupItem(w http.ResponseWriter, r *http.Request) {
	var b itemBody
	if !decode(w, r, &b) {
		return
	}
	it, err := h.reports.PutGroupItem(r.Context(), accountFrom(r), chi.URLParam(r, "id"), b.item())
	if err != nil {
		writeReportError(w, err)
		return
	}
	writeData(w, itemJSON(it))
}

func (h *handlers) deleteGroupItem(w http.ResponseWriter, r *http.Request) {
	err := h.reports.DeleteGroupItem(r.Context(), accountFrom(r), chi.URLParam(r, "id"), chi.URLParam(r, "item"))
	if err != nil {
		writeReportError(w, err)
		return
	}
	writeData(w, map[string]any{"ok": true})
}

func (h *handlers) pushLogs(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Logs []struct {
			ItemID    string    `json:"item_id"`
			Day       string    `json:"day"`
			Done      bool      `json:"done"`
			Count     int       `json:"count"`
			Jamaat    bool      `json:"jamaat"`
			ChangedAt time.Time `json:"changed_at"`
		} `json:"logs"`
	}
	if !decode(w, r, &req) {
		return
	}
	logs := make([]reports.Log, 0, len(req.Logs))
	for _, l := range req.Logs {
		logs = append(logs, reports.Log{ItemID: l.ItemID, Day: l.Day, Done: l.Done, Count: l.Count, Jamaat: l.Jamaat, ChangedAt: l.ChangedAt})
	}
	res, err := h.reports.PushLogs(r.Context(), accountFrom(r), logs)
	if err != nil {
		writeReportError(w, err)
		return
	}
	writeData(w, res)
}

func (h *handlers) dayReport(w http.ResponseWriter, r *http.Request) {
	rep, err := h.reports.DayReport(r.Context(), accountFrom(r), chi.URLParam(r, "account"), chi.URLParam(r, "day"))
	if err != nil {
		writeReportError(w, err)
		return
	}
	writeData(w, rep)
}

func (h *handlers) myViews(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	views, err := h.reports.ViewsOf(r.Context(), accountFrom(r), limit)
	if err != nil {
		writeReportError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(views))
	for _, v := range views {
		out = append(out, map[string]any{
			"viewer_id": v.ViewerID, "viewer_name": v.ViewerName, "viewer_role": v.ViewerRole,
			"day": v.Day, "at": v.At.UTC().Format(time.RFC3339),
		})
	}
	writeData(w, map[string]any{"views": out})
}

func (h *handlers) groupReport(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	rep, err := h.reports.GroupReport(r.Context(), accountFrom(r), chi.URLParam(r, "id"), q.Get("from"), q.Get("to"))
	if err != nil {
		writeReportError(w, err)
		return
	}
	writeData(w, rep)
}

// changes: items changed after ?since (RFC 3339); without it, everything.
func (h *handlers) changes(w http.ResponseWriter, r *http.Request) {
	var since time.Time
	if raw := r.URL.Query().Get("since"); raw != "" {
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			writeReportError(w, reports.ErrInvalid)
			return
		}
		since = t
	}
	ch, err := h.reports.Changes(r.Context(), accountFrom(r), since)
	if err != nil {
		writeReportError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(ch.Items))
	for _, it := range ch.Items {
		m := itemJSON(it)
		m["deleted"] = it.Deleted
		out = append(out, m)
	}
	writeData(w, map[string]any{"items": out, "server_time": ch.ServerTime.UTC().Format(time.RFC3339)})
}
