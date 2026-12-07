package linear

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/sanity-labs/agenda/internal/config"
)

type rec struct{ n *int }

func (r rec) Notify(t, b, u string) tea.Msg { *r.n++; return nil }

func TestLoadedNewIssueNotifies(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	n := 0
	v := New(config.LinearConfig{Token: "x"}, nil, rec{&n}, nil)
	v.Update(loadedMsg{issues: mkIDs("A-1"), source: v.source})
	cmd := v.Update(loadedMsg{issues: mkIDs("A-1", "A-2"), source: v.source})
	if cmd != nil {
		runAll(cmd())
	}
	if n != 1 {
		t.Errorf("notifier called %d times, want 1", n)
	}
}

func runAll(m tea.Msg) {
	if b, ok := m.(tea.BatchMsg); ok {
		for _, c := range b {
			if c != nil {
				runAll(c())
			}
		}
	}
}
