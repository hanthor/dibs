package notify

import (
	"fmt"
	"io"
	"log/slog"
	"sort"
	"sync"
	"time"
)

// Outcome values for the notification counter.
const (
	outcomeOK    = "ok"
	outcomeError = "error"
)

// noteKinds is the closed label set of notification kinds, mirroring the
// Kind constants above: the only values ever used as counter keys, so the
// counter stays bounded (no per-user, per-idea or per-repo labels —
// identities never reach a metric).
var noteKinds = []string{KindMatch, KindOffer, KindAccepted, KindDeclined, KindIssue, KindModeration}

var noteKindSet = map[string]bool{
	KindMatch: true, KindOffer: true, KindAccepted: true,
	KindDeclined: true, KindIssue: true, KindModeration: true,
}

type noteKey struct{ Kind, Outcome string }

type noteSample struct {
	Kind, Outcome string
	Count         int64
}

// noteOutcomes counts notification writes by (kind, outcome), so a
// notifications.json that has become unwritable is visible as error
// outcomes instead of only as Warn lines the requests never surfaced
// (issue #826). Window counts feed the log and are reset; totals are
// cumulative for /metrics.
type noteOutcomes struct {
	mu     sync.Mutex
	counts map[noteKey]int64
	totals map[noteKey]int64
}

var noteStats = newNoteOutcomes()

func newNoteOutcomes() *noteOutcomes {
	return &noteOutcomes{counts: map[noteKey]int64{}, totals: map[noteKey]int64{}}
}

// record counts one notification write attempt. Unknown kinds are ignored
// so labels stay bounded, mirroring RecordJob (pkg/server/jobmetrics.go).
func (n *noteOutcomes) record(kind string, err error) {
	if !noteKindSet[kind] {
		return
	}
	outcome := outcomeOK
	if err != nil {
		outcome = outcomeError
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	n.counts[noteKey{kind, outcome}]++
	n.totals[noteKey{kind, outcome}]++
}

// WritePrometheus writes the cumulative notification totals in Prometheus
// text exposition format. Every known kind is emitted with both outcomes
// (zero when unseen) so increase() queries see a stable series.
func WritePrometheus(w io.Writer) { noteStats.writeProm(w) }

func (n *noteOutcomes) writeProm(w io.Writer) {
	n.mu.Lock()
	defer n.mu.Unlock()
	fmt.Fprintln(w, "# HELP dibs_notifications_total In-app notification writes by kind and outcome.")
	fmt.Fprintln(w, "# TYPE dibs_notifications_total counter")
	for _, kind := range noteKinds {
		for _, outcome := range []string{outcomeError, outcomeOK} {
			fmt.Fprintf(w, "dibs_notifications_total{kind=%q,outcome=%q} %d\n", kind, outcome, n.totals[noteKey{kind, outcome}])
		}
	}
}

// snapshotAndReset returns the window counts sorted deterministically and
// clears them; cumulative totals are untouched.
func (n *noteOutcomes) snapshotAndReset() []noteSample {
	n.mu.Lock()
	defer n.mu.Unlock()
	if len(n.counts) == 0 {
		return nil
	}
	samples := make([]noteSample, 0, len(n.counts))
	for k, c := range n.counts {
		samples = append(samples, noteSample{Kind: k.Kind, Outcome: k.Outcome, Count: c})
	}
	n.counts = map[noteKey]int64{}
	sort.Slice(samples, func(a, b int) bool {
		if samples[a].Kind != samples[b].Kind {
			return samples[a].Kind < samples[b].Kind
		}
		return samples[a].Outcome < samples[b].Outcome
	})
	return samples
}

// logSnapshot flushes window counts to the log.
func (n *noteOutcomes) logSnapshot() {
	for _, s := range n.snapshotAndReset() {
		slog.Info("metrics notifications", "kind", s.Kind, "outcome", s.Outcome, "count", s.Count)
	}
}

// LogNotificationsPeriodically flushes the notification outcome counters on
// a fixed interval. Blocks; run it in a goroutine.
func LogNotificationsPeriodically(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		noteStats.logSnapshot()
	}
}
