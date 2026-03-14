package views

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestLoginView_ValidateCredentials(t *testing.T) {
	tests := []struct {
		name     string
		username string
		password string
		confirm  string
		mode     AuthMode
		wantErr  string
	}{
		{
			name:     "Valid login",
			username: "user1",
			password: "Password1",
			mode:     AuthModeLogin,
			wantErr:  "",
		},
		{
			name:     "Short username",
			username: "us",
			password: "Password1",
			mode:     AuthModeLogin,
			wantErr:  "Username must be at least 3 characters",
		},
		{
			name:     "Long username",
			username: "user12345678901234567890",
			password: "Password1",
			mode:     AuthModeLogin,
			wantErr:  "Username must be at most 20 characters",
		},
		{
			name:     "Invalid username chars",
			username: "user!",
			password: "Password1",
			mode:     AuthModeLogin,
			wantErr:  "Username can only contain letters, numbers, and underscores",
		},
		{
			name:     "Short password",
			username: "user1",
			password: "Pas1",
			mode:     AuthModeLogin,
			wantErr:  "Password must be at least 6 characters",
		},
		{
			name:     "Long password",
			username: "user1",
			password: "Password1Password1Password1Password1Password1Password1",
			mode:     AuthModeLogin,
			wantErr:  "Password must be at most 50 characters",
		},
		{
			name:     "Password missing digit",
			username: "user1",
			password: "Password",
			mode:     AuthModeLogin,
			wantErr:  "Password must contain uppercase, lowercase, and digit",
		},
		{
			name:     "Password missing upper",
			username: "user1",
			password: "password1",
			mode:     AuthModeLogin,
			wantErr:  "Password must contain uppercase, lowercase, and digit",
		},
		{
			name:     "Password missing lower",
			username: "user1",
			password: "PASSWORD1",
			mode:     AuthModeLogin,
			wantErr:  "Password must contain uppercase, lowercase, and digit",
		},
		{
			name:     "Valid register",
			username: "user1",
			password: "Password1",
			confirm:  "Password1",
			mode:     AuthModeRegister,
			wantErr:  "",
		},
		{
			name:     "Register password mismatch",
			username: "user1",
			password: "Password1",
			confirm:  "Password2",
			mode:     AuthModeRegister,
			wantErr:  "Passwords do not match",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := NewLoginView()
			v.username = tt.username
			v.password = tt.password
			v.confirmPass = tt.confirm
			v.mode = tt.mode

			err := v.ValidateCredentials()
			if err != tt.wantErr {
				t.Errorf("ValidateCredentials() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoginView_ToggleMode(t *testing.T) {
	v := NewLoginView()
	if v.mode != AuthModeLogin {
		t.Error("expected initial mode to be AuthModeLogin")
	}

	v.ToggleMode()
	if v.mode != AuthModeRegister {
		t.Error("expected mode to be AuthModeRegister after toggle")
	}
	if v.focus != 0 {
		t.Error("expected focus reset to 0 after toggle")
	}

	v.ToggleMode()
	if v.mode != AuthModeLogin {
		t.Error("expected mode back to AuthModeLogin after second toggle")
	}
}

func TestLoginView_FocusNavigation(t *testing.T) {
	v := NewLoginView()

	// Login mode: 0=username, 1=password, 2=submit, 3=toggle, 4=submit (maxFocus=4)
	// Actually: maxFocus=4 means indices 0-3 valid, so focus cycles 0,1,2,3,0...
	v.focus = 0
	v.Update(tea.KeyMsg{Type: tea.KeyTab})
	if v.focus != 1 {
		t.Errorf("expected focus 1 after tab, got %d", v.focus)
	}

	v.focus = 3 // toggle focus
	v.Update(tea.KeyMsg{Type: tea.KeyTab})
	if v.focus != 0 {
		t.Errorf("expected focus wrap to 0 after tab from 3, got %d", v.focus)
	}

	// Shift+tab
	v.focus = 1
	v.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	if v.focus != 0 {
		t.Errorf("expected focus 0 after shift+tab, got %d", v.focus)
	}

	v.focus = 0
	v.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	if v.focus != 3 {
		t.Errorf("expected focus wrap to 3 after shift+tab from 0, got %d", v.focus)
	}
}

func TestLoginView_IsSubmitted(t *testing.T) {
	v := NewLoginView()

	v.focus = 2 // submit focus in login mode
	if !v.IsSubmitted() {
		t.Error("expected IsSubmitted true when focus=2 in login mode")
	}

	v.focus = 1
	if v.IsSubmitted() {
		t.Error("expected IsSubmitted false when focus=1")
	}

	// Register mode: submit at focus=3
	v.mode = AuthModeRegister
	v.focus = 3
	if !v.IsSubmitted() {
		t.Error("expected IsSubmitted true when focus=3 in register mode")
	}
}

func TestLoginView_UpdateTyping(t *testing.T) {
	v := NewLoginView()

	// Type username
	v.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	if v.username != "a" {
		t.Errorf("expected username 'a', got %s", v.username)
	}

	// Backspace
	v.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	if v.username != "" {
		t.Errorf("expected empty username after backspace, got %s", v.username)
	}

	// Type password (focus=1)
	v.focus = 1
	v.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'P'}})
	if v.password != "P" {
		t.Errorf("expected password 'P', got %s", v.password)
	}

	// Backspace password
	v.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	if v.password != "" {
		t.Errorf("expected empty password after backspace, got %s", v.password)
	}
}

func TestLoginView_SetMode(t *testing.T) {
	v := NewLoginView()
	v.focus = 2
	v.username = "test"
	v.validationErr = "some error"

	v.SetMode(AuthModeRegister)
	if v.mode != AuthModeRegister {
		t.Error("expected mode AuthModeRegister")
	}
	if v.focus != 0 {
		t.Error("expected focus reset to 0")
	}
	if v.validationErr != "" {
		t.Error("expected validationErr cleared")
	}
}
