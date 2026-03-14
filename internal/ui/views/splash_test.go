package views

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestSplashView_Init(t *testing.T) {
	v := NewSplashView()
	cmd := v.Init()
	if cmd != nil {
		t.Error("expected Init() to return nil")
	}
}

func TestSplashView_SetSize(t *testing.T) {
	v := NewSplashView()
	v.SetSize(80, 24)
	if v.width != 80 || v.height != 24 {
		t.Errorf("expected width=80, height=24, got width=%d, height=%d", v.width, v.height)
	}
}

func TestSplashView_Update(t *testing.T) {
	v := NewSplashView()
	cmd := v.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		t.Error("expected Update() to return nil")
	}
}

func TestSplashView_View(t *testing.T) {
	v := NewSplashView()
	v.SetSize(80, 24)
	out := v.View()
	if len(out) == 0 {
		t.Error("expected View() to produce output")
	}
	// Check for key elements (ASCII art may vary but should have content)
	if !strings.Contains(out, "Press") || !strings.Contains(out, "Enter") {
		t.Error("expected View() to contain help text with 'Press' and 'Enter'")
	}
}

func TestSplashView_ViewCentering(t *testing.T) {
	v := NewSplashView()
	v.SetSize(40, 20)
	out := v.View()
	// Output should be non-empty and contain styled content
	if len(out) == 0 {
		t.Error("expected non-empty View() output")
	}
}
