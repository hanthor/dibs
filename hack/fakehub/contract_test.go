package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/hivecommons/dibs/pkg/auth"
	"github.com/hivecommons/dibs/pkg/registry"
)

// Parity checks between the recorded hub responses and what Dibs decodes.
// If the hub renames or drops a field, re-recording the fixtures makes these
// fail instead of Dibs silently decoding zero values.

func jsonFields(t reflect.Type) map[string]bool {
	m := map[string]bool{}
	for i := 0; i < t.NumField(); i++ {
		name := strings.Split(t.Field(i).Tag.Get("json"), ",")[0]
		if name != "" && name != "-" {
			m[name] = true
		}
	}
	return m
}

// hubFed are the fields the hub supplies; the rest of RepoProfile is local.
var hubFed = []string{"repoID", "hiveID", "owner", "description", "contributeURL"}

func TestFixtures_NoUnknownKeys(t *testing.T) {
	var repos []map[string]any
	raw, err := os.ReadFile("testdata/dibs-repos.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &repos); err != nil || len(repos) == 0 {
		t.Fatalf("repos fixture: %v (%d entries)", err, len(repos))
	}
	known := jsonFields(reflect.TypeOf(registry.RepoProfile{}))
	for _, r := range repos {
		for k := range r {
			if !known[k] {
				t.Errorf("hub sends repo key %q that registry.RepoProfile does not decode", k)
			}
		}
		for _, k := range hubFed {
			if _, ok := r[k]; !ok {
				t.Errorf("hub repo %v lacks %q", r["repoID"], k)
			}
		}
	}

	var who map[string]any
	raw, err = os.ReadFile("testdata/whoami.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &who); err != nil {
		t.Fatal(err)
	}
	knownID := jsonFields(reflect.TypeOf(auth.Identity{}))
	for k := range who {
		if !knownID[k] {
			t.Errorf("hub sends whoami key %q that auth.Identity does not decode", k)
		}
	}
	if who["username"] == "" || who["username"] == nil {
		t.Error("whoami fixture has no username")
	}
}

func TestFixtures_DecodeThroughClientsAndOwnerMatchesWhoAmI(t *testing.T) {
	whoami, err := os.ReadFile("testdata/whoami.json")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case auth.WhoAmIPath:
			_, _ = w.Write(whoami)
		case registry.ReposPath:
			_, _ = w.Write(reposFixture)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	id, err := (&auth.HTTPHubClient{BaseURL: srv.URL, Client: srv.Client()}).WhoAmI(context.Background(), "x")
	if err != nil {
		t.Fatalf("WhoAmI: %v", err)
	}
	repos, err := (&registry.HTTPHubClient{BaseURL: srv.URL, Client: srv.Client(), GitHubAPI: srv.URL}).ListRepos(context.Background())
	if err != nil {
		t.Fatalf("ListRepos: %v", err)
	}
	if len(repos) == 0 {
		t.Fatal("no repos decoded")
	}
	for _, rp := range repos {
		if rp.RepoID == "" || rp.HiveID == "" || rp.Description == "" || rp.ContributeURL == "" {
			t.Errorf("decoded repo has zero hub-fed field: %+v", rp)
		}
	}
	// The hub guarantees the feed's owner is byte-identical to the username
	// whoami reports; Dibs' "your repos" matching depends on it.
	if !bytes.Equal([]byte(repos[0].Owner), []byte(id.Username)) {
		t.Fatalf("feed owner %q != whoami username %q", repos[0].Owner, id.Username)
	}
}
