package tui

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// newOnly is a model of ui --new that has loaded everything Init asks for.
func newOnly(t *testing.T, r map[string]string) model {
	t.Helper()
	m := newModel(context.Background(), fakeSession(t, r)).newTimerOnly()
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = next.(model)
	return run(m, m.Init())
}

func TestNewOpensOnTheForm(t *testing.T) {
	m := newOnly(t, recentRoutes())
	has(t, m.View(), "┌─ New timer", `"write docs" · Docs`) // recent suggestions loaded
	m = press(m, "tab", "d", "o", "c")
	has(t, m.View(), "▸ Docs") // the projects reached the form, which opened before them
}

func TestNewQuitsOnceStarted(t *testing.T) {
	m := press(newOnly(t, recentRoutes()), "r", "e", "v", "i", "e", "w", "enter")
	if !m.quitting || !strings.Contains(bodies[createRoute], `"note":"review"`) {
		t.Errorf("quitting = %v, body = %s", m.quitting, bodies[createRoute])
	}
}

func TestNewQuitsOnEsc(t *testing.T) {
	m := press(newOnly(t, recentRoutes()), "x", "esc")
	if !m.quitting || bodies[createRoute] != "" {
		t.Errorf("quitting = %v, body = %s", m.quitting, bodies[createRoute])
	}
}

func TestNewAsksBeforeItStopsTheRunningTimer(t *testing.T) {
	r := recentRoutes()
	r[latestRoute] = runningEntry
	m := press(newOnly(t, r), "x", "enter")
	if !strings.HasPrefix(m.footer(), `Stop "standup" · CLI (1h30m) and start "x"?`) {
		t.Fatalf("footer = %q", m.footer())
	}
	if m = press(m, "n"); !m.quitting || bodies[createRoute] != "" {
		t.Errorf("n should quit without a call; quitting = %v", m.quitting)
	}
	m = press(newOnly(t, r), "x", "enter", "y")
	if !m.quitting || bodies[createRoute] == "" {
		t.Errorf("y should start and quit; quitting = %v", m.quitting)
	}
}

func TestNewStaysOpenOnAnError(t *testing.T) {
	r := recentRoutes()
	r[createRoute] = "HTTP 500"
	m := press(newOnly(t, r), "x", "enter")
	if m.quitting || m.once || !m.statusErr {
		t.Fatalf("an error should leave a normal UI open; quitting = %v, footer = %q", m.quitting, m.footer())
	}
	if m = press(m, "n", "esc"); m.quitting {
		t.Error("the form of the normal UI should not quit")
	}
	if m = press(m, "q"); !m.quitting {
		t.Error("q should quit")
	}
}
