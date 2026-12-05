package aethersdk

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"
)

func TestReplyKindsMapLikeRust(t *testing.T) {
	cases := map[string]ErrorKind{"capability": KindCapability, "model": KindModel, "invalid_payload": KindInvalidRequest,
		"not_implemented": KindNotImplemented, "unknown_command": KindUnknownCommand, "db": KindDatabase,
		"anything else": KindKernel, "denied": KindMessage, "refused": KindMessage}
	for kind, want := range cases {
		err := checkReply(json.RawMessage(`{"error":"why","kind":"` + kind + `"}`))
		if e, ok := err.(*Error); !ok || e.Kind != want {
			t.Errorf("%s: got %#v want %s", kind, err, want)
		}
	}
	if checkReply(json.RawMessage(`{"ok":true,"data":{"error":"x","kind":"y"}}`)) != nil {
		t.Error("a successful reply was taken for a failure")
	}
	if checkReply(json.RawMessage(`[1,2]`)) != nil {
		t.Error("a list reply was taken for a failure")
	}
}

func TestConflictedWritesRetryFiveTimes(t *testing.T) {
	var tries int32
	k := NewMockKernel().Reply("db::create", func(json.RawMessage) any {
		if atomic.AddInt32(&tries, 1) <= 2 {
			return map[string]any{"error": "Transaction conflict: this transaction can be retried", "kind": "db"}
		}
		return map[string]any{"ok": true, "data": map[string]any{"id": "x"}}
	})
	c := New(k.Host)
	if _, err := c.DB.Create(context.Background(), "m", map[string]any{"a": 1}); err != nil || tries != 3 {
		t.Fatalf("err=%v tries=%d", err, tries)
	}
	tries = -100
	if _, err := c.DB.Create(context.Background(), "m", map[string]any{"a": 1}); err == nil || !strings.Contains(err.Error(), "conflict") {
		t.Fatalf("want a conflict error, got %v", err)
	}
	k2 := NewMockKernel().Reply("db::find", func(json.RawMessage) any {
		atomic.AddInt32(&tries, 1)
		return map[string]any{"error": "Transaction conflict", "kind": "db"}
	})
	tries = 0
	_, _ = New(k2.Host).DB.Find("m").All(context.Background())
	if tries != 1 {
		t.Fatalf("a read was sent %d times", tries)
	}
}

func TestRecordHelpers(t *testing.T) {
	r := (&Client{}).Records
	rec := map[string]any{"a": "x", "b": "", "c": 3.0, "on": true, "off": false}
	if v, ok := r.Text(rec, "a"); !ok || v != "x" {
		t.Error("text a")
	}
	if _, ok := r.Text(rec, "b"); ok {
		t.Error("empty text counts as none")
	}
	if got := r.Pick(rec, "a", "missing"); len(got) != 1 || got["a"] != "x" {
		t.Errorf("pick: %v", got)
	}
	if !r.IsOff(rec, "off") || r.IsOff(rec, "on") || r.IsOff(rec, "absent") {
		t.Error("is_off")
	}
	if _, err := r.IDOf(rec); err == nil {
		t.Error("no id")
	}
	if !AllFilter().MatchesAll() || Equal("a", 1).MatchesAll() {
		t.Error("matches_all")
	}
}
