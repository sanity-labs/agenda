package prs

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	tea "charm.land/bubbletea/v2"

	"github.com/sanity-labs/agenda/internal/config"
	"github.com/sanity-labs/agenda/internal/ui"
)

// mergeView is a view with one PR loaded and the merge action enabled.
func mergeView(t *testing.T, p pr) *View {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	v := New(config.GitHubConfig{Merge: true}, nil, nil, nil)
	v.SetSize(80, 60, 40)
	v.Update(mineMsg{page: searchPage{prs: []pr{p}}})
	return v
}

func mergeable(num int) pr {
	p := pr{Number: num, URL: "u", Title: "a thing", Mergeable: "MERGEABLE"}
	p.Repository.NameWithOwner = "o/r"
	return p
}

// Merging is irreversible, so it never happens on the keypress that
// selects it: the popup asks first and only "y" goes through.
func TestMergeAsksBeforeMerging(t *testing.T) {
	v := mergeView(t, mergeable(7))
	v.Update(tea.KeyPressMsg{Code: 'r'}) // open the popup
	if v.review == nil {
		t.Fatal("'r' did not open the review popup")
	}
	v.Update(tea.KeyPressMsg{Code: 'm'})
	if v.review.confirm != "merge" {
		t.Fatalf("confirm = %q, want the merge staged for confirmation", v.review.confirm)
	}
	if v.review.submitting {
		t.Error("the merge ran before it was confirmed")
	}
	overlay := v.Overlay()
	for _, want := range []string{"o/r#7", "a thing", "squash", "y to confirm"} {
		if !strings.Contains(overlay, want) {
			t.Errorf("confirmation is missing %q:\n%s", want, overlay)
		}
	}
}

// Any key but 'y' backs out, enter included: enter is what selected the
// entry, so treating it as consent would merge on a single keypress.
func TestAnythingButYCancelsTheMerge(t *testing.T) {
	for _, key := range []rune{'n', '\r', 'q', 'j'} {
		v := mergeView(t, mergeable(7))
		v.Update(tea.KeyPressMsg{Code: 'r'})
		v.Update(tea.KeyPressMsg{Code: 'm'})
		v.Update(tea.KeyPressMsg{Code: key})
		if v.review == nil {
			t.Fatalf("%q closed the whole popup", key)
		}
		if v.review.confirm != "" || v.review.submitting {
			t.Errorf("%q did not cancel: confirm=%q submitting=%v",
				key, v.review.confirm, v.review.submitting)
		}
	}
}

// A PR GitHub already says cannot land is refused with the reason, rather
// than shelling out and failing afterwards.
func TestMergeRefusesUnmergeablePRs(t *testing.T) {
	cases := []struct {
		name string
		mut  func(*pr)
		want string
	}{
		{"draft", func(p *pr) { p.IsDraft = true }, "draft"},
		{"conflicts", func(p *pr) { p.Mergeable = "CONFLICTING" }, "conflicts"},
		{"unknown", func(p *pr) { p.Mergeable = "UNKNOWN" }, "mergeability"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := mergeable(7)
			c.mut(&p)
			v := mergeView(t, p)
			v.Update(tea.KeyPressMsg{Code: 'r'})
			v.Update(tea.KeyPressMsg{Code: 'm'})
			if v.review.confirm != "" {
				t.Errorf("staged a merge for an unmergeable PR: %q", v.review.confirm)
			}
			if !strings.Contains(v.review.blocked, c.want) {
				t.Errorf("blocked = %q, want it to mention %q", v.review.blocked, c.want)
			}
		})
	}
}

// Auto-merge is for PRs that are not mergeable yet, so a pending
// mergeability check must not block it.
func TestAutoMergeAllowsPendingMergeability(t *testing.T) {
	p := mergeable(7)
	p.Mergeable = "UNKNOWN"
	v := mergeView(t, p)
	v.Update(tea.KeyPressMsg{Code: 'r'})
	v.Update(tea.KeyPressMsg{Code: 'M'})
	if v.review.confirm != "auto" {
		t.Errorf("confirm = %q (blocked: %q), want auto-merge staged",
			v.review.confirm, v.review.blocked)
	}
}

// Unapproved or failing is a judgement call, not a refusal: the repo's own
// rules gate the merge, so agenda says what is off and asks.
func TestMergeWarnsButStillAsks(t *testing.T) {
	cases := []struct {
		name string
		mut  func(*pr)
		want string
	}{
		{"changes requested", func(p *pr) { p.ReviewDecision = "CHANGES_REQUESTED" }, "changes"},
		{"not approved", func(p *pr) { p.ReviewDecision = "REVIEW_REQUIRED" }, "approved"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := mergeable(7)
			c.mut(&p)
			v := mergeView(t, p)
			v.Update(tea.KeyPressMsg{Code: 'r'})
			v.Update(tea.KeyPressMsg{Code: 'm'})
			if v.review.confirm != "merge" {
				t.Fatalf("refused instead of warning: blocked = %q", v.review.blocked)
			}
			if !strings.Contains(v.review.warn, c.want) {
				t.Errorf("warn = %q, want it to mention %q", v.review.warn, c.want)
			}
		})
	}
}

// The merge entries are opt-in: without github.merge there is nothing in
// the popup to press, and 'm' does nothing.
func TestMergeEntriesAreOptIn(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	v := New(config.GitHubConfig{}, nil, nil, nil) // merge off
	v.SetSize(80, 60, 40)
	v.Update(mineMsg{page: searchPage{prs: []pr{mergeable(7)}}})
	v.Update(tea.KeyPressMsg{Code: 'r'})

	for _, opt := range v.options() {
		if opt.label == mergeLabel || opt.label == autoLabel {
			t.Fatalf("merge entry %q offered with github.merge off", opt.label)
		}
	}
	v.Update(tea.KeyPressMsg{Code: 'm'})
	if v.review.confirm != "" {
		t.Errorf("'m' staged a merge with the feature off: %q", v.review.confirm)
	}
}

// 'd' and Cancel sit after the merge entries so a mistimed keypress cannot
// land on one, and the review verdicts keep their original hotkeys.
func TestMergeEntriesDoNotDisplaceTheVerdicts(t *testing.T) {
	v := mergeView(t, mergeable(7))
	opts := v.options()
	for i, want := range []string{"a", "c", "x", "m", "M", "d", ""} {
		if opts[i].key != want {
			t.Errorf("option %d key = %q, want %q", i, opts[i].key, want)
		}
	}
}

// Approving a PR you already approved asks first: the whole point is
// catching the case where you forgot you had.
func TestSecondApprovalAsksFirst(t *testing.T) {
	p := mergeable(7)
	p.ViewerLatestReview.State = "APPROVED"
	v := mergeView(t, p)
	v.Update(tea.KeyPressMsg{Code: 'r'})
	v.Update(tea.KeyPressMsg{Code: 'a'})

	if v.review.confirm != "approve" {
		t.Fatalf("confirm = %q, want the second approval staged", v.review.confirm)
	}
	if v.review.submitting {
		t.Error("it approved again without asking")
	}
	if !strings.Contains(v.review.warn, "already approved") {
		t.Errorf("warn = %q, want it to say the PR is already approved", v.review.warn)
	}
	// The merge method is meaningless here and must not appear.
	if overlay := v.Overlay(); strings.Contains(overlay, "squash") {
		t.Errorf("the approval confirmation mentions a merge method:\n%s", overlay)
	}
}

// A first approval is not second-guessed: the guard must not add a
// keystroke to the common case.
func TestFirstApprovalDoesNotAsk(t *testing.T) {
	v := mergeView(t, mergeable(7)) // no viewer review
	v.Update(tea.KeyPressMsg{Code: 'r'})
	v.Update(tea.KeyPressMsg{Code: 'a'})
	if v.review.confirm != "" {
		t.Errorf("confirm = %q, want a first approval to go straight through", v.review.confirm)
	}
	if !v.review.submitting {
		t.Error("the first approval did not submit")
	}
}

// hide_approved is about PRs approved by anyone and still open: an
// approval from someone else does not mean you are done with it.
func TestHideApprovedFiltersTheReviewList(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	v := New(config.GitHubConfig{HideApproved: true, ShowReviewRequested: boolPtr(true)}, nil, nil, nil)
	v.SetSize(80, 60, 40)

	rows := []pr{
		reviewRow("u1", 1, "APPROVED", "OPEN"),          // hidden
		reviewRow("u2", 2, "REVIEW_REQUIRED", "OPEN"),   // needs a review
		reviewRow("u3", 3, "CHANGES_REQUESTED", "OPEN"), // needs work
		reviewRow("u4", 4, "", "OPEN"),                  // no decision yet
	}
	v.Update(reviewListMsg{page: searchPage{prs: rows}})

	shown := listedURLs(v)
	if shown["u1"] {
		t.Errorf("an approved, open PR is still listed: %v", keys(shown))
	}
	for _, want := range []string{"u2", "u3", "u4"} {
		if !shown[want] {
			t.Errorf("%s was hidden but is not approved: %v", want, keys(shown))
		}
	}

	// Hiding is a view filter, not a fetch filter, so toggling it back on
	// needs no refetch.
	if len(v.reviewRaw) != len(rows) {
		t.Errorf("reviewRaw = %d rows, want all %d kept", len(v.reviewRaw), len(rows))
	}
}

// The viewer's own review is not what decides it: a PR someone else
// approved is hidden too, and one the viewer merely commented on is not.
func TestHideApprovedIgnoresWhoApproved(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	v := New(config.GitHubConfig{HideApproved: true, ShowReviewRequested: boolPtr(true)}, nil, nil, nil)
	v.SetSize(80, 60, 40)

	byOther := reviewRow("u1", 1, "APPROVED", "OPEN") // no viewer review at all
	commented := reviewRow("u2", 2, "REVIEW_REQUIRED", "OPEN")
	commented.ViewerLatestReview.State = "COMMENTED"
	v.Update(reviewListMsg{page: searchPage{prs: []pr{byOther, commented}}})

	shown := listedURLs(v)
	if shown["u1"] {
		t.Error("a PR approved by someone else was left visible")
	}
	if !shown["u2"] {
		t.Error("a PR the viewer only commented on was hidden")
	}
}

// A merged PR is not what this toggle resurrects: the default filter is
// is:open, and widening it should not bring merged work back.
func TestHideApprovedLeavesMergedPRsToTheFilter(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	v := New(config.GitHubConfig{HideApproved: true, ShowReviewRequested: boolPtr(true)}, nil, nil, nil)
	v.SetSize(80, 60, 40)

	merged := reviewRow("u1", 1, "APPROVED", "MERGED")
	v.Update(reviewListMsg{page: searchPage{prs: []pr{merged}}})
	if !listedURLs(v)["u1"] {
		t.Error("hide_approved hid a merged PR; that is the search filter's job")
	}
}

// Off by default, the list shows what it always did.
func TestApprovedShownByDefault(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	v := New(config.GitHubConfig{ShowReviewRequested: boolPtr(true)}, nil, nil, nil)
	v.SetSize(80, 60, 40)
	v.Update(reviewListMsg{page: searchPage{prs: []pr{reviewRow("u1", 1, "APPROVED", "OPEN")}}})
	if !listedURLs(v)["u1"] {
		t.Error("an approved PR was hidden with hide_approved off")
	}
}

func reviewRow(url string, num int, decision, state string) pr {
	p := pr{Number: num, URL: url, Title: "t", Mergeable: "MERGEABLE",
		ReviewDecision: decision, State: state}
	p.Repository.NameWithOwner = "o/r"
	return p
}

func listedURLs(v *View) map[string]bool {
	out := map[string]bool{}
	for _, p := range v.list.Items() {
		if p.URL != "" {
			out[p.URL] = true
		}
	}
	return out
}

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func boolPtr(b bool) *bool { return &b }

// The popup says what gh is doing and shows the outcome, rather than
// "submitting review…" over a merge and vanishing when it lands.
func TestMergePopupShowsMergingThenTheOutcome(t *testing.T) {
	v := mergeView(t, mergeable(7))
	v.cfg.MergeDeleteBranch = true
	v.Update(tea.KeyPressMsg{Code: 'r'})
	v.Update(tea.KeyPressMsg{Code: 'm'})
	v.Update(tea.KeyPressMsg{Code: 'y'})
	if !v.review.submitting || !v.Loading() {
		t.Fatal("'y' did not start the merge, or the view does not report it loading")
	}
	v.Update(ui.SpinnerTickMsg{Frame: 3})
	overlay := v.Overlay()
	for _, want := range []string{"Merge o/r#7", "merging…", ui.SpinnerFrame(3), "squash, then delete the branch"} {
		if !strings.Contains(overlay, want) {
			t.Errorf("merging popup is missing %q:\n%s", want, overlay)
		}
	}
	if strings.Contains(overlay, "review") {
		t.Errorf("merging popup talks about a review:\n%s", overlay)
	}
	v.Update(tea.KeyPressMsg{Code: 'q'})
	if v.review == nil {
		t.Fatal("a key closed the popup while gh was running")
	}

	v.Update(mergeDoneMsg{from: v, what: "merged o/r#7", url: "u"})
	if v.review == nil {
		t.Fatal("the popup closed on success instead of showing it")
	}
	if v.review.submitting {
		t.Error("still submitting after the merge landed")
	}
	overlay = v.Overlay()
	for _, want := range []string{"✓ merged o/r#7", "branch deleted", "any key to close"} {
		if !strings.Contains(overlay, want) {
			t.Errorf("outcome popup is missing %q:\n%s", want, overlay)
		}
	}
	v.Update(tea.KeyPressMsg{Code: 'j'})
	if v.review != nil {
		t.Error("a key did not close the outcome")
	}
}

func TestMergePopupShowsTheFailure(t *testing.T) {
	v := mergeView(t, mergeable(7))
	v.Update(tea.KeyPressMsg{Code: 'r'})
	v.Update(tea.KeyPressMsg{Code: 'm'})
	v.Update(tea.KeyPressMsg{Code: 'y'})
	v.Update(mergeDoneMsg{from: v, err: errors.New("Pull request is not mergeable")})
	if v.review == nil {
		t.Fatal("the popup closed on failure instead of showing it")
	}
	if got := v.Overlay(); !strings.Contains(got, "✗ merge failed: Pull request is not mergeable") {
		t.Errorf("failure popup:\n%s", got)
	}
	v.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if v.review != nil {
		t.Error("esc did not close the failure")
	}
}

func TestFallbackMethod(t *testing.T) {
	noSquash := map[string]bool{"merge": true, "rebase": true}
	for _, c := range []struct {
		tried   string
		allowed map[string]bool
		want    string
	}{
		{"squash", noSquash, "merge"},
		{"squash", map[string]bool{"rebase": true}, "rebase"},
		{"squash", map[string]bool{"squash": true, "merge": true}, ""}, // failed for another reason
		{"squash", nil, ""},                                            // gh could not say
	} {
		if got := fallbackMethod(c.tried, c.allowed); got != c.want {
			t.Errorf("fallbackMethod(%q, %v) = %q, want %q", c.tried, c.allowed, got, c.want)
		}
	}
}

// A PR in a GitHub stack is refused by gh's synchronous merge; it goes
// through the async endpoint with the configured method instead.
func TestMergeStackedPRUsesAsyncMerge(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "calls")
	script := `#!/bin/sh
case "$1" in
pr) echo "GraphQL: This pull request is part of a stack and must be merged using the asynchronous merge REST API." >&2; exit 1 ;;
api) echo "$@" >> ` + log + `; echo '{"status":"pending"}' ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	v := mergeView(t, mergeable(7))
	v.cfg.MergeDeleteBranch = true
	v.Update(tea.KeyPressMsg{Code: 'r'})
	v.Update(tea.KeyPressMsg{Code: 'm'})
	cmd := v.Update(tea.KeyPressMsg{Code: 'y'})
	var done mergeDoneMsg
	msg := cmd()
	if b, ok := msg.(tea.BatchMsg); ok {
		for _, c := range b {
			if m, ok := c().(mergeDoneMsg); ok {
				done = m
			}
		}
	} else {
		done, _ = msg.(mergeDoneMsg)
	}
	if done.err != nil || !done.async {
		t.Fatalf("done = %+v, want an async merge request", done)
	}
	calls, _ := os.ReadFile(log)
	for _, want := range []string{"repos/o/r/pulls/7/merge-async", "merge_method=squash"} {
		if !strings.Contains(string(calls), want) {
			t.Errorf("gh api call is missing %q:\n%s", want, calls)
		}
	}
	v.Update(done)
	if got := v.Overlay(); strings.Contains(got, "branch deleted") || !strings.Contains(got, "requested") {
		t.Errorf("popup claims more than was done:\n%s", got)
	}
}

// Deleting the branch of a PR that another open PR is based on races
// GitHub's retarget and can close the child, so the branch is kept.
func TestMergeKeepsBranchWhileAnotherPRIsBasedOnIt(t *testing.T) {
	for _, c := range []struct {
		name     string
		child    bool
		wantFlag bool
	}{{"child", true, false}, {"no child", false, true}} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			log := filepath.Join(dir, "calls")
			script := "#!/bin/sh\necho \"$@\" >> " + log + "\n"
			if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

			p := mergeable(7)
			p.HeadRefName, p.State = "feat-a", "OPEN"
			p.Repository.DefaultBranchRef.Name = "main"
			v := mergeView(t, p)
			if c.child {
				k := pr{Number: 8, URL: "u8", State: "OPEN", HeadRefName: "feat-b", BaseRefName: "feat-a"}
				k.Repository.NameWithOwner = "o/r"
				k.Repository.DefaultBranchRef.Name = "main"
				v.Update(mineMsg{page: searchPage{prs: []pr{p, k}}})
			}
			v.cfg.MergeDeleteBranch = true
			v.Update(tea.KeyPressMsg{Code: 'r'})
			v.Update(tea.KeyPressMsg{Code: 'm'})
			cmd := v.Update(tea.KeyPressMsg{Code: 'y'})
			var done mergeDoneMsg
			switch msg := cmd().(type) {
			case tea.BatchMsg:
				for _, f := range msg {
					if m, ok := f().(mergeDoneMsg); ok {
						done = m
					}
				}
			case mergeDoneMsg:
				done = msg
			}
			calls, _ := os.ReadFile(log)
			if got := strings.Contains(string(calls), "--delete-branch"); got != c.wantFlag {
				t.Errorf("--delete-branch passed = %v, want %v:\n%s", got, c.wantFlag, calls)
			}
			v.Update(done)
			if got := v.Overlay(); strings.Contains(got, "branch kept") != c.child {
				t.Errorf("popup branch note wrong (child=%v):\n%s", c.child, got)
			}
		})
	}
}

func fakeGhScript(t *testing.T, script string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return filepath.Join(dir, "gh")
}

func runMerge(t *testing.T, v *View, cmd tea.Cmd) mergeDoneMsg {
	t.Helper()
	var done mergeDoneMsg
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, f := range msg {
			if m, ok := f().(mergeDoneMsg); ok {
				done = m
			}
		}
	case mergeDoneMsg:
		done = msg
	}
	v.Update(done)
	return done
}

// A forbidden method with merge_method_fallback off still offers the
// allowed ones, one key each, instead of dead-ending.
func TestRejectedMethodOffersTheAllowedOnes(t *testing.T) {
	calls := fakeGhScript(t, `echo "$@" >> $0.calls
case "$1" in
pr) case "$*" in *--squash*) echo "GraphQL: Squash merges are not allowed on this repository. (mergePullRequest)" >&2; exit 1 ;; esac ;;
repo) echo '{"squashMergeAllowed":false,"mergeCommitAllowed":true,"rebaseMergeAllowed":true}' ;;
esac
`)
	calls += ".calls"
	v := mergeView(t, mergeable(7))
	v.Update(tea.KeyPressMsg{Code: 'r'})
	v.Update(tea.KeyPressMsg{Code: 'm'})
	runMerge(t, v, v.Update(tea.KeyPressMsg{Code: 'y'}))
	got := ansi.Strip(v.Overlay())
	for _, want := range []string{"Squash merges are not allowed", "m merge", "r rebase"} {
		if !strings.Contains(got, want) {
			t.Errorf("failure popup is missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "s squash") {
		t.Errorf("offered the forbidden method:\n%s", got)
	}
	done := runMerge(t, v, v.Update(tea.KeyPressMsg{Code: 'r'}))
	if done.err != nil || done.method != "rebase" {
		t.Fatalf("done = %+v, want a rebase merge", done)
	}
	b, _ := os.ReadFile(calls)
	if !strings.Contains(string(b), "pr merge 7 -R o/r --rebase") {
		t.Errorf("gh calls:\n%s", b)
	}
	if v.review.fail != "" || !strings.Contains(v.Overlay(), "✓ merged") {
		t.Errorf("popup after the pick:\n%s", v.Overlay())
	}
}

// Each state GitHub reports names its own reason, and only a genuinely
// pending check gets the retry text.
func TestMergeSaysWhyItCannotLand(t *testing.T) {
	cases := []struct {
		name, mergeable, state string
		want, notWant          string
		update                 bool
	}{
		{"conflicts", "UNKNOWN", "DIRTY", "conflicts", "try again", false},
		{"behind", "UNKNOWN", "BEHIND", "behind main", "try again", true},
		{"behind but mergeable", "MERGEABLE", "BEHIND", "behind main", "", true},
		{"blocked", "UNKNOWN", "BLOCKED", "required reviews or checks", "try again", false},
		{"computing", "UNKNOWN", "UNKNOWN", "try again shortly", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := mergeable(7)
			p.Mergeable, p.MergeStateStatus, p.BaseRefName = c.mergeable, c.state, "main"
			v := mergeView(t, p)
			v.Update(tea.KeyPressMsg{Code: 'r'})
			v.Update(tea.KeyPressMsg{Code: 'm'})
			got := ansi.Strip(v.Overlay())
			if !strings.Contains(got, c.want) || (c.notWant != "" && strings.Contains(got, c.notWant)) {
				t.Errorf("want %q, not %q:\n%s", c.want, c.notWant, got)
			}
			if v.review.canUpdate != c.update || strings.Contains(got, "update branch") != c.update {
				t.Errorf("update offered = %v, want %v:\n%s", v.review.canUpdate, c.update, got)
			}
		})
	}
}

func TestBehindBranchUpdatesFromThePopup(t *testing.T) {
	for key, flag := range map[rune]bool{'u': false, 'U': true} {
		calls := fakeGhScript(t, "echo \"$@\" >> $0.calls\n")
		p := mergeable(7)
		p.MergeStateStatus, p.BaseRefName = "BEHIND", "main"
		v := mergeView(t, p)
		v.Update(tea.KeyPressMsg{Code: 'r'})
		v.Update(tea.KeyPressMsg{Code: 'm'})
		cmd := v.Update(tea.KeyPressMsg{Code: key, Text: string(key)})
		if flag {
			if cmd != nil {
				cmd()
			}
			if b, _ := os.ReadFile(calls + ".calls"); len(b) != 0 {
				t.Fatalf("%q ran gh before confirming: %q", key, b)
			}
			cmd = v.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
		}
		if cmd == nil {
			t.Fatalf("%q did nothing", key)
		}
		cmd()
		b, _ := os.ReadFile(calls + ".calls")
		if got := strings.Contains(string(b), "pr update-branch 7 -R o/r --rebase"); got != flag {
			t.Errorf("%q: gh calls %q, rebase flag = %v", key, b, flag)
		}
		if !strings.Contains(string(b), "pr update-branch 7 -R o/r") {
			t.Errorf("%q: gh calls %q", key, b)
		}
	}
}

func TestMergeSaysUnresolvedReviewComments(t *testing.T) {
	fakeGhScript(t, `case "$1" in
pr) echo "GraphQL: A conversation must be resolved before this pull request can be merged. (mergePullRequest)" >&2; exit 1 ;;
esac
`)
	v := mergeView(t, mergeable(7))
	v.Update(tea.KeyPressMsg{Code: 'r'})
	v.Update(tea.KeyPressMsg{Code: 'm'})
	runMerge(t, v, v.Update(tea.KeyPressMsg{Code: 'y'}))
	if got := ansi.Strip(v.Overlay()); !strings.Contains(got, "unresolved review comments") {
		t.Errorf("failure popup:\n%s", got)
	}
}
