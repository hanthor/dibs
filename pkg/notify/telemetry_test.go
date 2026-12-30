package notify

import (
	"bytes"
	"errors"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
)

func TestNoteOutcomesRecordAndSnapshot(t *testing.T) {
	n := newNoteOutcomes()
	n.record(KindOffer, nil)
	n.record(KindOffer, errors.New("boom"))
	n.record(KindOffer, errors.New("boom"))
	n.record(KindMatch, errors.New("boom"))
	n.record("user-controlled-"+"junk", nil)
	got := n.snapshotAndReset()
	want := []noteSample{
		{KindMatch, outcomeError, 1},
		{KindOffer, outcomeError, 2},
		{KindOffer, outcomeOK, 1},
	}
	if len(got) != len(want) {
		t.Fatalf("snapshot = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("sample %d = %v, want %v", i, got[i], want[i])
		}
	}
	if again := n.snapshotAndReset(); again != nil {
		t.Fatalf("snapshot after reset = %v, want nil", again)
	}
}

func TestNoteOutcomesLogSnapshot(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	n := newNoteOutcomes()
	n.record(KindOffer, nil)
	n.record(KindMatch, errors.New("boom"))
	n.logSnapshot()
	out := buf.String()
	for _, want := range []string{
		`"msg":"metrics notifications","kind":"offer","outcome":"ok","count":1`,
		`"msg":"metrics notifications","kind":"match","outcome":"error","count":1`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("log missing %s:\n%s", want, out)
		}
	}
	if again := n.snapshotAndReset(); again != nil {
		t.Fatalf("logSnapshot must reset counts, got %v", again)
	}
	buf.Reset()
	n.logSnapshot()
	if strings.Contains(buf.String(), `"msg":"metrics notifications"`) {
		t.Errorf("second flush repeated window counts:\n%s", buf.String())
	}
}

// TestStoreAddRecordsOutcomes pins the issue #826 contract at the choke
// point: a successful Add counts an ok outcome, a failed persist counts an
// error outcome, so an unwritable notifications.json is visible in
// /metrics rather than only in the caller's Warn line.
func TestStoreAddRecordsOutcomes(t *testing.T) {
	noteStats.snapshotAndReset()
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	mustAdd(t, s, "alice", KindOffer, "hello")

	s.path = filepath.Join(dir, "missing", "notifications.json")
	if err := s.Add("alice", KindMatch, "again", "idea1", "org/repo"); err == nil {
		t.Fatal("Add: want persist error")
	}
	got := noteStats.snapshotAndReset()
	want := []noteSample{
		{KindMatch, outcomeError, 1},
		{KindOffer, outcomeOK, 1},
	}
	if len(got) != len(want) {
		t.Fatalf("snapshot = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("sample %d = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestNoteOutcomesWriteProm(t *testing.T) {
	n := newNoteOutcomes()
	n.record(KindMatch, nil)
	n.snapshotAndReset()
	n.record(KindMatch, nil)
	n.record(KindMatch, nil)
	n.record(KindOffer, errors.New("boom"))

	var buf bytes.Buffer
	n.writeProm(&buf)
	out := buf.String()
	for _, want := range []string{
		"# HELP dibs_notifications_total In-app notification writes by kind and outcome.\n",
		"# TYPE dibs_notifications_total counter\n",
		`dibs_notifications_total{kind="match",outcome="ok"} 3` + "\n",
		`dibs_notifications_total{kind="match",outcome="error"} 0` + "\n",
		`dibs_notifications_total{kind="offer",outcome="error"} 1` + "\n",
		`dibs_notifications_total{kind="moderation",outcome="ok"} 0` + "\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	// Every known kind is emitted with both outcomes, zero when unseen, so
	// increase() queries see a stable series.
	if got := strings.Count(out, "dibs_notifications_total{"); got != len(noteKinds)*2 {
		t.Errorf("emitted %d series, want %d (every kind x both outcomes):\n%s", got, len(noteKinds)*2, out)
	}
}
