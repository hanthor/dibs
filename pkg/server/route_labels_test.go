package server

import (
	"net/http"
	"strings"
	"testing"

	"github.com/hivecommons/dibs/pkg/api"
	"github.com/hivecommons/dibs/pkg/deps"
)

// routeRecorder remembers the patterns registered on it (ServeMux cannot
// list them).
type routeRecorder struct{ patterns []string }

func (r *routeRecorder) HandleFunc(p string, _ func(http.ResponseWriter, *http.Request)) {
	r.patterns = append(r.patterns, p)
}

func (r *routeRecorder) Handle(p string, _ http.Handler) { r.patterns = append(r.patterns, p) }

// TestRouteGroupCoversServedSurface keeps metrics.go's hand-maintained label
// allow-lists in step with the routes actually registered, in both
// directions: no served /api segment may collapse into api/other, and no
// apiRouteSegments entry may name a segment nothing serves.
func TestRouteGroupCoversServedSurface(t *testing.T) {
	for _, base := range []string{"", "/ideas"} {
		rec := &routeRecorder{}
		a := api.NewFromDeps(deps.Deps{})
		a.Register(rec, base)
		registerPublicAPI(rec, base, a)

		served := map[string]bool{}
		assets := map[string]bool{}
		for _, pat := range rec.patterns {
			_, path, _ := strings.Cut(pat, " ")
			p := strings.TrimPrefix(path, base)
			if rest, ok := strings.CutPrefix(p, "/api/"); ok {
				seg, _, _ := strings.Cut(rest, "/")
				served[seg] = true
				if got := routeGroup(base, path); got != "api/"+seg {
					t.Errorf("base %q: %s labelled %q, want api/%s (add %q to apiRouteSegments)", base, pat, got, seg, seg)
				}
			} else if name := strings.TrimPrefix(p, "/"); uiAssets[name] != "" {
				assets[name] = true
			}
		}
		for seg := range apiRouteSegments {
			if !served[seg] {
				t.Errorf("base %q: apiRouteSegments has %q but no route serves it", base, seg)
			}
		}
		for name := range uiAssets {
			if !assets[name] {
				t.Errorf("base %q: uiAssets %q is not registered", base, name)
			}
			if got := routeGroup(base, base+"/"+name); got != "ui_asset" {
				t.Errorf("base %q: asset %q labelled %q, want ui_asset", base, name, got)
			}
		}
	}
}
