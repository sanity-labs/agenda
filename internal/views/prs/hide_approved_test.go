package prs

import (
	"testing"
	"time"

	"github.com/sanity-labs/agenda/internal/config"
)

// GitHub's search index lags a fresh approval: a fetch that lands after
// the one showing the PR approved can say REVIEW_REQUIRED again. The row
// must stay hidden instead of popping back dimmed, until the hold lapses.
func TestStaleFetchDoesNotResurrectApprovedRow(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	v := New(config.GitHubConfig{HideApproved: true, ShowReviewRequested: boolPtr(true)}, nil, nil, nil)
	v.SetSize(80, 60, 40)
	fetch := func(decision string) {
		v.Update(reviewListMsg{page: searchPage{prs: []pr{
			reviewRow("u1", 1, decision, "OPEN"), reviewRow("u2", 2, "REVIEW_REQUIRED", "OPEN"),
		}}})
	}

	fetch("REVIEW_REQUIRED")
	v.Update(reviewDoneMsg{url: "u1", what: "approved", state: "APPROVED"})
	fetch("APPROVED")
	fetch("REVIEW_REQUIRED") // stale response lands after the fresh one
	if shown := listedURLs(v); shown["u1"] || !shown["u2"] {
		t.Fatalf("stale fetch resurrected the approved row: %v", keys(shown))
	}

	v.held["u1"] = heldReview{state: "APPROVED", hidden: true, until: time.Now().Add(-time.Second)}
	fetch("REVIEW_REQUIRED")
	if !listedURLs(v)["u1"] {
		t.Error("an expired hold still hides the row")
	}
}
