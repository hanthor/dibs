package store

import "testing"

func TestIdeaStagePredicates(t *testing.T) {
	cases := []struct {
		status                    string
		offers                    int
		wantMatched, wantAccepted bool
	}{
		{StatusDraft, 0, false, false},
		{StatusDraft, 1, true, false},
		{StatusOffered, 1, true, false},
		{StatusDeclined, 1, true, false},
		{StatusAccepted, 1, true, true},
		{StatusIssueLaunched, 0, true, true},
		{StatusSettled, 1, true, true},
	}
	for _, c := range cases {
		i := &Idea{Status: c.status, Offers: make([]Offer, c.offers)}
		if i.Matched() != c.wantMatched || i.AcceptedOrLater() != c.wantAccepted {
			t.Errorf("%s/%d offers: matched=%v accepted=%v", c.status, c.offers, i.Matched(), i.AcceptedOrLater())
		}
		// funnel contract: accepted-or-later implies matched
		if i.AcceptedOrLater() && !i.Matched() {
			t.Errorf("%s: accepted but not matched", c.status)
		}
	}
}
