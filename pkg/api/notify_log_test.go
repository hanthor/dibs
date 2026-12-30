package api

import (
	"testing"

	"github.com/hivecommons/dibs/pkg/notify"
	"github.com/hivecommons/dibs/pkg/registry"
	"github.com/hivecommons/dibs/pkg/store"
)

// newFaultyNotifier wraps a real store in the faultNotifier with Add always
// failing, so the best-effort notification paths can be driven through
// their error arm.
func newFaultyNotifier(t *testing.T) *faultNotifier {
	t.Helper()
	ns, err := notify.New(t.TempDir())
	if err != nil {
		t.Fatalf("notify.New: %v", err)
	}
	return &faultNotifier{Notifier: ns, addErr: errBoom}
}

// TestNotifyAddWarnCarriesIdentifiers pins the issue #826 contract: a
// failed notification write logs the kind and idea_id alongside the error,
// so a dropped notification can be attributed to a feed and an idea
// instead of guessed from a bare error.
func TestNotifyAddWarnCarriesIdentifiers(t *testing.T) {
	a, _ := newAPIFixture(t)
	a.Notify = newFaultyNotifier(t)
	logs := captureLogs(t)

	a.notifyAdd("alice", notify.KindOffer, "You have an offer", "idea-7", "org/repo")

	r, ok := logs.find("api adding notification failed")
	if !ok {
		t.Fatalf("no api adding notification failed record logged; got %+v", logs.records)
	}
	if kind := recordAttr(r, "kind"); kind != notify.KindOffer {
		t.Fatalf("kind attr = %q, want %q", kind, notify.KindOffer)
	}
	if id := recordAttr(r, "idea_id"); id != "idea-7" {
		t.Fatalf("idea_id attr = %q, want idea-7", id)
	}
	if e := recordAttr(r, "err"); e != errBoom.Error() {
		t.Fatalf("err attr = %q, want the underlying %q", e, errBoom.Error())
	}
}

// TestMatchNotifierWarnCarriesIdentifiers covers the fresh-match path: the
// same identifiers on its Warn line, for both the author and the repo
// owner notification.
func TestMatchNotifierWarnCarriesIdentifiers(t *testing.T) {
	n := &MatchNotifier{Notify: newFaultyNotifier(t)}
	logs := captureLogs(t)

	n.NewMatch("alice", "olivia",
		&store.Idea{ID: "i9", Title: "T", Visibility: store.VisibilityPublic},
		&registry.RepoProfile{RepoID: "org/repo", Owner: "olivia"}, 0.9)

	r, ok := logs.find("api adding match notification failed")
	if !ok {
		t.Fatalf("no api adding match notification failed record logged; got %+v", logs.records)
	}
	if kind := recordAttr(r, "kind"); kind != notify.KindMatch {
		t.Fatalf("kind attr = %q, want %q", kind, notify.KindMatch)
	}
	if id := recordAttr(r, "idea_id"); id != "i9" {
		t.Fatalf("idea_id attr = %q, want i9", id)
	}
	if e := recordAttr(r, "err"); e != errBoom.Error() {
		t.Fatalf("err attr = %q, want the underlying %q", e, errBoom.Error())
	}
}
