package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDefault(t *testing.T) {
	d := Default()
	if len(d.Views) != 3 {
		t.Errorf("default Views = %v, want 3 entries", d.Views)
	}
	if d.GitHub.Filter == "" {
		t.Error("default GitHub.Filter is empty")
	}
	if !d.SessionsEnabled() {
		t.Error("sessions should be enabled by default")
	}
}

func TestLoadMissingFileReturnsDefaults(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // empty dir: no config.yml
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v, want nil for missing file", err)
	}
	if cfg.GitHub.Filter != Default().GitHub.Filter {
		t.Errorf("GitHub.Filter = %q, want default", cfg.GitHub.Filter)
	}
}

func TestLoadMergesOntoDefaults(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	dir := filepath.Join(xdg, "agenda")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Only override a couple of fields; the rest must keep their defaults.
	yaml := "github:\n  filter: \"org:acme review-requested:@me\"\nlinear:\n  token: lin_api_secret\nsessions:\n  enabled: false\n"
	if err := os.WriteFile(filepath.Join(dir, "config.yml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.GitHub.Filter != "org:acme review-requested:@me" {
		t.Errorf("GitHub.Filter = %q, want overridden value", cfg.GitHub.Filter)
	}
	if cfg.Linear.Token != "lin_api_secret" {
		t.Errorf("Linear.Token = %q, want overridden value", cfg.Linear.Token)
	}
	if cfg.SessionsEnabled() {
		t.Error("sessions enabled, want disabled by file")
	}
	// Views weren't in the file, so they should still be the default.
	if len(cfg.Views) != 3 {
		t.Errorf("Views = %v, want default 3 entries (not clobbered)", cfg.Views)
	}
}

func writeConfig(t *testing.T, yaml string) {
	t.Helper()
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	dir := filepath.Join(xdg, "agenda")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.yml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestEnabledViews(t *testing.T) {
	writeConfig(t, "linear:\n  enabled: false\ngithub:\n  enabled: true\n")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	got := cfg.EnabledViews()
	want := []string{"prs", "sessions"}
	if len(got) != len(want) {
		t.Fatalf("EnabledViews() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("EnabledViews()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	// An unrecognised view name is dropped rather than crashing later wiring.
	cfg.Views = []string{"prs", "bogus"}
	if got := cfg.EnabledViews(); len(got) != 1 || got[0] != "prs" {
		t.Errorf("EnabledViews() with bogus name = %v, want [prs]", got)
	}
}

func TestRefreshResolution(t *testing.T) {
	writeConfig(t, "refresh:\n  every: 5m\n  linear: 90s\n  sessions: \"0\"\n")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.RefreshFor("prs"); got != 5*time.Minute {
		t.Errorf("RefreshFor(prs) = %v, want 5m (global)", got)
	}
	if got := cfg.RefreshFor("linear"); got != 90*time.Second {
		t.Errorf("RefreshFor(linear) = %v, want 90s (override)", got)
	}
	if got := cfg.RefreshFor("sessions"); got != 0 {
		t.Errorf("RefreshFor(sessions) = %v, want 0 (explicitly off)", got)
	}
}

func TestRefreshRejectsBadDuration(t *testing.T) {
	writeConfig(t, "refresh:\n  every: sometimes\n")
	if _, err := Load(); err == nil {
		t.Error("Load() = nil error, want parse failure for bad duration")
	}
}

func TestKeymapOf(t *testing.T) {
	writeConfig(t, "keys:\n  global:\n    quit: x\n    zoom: [z, Z]\n    refresh: []\n")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Keys.Of("global", "quit", "q", "ctrl+c"); len(got) != 1 || got[0] != "x" {
		t.Errorf("Of(quit) = %v, want [x] (scalar form)", got)
	}
	if got := cfg.Keys.Of("global", "zoom", "z"); len(got) != 2 || got[1] != "Z" {
		t.Errorf("Of(zoom) = %v, want [z Z] (list form)", got)
	}
	if got := cfg.Keys.Of("global", "refresh", "ctrl+r"); len(got) != 0 {
		t.Errorf("Of(refresh) = %v, want empty (explicitly disabled)", got)
	}
	if got := cfg.Keys.Of("global", "unset", "d"); len(got) != 1 || got[0] != "d" {
		t.Errorf("Of(unset) = %v, want the default", got)
	}
	if got := cfg.Keys.Of("prs", "open", "enter"); len(got) != 1 || got[0] != "enter" {
		t.Errorf("Of on absent scope = %v, want the default", got)
	}
}

func TestNotifyDefaults(t *testing.T) {
	var n NotifyConfig
	if n.Enabled() || n.SoundEnabled() {
		t.Error("notifications should be fully off by default")
	}
	writeConfig(t, "notifications:\n  popup: terminal\n")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Notify.Enabled() || cfg.Notify.Popup != "terminal" {
		t.Errorf("popup = %q, want terminal enabled", cfg.Notify.Popup)
	}
	if !cfg.Notify.SoundEnabled() {
		t.Error("sound should default on when the popup is on")
	}
	writeConfig(t, "notifications:\n  popup: desktop\n  sound: false\n")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Notify.SoundEnabled() {
		t.Error("sound explicitly off, but reported on")
	}
}

func TestLinearFilterDefaults(t *testing.T) {
	writeConfig(t, "linear:\n  filter:\n    include_completed: true\n    teams: [SRE]\n")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	f := cfg.Linear.Filter
	if !f.IncludeCompleted || f.IncludeCanceled {
		t.Errorf("filter = %+v, want completed included, canceled excluded", f)
	}
	if f.Limit != 100 {
		t.Errorf("Limit = %d, want backfilled default 100", f.Limit)
	}
}

func TestPathHonorsXDG(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/custom/xdg")
	got, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	if want := "/custom/xdg/agenda/config.yml"; got != want {
		t.Errorf("Path() = %q, want %q", got, want)
	}
}

func TestLegacyScalarLinearFilterStillLoads(t *testing.T) {
	// The pre-struct form was a raw GraphQL clause string (never consumed);
	// upgrading with one in place must not break startup.
	writeConfig(t, "linear:\n  token: lin_api_x\n  filter: \"state: { type: { eq: started } }\"\n")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() with legacy scalar filter = %v, want nil", err)
	}
	if cfg.Linear.Filter.Limit != 100 {
		t.Errorf("Limit = %d, want backfilled 100", cfg.Linear.Filter.Limit)
	}
}

func TestLinearLimitClamped(t *testing.T) {
	writeConfig(t, "linear:\n  filter:\n    limit: 500\n")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Linear.Filter.Limit != 250 {
		t.Errorf("Limit = %d, want clamped to 250", cfg.Linear.Filter.Limit)
	}
}

func TestUpdateCheckDefaultsOn(t *testing.T) {
	if !Default().UpdateCheckEnabled() {
		t.Error("UpdateCheckEnabled() false by default, want on")
	}
	writeConfig(t, "update_check: false\n")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() = %v", err)
	}
	if cfg.UpdateCheckEnabled() {
		t.Error("update_check: false did not disable the check")
	}
}

// The Reviews tab is opt-in: it is never in the default list, it shows once
// named in views, and it is a GitHub view, so github.enabled: false drops it
// along with PRs and the PRs refresh interval drives it.
func TestReviewsView(t *testing.T) {
	writeConfig(t, "views: [reviews, prs]\nrefresh:\n  every: 5m\n  prs: 2m\n")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range Default().Views {
		if name == "reviews" {
			t.Error("reviews is in the default views: an upgrade would add a tab")
		}
	}
	if got := cfg.EnabledViews(); len(got) != 2 || got[0] != "reviews" || got[1] != "prs" {
		t.Errorf("EnabledViews() = %v, want [reviews prs]", got)
	}
	if got := cfg.RefreshFor("reviews"); got != 2*time.Minute {
		t.Errorf("RefreshFor(reviews) = %v, want 2m (the PRs override)", got)
	}
	off := false
	cfg.GitHub.Enabled = &off
	if got := cfg.EnabledViews(); len(got) != 0 {
		t.Errorf("EnabledViews() with github off = %v, want none", got)
	}
}

// The reviews row edits the views list. An empty list means the defaults,
// so adding to it spells them out rather than writing back [reviews] alone;
// the tab goes before prs so the app opens on it; removing leaves the rest.
func TestWithReviewsTab(t *testing.T) {
	got := WithReviewsTab(nil, true)
	want := []string{"reviews", "prs", "sessions", "linear"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("add to empty = %v, want %v", got, want)
	}
	got = WithReviewsTab([]string{"linear", "prs"}, true)
	if strings.Join(got, ",") != "linear,reviews,prs" {
		t.Errorf("add before prs = %v", got)
	}
	got = WithReviewsTab([]string{"reviews", "prs", "linear"}, false)
	if strings.Join(got, ",") != "prs,linear" {
		t.Errorf("remove = %v", got)
	}
	if got = WithReviewsTab([]string{"prs"}, true); strings.Join(WithReviewsTab(got, true), ",") != "reviews,prs" {
		t.Errorf("adding twice duplicated: %v", WithReviewsTab(got, true))
	}
}

// Dependency bots are excluded in the search itself, not dropped after the
// fetch: they can be most of a review queue, and filtering a page locally
// would leave a near-empty page and a count that includes what is hidden.
func TestReviewQueryHidesDependencyBots(t *testing.T) {
	g := Default().GitHub
	if got := g.ReviewQuery(); got != g.ReviewFilter {
		t.Errorf("ReviewQuery() = %q, want the filter unchanged by default", got)
	}
	g.HideDependencyBots = true
	got := g.ReviewQuery()
	for _, want := range []string{g.ReviewFilter, "-author:app/renovate", "-author:app/dependabot"} {
		if !strings.Contains(got, want) {
			t.Errorf("ReviewQuery() = %q, missing %q", got, want)
		}
	}
	// A filter that already excludes one keeps a single copy of it.
	g.ReviewFilter = "review-requested:@me -author:app/renovate"
	if got := g.ReviewQuery(); strings.Count(got, "-author:app/renovate") != 1 {
		t.Errorf("ReviewQuery() = %q, repeated an exclusion already in the filter", got)
	}
}

// The sound key took true/false before it took a name; both still parse,
// and a name or a path plays as given.
func TestSoundAcceptsBoolAndName(t *testing.T) {
	for _, c := range []struct {
		in       string
		enabled  bool
		wantName string
	}{
		{"true", true, DefaultSound},
		{"false", false, ""},
		{"off", false, ""},
		{"Glass", true, "Glass"},
		{"/tmp/ding.aiff", true, "/tmp/ding.aiff"},
	} {
		writeConfig(t, "notifications:\n  popup: terminal\n  sound: "+c.in+"\n")
		cfg, err := Load()
		if err != nil {
			t.Fatalf("sound: %s: %v", c.in, err)
		}
		if cfg.Notify.SoundEnabled() != c.enabled || cfg.Notify.SoundName() != c.wantName {
			t.Errorf("sound: %s: enabled=%v name=%q, want %v %q", c.in, cfg.Notify.SoundEnabled(), cfg.Notify.SoundName(), c.enabled, c.wantName)
		}
	}
}

// Every write is traced to a log in the state dir with the key, the value
// and the caller, so a change nobody made can be followed back.
func TestSetTracesTheWrite(t *testing.T) {
	writeConfig(t, "unread: true\n")
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	if err := Set("unread", false); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(os.Getenv("XDG_STATE_HOME"), "agenda", "config-writes.log"))
	if err != nil {
		t.Fatal(err)
	}
	line := string(raw)
	if !strings.Contains(line, "unread=false") || !strings.Contains(line, "TestSetTracesTheWrite") || !strings.Contains(line, "pid=") {
		t.Errorf("trace line = %q", line)
	}
}

func TestNotifyPerViewOverrides(t *testing.T) {
	writeConfig(t, "notifications:\n  popup: desktop\n  sound: Hero\n  linear:\n    popup: terminal\n    sound: Glass\n  prs:\n    sound: inherit\n")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Unknown) != 0 {
		t.Errorf("per-view keys reported unknown: %v", cfg.Unknown)
	}
	l := cfg.Notify.For("linear")
	if l.Popup != "terminal" || l.SoundName() != "Glass" {
		t.Errorf("linear = %q/%q, want terminal/Glass", l.Popup, l.SoundName())
	}
	for _, view := range []string{"prs", "reviews", "sessions"} {
		p := cfg.Notify.For(view)
		if p.Popup != "desktop" || p.SoundName() != "Hero" {
			t.Errorf("%s = %q/%q, want the global desktop/Hero", view, p.Popup, p.SoundName())
		}
	}
	cfg.Notify.PRs.Popup = "off"
	if cfg.Notify.For("reviews").Enabled() {
		t.Error("the reviews tab follows the prs override")
	}
}
