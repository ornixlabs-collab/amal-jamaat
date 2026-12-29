package ratelimit

import (
	"testing"
	"time"
)

func TestAllowsUpToTheLimitPerWindow(t *testing.T) {
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	l := New(3, time.Minute, func() time.Time { return now })

	for i := range 3 {
		if ok, _ := l.Allow("a"); !ok {
			t.Fatalf("request %d refused", i+1)
		}
	}
	ok, retry := l.Allow("a")

	if ok {
		t.Fatal("fourth request in the window was allowed")
	}
	if retry <= 0 || retry > time.Minute {
		t.Errorf("retry after = %v", retry)
	}
}

func TestKeysAreCountedApart(t *testing.T) {
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	l := New(1, time.Minute, func() time.Time { return now })

	okA, _ := l.Allow("a")
	okB, _ := l.Allow("b")

	if !okA || !okB {
		t.Error("one key's use must not limit another")
	}
}

func TestANewWindowStartsFresh(t *testing.T) {
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	l := New(1, time.Minute, func() time.Time { return now })
	l.Allow("a")

	now = now.Add(time.Minute)
	ok, _ := l.Allow("a")

	if !ok {
		t.Error("a new window should allow again")
	}
}

func TestOldWindowsAreForgotten(t *testing.T) {
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	l := New(5, time.Minute, func() time.Time { return now })
	for _, k := range []string{"a", "b", "c"} {
		l.Allow(k)
	}

	now = now.Add(2 * time.Minute)
	l.Allow("d")

	if n := l.Len(); n != 1 {
		t.Errorf("kept %d keys, want only the current window's 1", n)
	}
}
