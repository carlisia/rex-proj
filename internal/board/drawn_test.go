package board

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/carlisia/rex-proj/internal/project"
	"github.com/carlisia/rex-proj/internal/sessions"
)

func TestSpinnerTurnsOnTheDrawnBoard(t *testing.T) {
	m, _ := newBoard(t, map[string]string{"P-001 a|-": "backlog", "P-002 b": "active", "P-003 c": "active"}, Options{
		Sessions: func() (map[string]sessions.OpenSession, error) { return nil, nil },
	})
	for i := range m.all {
		m.all[i].Session = "s" + m.all[i].Name[4:5]
	}
	busy := sessionsMsg{sessions: map[string]sessions.OpenSession{"s1": {State: "working"}, "s2": {State: "working"}, "s3": {State: "done"}}}
	m = update(m, busy)
	m.drawn.changed()

	for turn := range 9 {
		if got, want := m.View().Content, m.render(); got != want {
			t.Fatalf("turn %d: the board that is shown is not the board as it is", turn)
		}
		if turn >= 2 && (!m.drawn.known || len(m.drawn.spots) != 2) {
			t.Errorf("turn %d: the spinner is at %v, known %v, and 2 sessions work", turn, m.drawn.spots, m.drawn.known)
		}
		m = update(m, spinMsg{})
	}

	m = update(m, sessionsMsg{sessions: map[string]sessions.OpenSession{"s1": {State: "working"}, "s2": {State: "blocked"}, "s3": {State: "done"}}})
	if got, want := m.View().Content, m.render(); got != want {
		t.Error("after a session stopped, the board that is shown is not the board as it is")
	}
	if m.drawn.known {
		t.Error("the spinner's places outlasted a change of the board")
	}
}

// The board that is shown keeps its text until something changes it. Here each of these does, and the
// text goes with it: a test that calls render alone cannot tell.
func TestWhatChangesTheBoardIsShown(t *testing.T) {
	atOneMoment(t, func(t *testing.T) {
		shows := func(what string, m model, msg tea.Msg) model {
			t.Helper()
			before := m.View().Content
			m = update(m, msg)
			switch got := m.View().Content; got {
			case m.render():
				if got == before {
					t.Errorf("%s changes nothing here", what)
				}
			default:
				t.Errorf("after %s the board that is shown is not the board as it is", what)
			}
			return m
		}
		m, r := closeBoard(t)
		r.save = func(context.Context) error { return errors.New("it asks you something") }
		m.opts.Open = func(project.Project, bool) (string, error) { return "", errors.New("no room") }
		m.opts.Create = func(New) (project.Project, string, error) { return project.Project{}, "", errors.New("no room") }
		m, save := pressed(t, onTab(t, m, "A1"), closeKey).press(saveKey)
		shows("a tab that stays open", m, save())
		opening, open := onTab(t, m, "C1").press(openKey)
		shows("a project that does not open", opening, open())
		making, create := strike(onTab(t, m, "C1"), newKey).nameKey(tea.KeyPressMsg{Code: tea.KeyEnter})
		shows("a project that is not made", making, create())
		shows("a look at the sessions", m, sessionsMsg{})
		shows("a key", m, tea.KeyPressMsg{Code: '?', Text: helpKey})
		shows("another size", m, tea.WindowSizeMsg{Width: 90, Height: 20})

		filed, root := filedBoard(t, Options{}, "work/P-001 a", "work/P-002 b")
		if err := os.Rename(filepath.Join(root, "work", "P-002 b"), filepath.Join(root, "work", "P-002 other")); err != nil {
			t.Fatal(err)
		}
		shows("a look at the projects", filed, filed.loadProjects()())
		x, y := point(t, filed, "P-002 b")
		shows("a click", filed, tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	})
}
