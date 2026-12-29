package api

import (
	"net/http"
	"testing"
	"time"
)

func TestSyncAndReportsOverHTTP(t *testing.T) {
	s := newPGServer(t)
	s.now = time.Date(2026, 12, 25, 14, 0, 0, 0, time.UTC)
	karim, yusuf, ali, zainab := s.owner(), s.user(), s.user(), s.user()
	g := s.ok("POST", "/v1/groups", karim, map[string]any{"name": "Masjid"})["id"].(string)
	s.ok("PUT", "/v1/groups/"+g+"/members/"+yusuf.id, karim, map[string]any{"display_name": "Yusuf", "role": "admin"})
	s.ok("PUT", "/v1/groups/"+g+"/members/"+ali.id, karim, map[string]any{"display_name": "Ali", "role": "member"})

	fajr := s.ok("POST", "/v1/groups/"+g+"/items", yusuf, map[string]any{"name": "Fajr", "kind": "check", "schedule": "daily", "required": true})["id"].(string)
	s.ok("PUT", "/v1/me/items/ali-duha-0001", ali, map[string]any{"name": "Duha", "kind": "check", "schedule": "daily"})
	items := s.ok("GET", "/v1/me/items", ali, nil)["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("ali's items = %+v", items)
	}

	res := s.ok("POST", "/v1/sync/logs", ali, map[string]any{"logs": []map[string]any{
		{"item_id": fajr, "day": "2026-12-25", "done": true, "jamaat": true, "changed_at": "2026-12-25T13:59:00Z"},
		{"item_id": "ali-duha-0001", "day": "2026-12-25", "done": false, "changed_at": "2026-12-25T13:59:00Z"},
		{"item_id": fajr, "day": "2026-12-30", "done": true, "changed_at": "2026-12-25T13:59:00Z"},
	}})
	if res["accepted"].(float64) != 2 || res["rejected"].(float64) != 1 {
		t.Errorf("push = %+v", res)
	}

	rep := s.ok("GET", "/v1/reports/"+ali.id+"/2026-12-25", yusuf, nil)
	score := rep["score"].(map[string]any)
	if score["done"].(float64) != 1 || score["total"].(float64) != 2 {
		t.Errorf("score = %+v", score)
	}
	s.fails("GET", "/v1/reports/"+ali.id+"/2026-12-25", zainab, nil, http.StatusForbidden, "forbidden")
	s.fails("GET", "/v1/reports/"+ali.id+"/25-12-2026", yusuf, nil, http.StatusBadRequest, "invalid")

	views := s.ok("GET", "/v1/me/views", ali, nil)["views"].([]any)
	if len(views) != 1 || views[0].(map[string]any)["viewer_id"] != yusuf.id || views[0].(map[string]any)["at"] != "2026-12-25T14:00:00Z" {
		t.Errorf("views = %+v", views)
	}

	s.ok("DELETE", "/v1/groups/"+g+"/items/"+fajr, yusuf, nil)
	if n := len(s.ok("GET", "/v1/me/items", ali, nil)["items"].([]any)); n != 1 {
		t.Errorf("after delete ali has %d items", n)
	}
}

func TestSyncRejectsBadRequests(t *testing.T) {
	s := newPGServer(t)
	ali := s.user()

	s.fails("POST", "/v1/sync/logs", ali, map[string]any{"logs": []map[string]any{{"item_id": "x", "day": "2026-12-25", "changed_at": "yesterday"}}}, http.StatusBadRequest, "bad_request")
	s.fails("PUT", "/v1/me/items/BAD_ID_0001", ali, map[string]any{"name": "D", "kind": "check", "schedule": "daily"}, http.StatusBadRequest, "invalid")
	s.fails("PUT", "/v1/me/items/ali-item-0001", ali, map[string]any{"name": "D", "kind": "magic", "schedule": "daily"}, http.StatusBadRequest, "invalid")
}

func TestGroupReportLeaveAndChangesOverHTTP(t *testing.T) {
	s := newPGServer(t)
	s.now = time.Date(2026, 12, 25, 14, 0, 0, 0, time.UTC)
	karim, yusuf, ali := s.owner(), s.user(), s.user()
	g := s.ok("POST", "/v1/groups", karim, map[string]any{"name": "Masjid"})["id"].(string)
	s.ok("PUT", "/v1/groups/"+g+"/members/"+yusuf.id, karim, map[string]any{"display_name": "Yusuf", "role": "admin"})
	s.ok("PUT", "/v1/groups/"+g+"/members/"+ali.id, karim, map[string]any{"display_name": "Ali", "role": "member"})
	fajr := s.ok("POST", "/v1/groups/"+g+"/items", yusuf, map[string]any{"name": "Fajr", "kind": "check", "schedule": "daily"})["id"].(string)
	s.ok("POST", "/v1/sync/logs", ali, map[string]any{"logs": []map[string]any{
		{"item_id": fajr, "day": "2026-12-25", "done": true, "changed_at": "2026-12-25T13:00:00Z"}}})

	rep := s.ok("GET", "/v1/groups/"+g+"/report?from=2026-12-25&to=2026-12-25", yusuf, nil)
	members := rep["members"].([]any)
	if len(members) != 2 || members[0].(map[string]any)["display_name"] != "Yusuf" {
		t.Errorf("report members = %+v", members)
	}
	s.fails("GET", "/v1/groups/"+g+"/report?from=2026-12-25&to=2026-12-25", ali, nil, http.StatusForbidden, "forbidden")
	s.fails("GET", "/v1/groups/"+g+"/report?from=bad&to=2026-12-25", yusuf, nil, http.StatusBadRequest, "invalid")

	ch := s.ok("GET", "/v1/sync/changes?since=2026-12-25T00:00:00Z", ali, nil)
	if n := len(ch["items"].([]any)); n != 1 || ch["server_time"] != "2026-12-25T14:00:00Z" {
		t.Errorf("changes = %+v", ch)
	}
	s.ok("GET", "/v1/sync/changes", ali, nil)
	s.fails("GET", "/v1/sync/changes?since=yesterday", ali, nil, http.StatusBadRequest, "invalid")

	left := s.ok("POST", "/v1/groups/"+g+"/leave", ali, nil)
	if left["account_deleted"] != true {
		t.Errorf("leave = %+v", left)
	}
	s.fails("GET", "/v1/me", ali, nil, http.StatusUnauthorized, "unauthorized")

	removed := s.ok("DELETE", "/v1/groups/"+g+"/members/"+yusuf.id, karim, nil)
	if removed["account_deleted"] != true {
		t.Errorf("remove = %+v", removed)
	}
}
