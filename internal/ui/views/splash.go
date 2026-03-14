package views

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/zed-base/zed-base/internal/ui/styles"
)

type SplashView struct {
	width  int
	height int
}

func NewSplashView() SplashView {
	return SplashView{}
}

func (v *SplashView) SetSize(width, height int) {
	v.width = width
	v.height = height
}

func (v *SplashView) Update(msg tea.Msg) tea.Cmd {
	return nil
}

func (v *SplashView) View() string {
	logo := `
   ███████╗███████╗██████╗       ██████╗  █████╗ ███████╗███████╗
   ╚══███╔╝██╔════╝██╔══██╗      ██╔══██╗██╔══██╗██╔════╝██╔════╝
     ███╔╝ █████╗  ██║  ██║█████╗██████╔╝███████║███████╗█████╗  
    ███╔╝  ██╔══╝  ██║  ██║╚════╝██╔══██╗██╔══██║╚════██║██╔══╝  
   ███████╗███████╗██████╔╝      ██████╔╝██║  ██║███████║███████╗
   ╚══════╝╚══════╝╚═════╝       ╚═════╝ ╚═╝  ╚═╝╚══════╝╚══════╝
`
	tagline := styles.SubtitleStyle.Render("A lightweight GitHub-like TUI for local repositories")

	help := styles.HelpStyle.Render("Press Enter to continue • Press q to quit")

	logoStyle := lipgloss.NewStyle().Foreground(styles.PrimaryColor).Bold(true)
	content := lipgloss.JoinVertical(
		lipgloss.Center,
		logoStyle.Render(logo),
		"",
		tagline,
		"",
		"",
		help,
	)

	return lipgloss.Place(v.width, v.height, lipgloss.Center, lipgloss.Center, content)
}

func (v *SplashView) Init() tea.Cmd {
	return nil
}

// AuthMode defines whether we're in login or register mode
type AuthMode int

const (
	AuthModeLogin AuthMode = iota
	AuthModeRegister
)

// LoginView for authentication (login/register)
type LoginView struct {
	width        int
	height       int
	mode         AuthMode
	username     string
	password     string
	confirmPass  string
	focus        int // 0 = username, 1 = password, 2 = confirm (register only), 3 = submit, 4 = toggle mode
	error        string
	validationErr string
}

func NewLoginView() LoginView {
	return LoginView{
		mode:  AuthModeLogin,
		focus: 0,
	}
}

func (v *LoginView) SetSize(width, height int) {
	v.width = width
	v.height = height
}

func (v *LoginView) SetMode(mode AuthMode) {
	v.mode = mode
	v.focus = 0
	v.validationErr = ""
}

func (v *LoginView) ToggleMode() {
	if v.mode == AuthModeLogin {
		v.mode = AuthModeRegister
	} else {
		v.mode = AuthModeLogin
	}
	v.focus = 0
	v.password = ""
	v.confirmPass = ""
	v.validationErr = ""
}

func (v *LoginView) ValidateCredentials() string {
	// Username validation
	if len(v.username) < 3 {
		return "Username must be at least 3 characters"
	}
	if len(v.username) > 20 {
		return "Username must be at most 20 characters"
	}
	for _, c := range v.username {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_') {
			return "Username can only contain letters, numbers, and underscores"
		}
	}

	// Password validation
	if len(v.password) < 6 {
		return "Password must be at least 6 characters"
	}
	if len(v.password) > 50 {
		return "Password must be at most 50 characters"
	}
	hasUpper := false
	hasLower := false
	hasDigit := false
	for _, c := range v.password {
		if c >= 'A' && c <= 'Z' {
			hasUpper = true
		}
		if c >= 'a' && c <= 'z' {
			hasLower = true
		}
		if c >= '0' && c <= '9' {
			hasDigit = true
		}
	}
	if !hasUpper || !hasLower || !hasDigit {
		return "Password must contain uppercase, lowercase, and digit"
	}

	// Confirm password for register
	if v.mode == AuthModeRegister {
		if v.password != v.confirmPass {
			return "Passwords do not match"
		}
	}

	return ""
}

func (v *LoginView) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab":
			maxFocus := 4 // username, password, submit, toggle
			if v.mode == AuthModeRegister {
				maxFocus = 5 // username, password, confirm, submit, toggle
			}
			v.focus = (v.focus + 1) % maxFocus
		case "shift+tab":
			maxFocus := 4
			if v.mode == AuthModeRegister {
				maxFocus = 5
			}
			v.focus = (v.focus - 1 + maxFocus) % maxFocus
		case "enter":
			submitFocus := 2
			if v.mode == AuthModeRegister {
				submitFocus = 3
			}
			toggleFocus := submitFocus + 1

			if v.focus == submitFocus {
				// Submit - will be handled by parent
				return nil
			}
			if v.focus == toggleFocus {
				v.ToggleMode()
				return nil
			}
			// Move to next field
			v.focus = (v.focus + 1) % (toggleFocus + 1)
		case "r":
			// Quick toggle with 'r' key when not in input field
			if v.focus != 0 && v.focus != 1 && (v.mode != AuthModeRegister || v.focus != 2) {
				v.ToggleMode()
				return nil
			}
		case "backspace":
			if v.focus == 0 && len(v.username) > 0 {
				v.username = v.username[:len(v.username)-1]
			} else if v.focus == 1 && len(v.password) > 0 {
				v.password = v.password[:len(v.password)-1]
			} else if v.focus == 2 && v.mode == AuthModeRegister && len(v.confirmPass) > 0 {
				v.confirmPass = v.confirmPass[:len(v.confirmPass)-1]
			}
		default:
			if len(msg.String()) == 1 {
				if v.focus == 0 {
					v.username += msg.String()
				} else if v.focus == 1 {
					v.password += msg.String()
				} else if v.focus == 2 && v.mode == AuthModeRegister {
					v.confirmPass += msg.String()
				}
			}
		}
		// Clear validation error when typing
		v.validationErr = ""
	}
	return nil
}

func (v *LoginView) IsSubmitted() bool {
	submitFocus := 2
	if v.mode == AuthModeRegister {
		submitFocus = 3
	}
	return v.focus == submitFocus
}

func (v *LoginView) View() string {
	var title string
	var modeIndicator string
	if v.mode == AuthModeLogin {
		title = styles.TitleStyle.Render("🔐 Login to Zed-Base")
		modeIndicator = styles.MutedStyle.Render("[L] Login Mode    (R) Register Mode")
	} else {
		title = styles.TitleStyle.Render("📝 Register New Account")
		modeIndicator = styles.MutedStyle.Render("(L) Login Mode    [R] Register Mode")
	}

	var sb strings.Builder
	sb.WriteString(title + "\n")
	sb.WriteString(modeIndicator + "\n\n")

	// Username field
	usernameLabel := "Username:"
	if v.focus == 0 {
		usernameLabel = styles.HighlightStyle.Render("► Username:")
	}
	usernameInput := styles.BoxStyle.Width(40).Render(v.username)
	if v.focus == 0 {
		usernameInput = styles.BoxStyle.Width(40).Render(v.username + "█")
	}
	sb.WriteString(usernameLabel + "\n")
	sb.WriteString(usernameInput + "\n\n")

	// Password field
	passwordLabel := "Password:"
	if v.focus == 1 {
		passwordLabel = styles.HighlightStyle.Render("► Password:")
	}
	passwordMasked := strings.Repeat("*", len(v.password))
	if v.focus == 1 {
		passwordMasked += "█"
	}
	passwordInput := styles.BoxStyle.Width(40).Render(passwordMasked)
	sb.WriteString(passwordLabel + "\n")
	sb.WriteString(passwordInput + "\n\n")

	// Confirm password for register mode
	if v.mode == AuthModeRegister {
		confirmLabel := "Confirm Password:"
		if v.focus == 2 {
			confirmLabel = styles.HighlightStyle.Render("► Confirm Password:")
		}
		confirmMasked := strings.Repeat("*", len(v.confirmPass))
		if v.focus == 2 {
			confirmMasked += "█"
		}
		confirmInput := styles.BoxStyle.Width(40).Render(confirmMasked)
		sb.WriteString(confirmLabel + "\n")
		sb.WriteString(confirmInput + "\n\n")
	}

	// Submit button
	submitStyle := styles.BoxStyle
	if (v.mode == AuthModeLogin && v.focus == 2) || (v.mode == AuthModeRegister && v.focus == 3) {
		submitStyle = styles.SelectedStyle.Copy().Border(lipgloss.RoundedBorder()).Padding(1, 2)
	}
	var submitText string
	if v.mode == AuthModeLogin {
		submitText = "Login"
	} else {
		submitText = "Register"
	}
	submitBtn := submitStyle.Render(submitText)
	sb.WriteString(submitBtn + "\n\n")

	// Toggle mode link - always visible
	var toggleText string
	if v.mode == AuthModeLogin {
		toggleText = "→ Don't have an account? Press 'r' or Tab to Register"
	} else {
		toggleText = "→ Already have an account? Press 'r' or Tab to Login"
	}
	sb.WriteString(styles.HighlightStyle.Render(toggleText) + "\n\n")

	// Validation errors
	if v.validationErr != "" {
		sb.WriteString(styles.WarningStyle.Render("⚠ " + v.validationErr) + "\n")
	}
	if v.error != "" {
		sb.WriteString(styles.ErrorStyle.Render("✗ " + v.error) + "\n")
	}

	help := styles.HelpStyle.Render("Tab: navigate • Enter: select • r: toggle mode • q: quit")
	sb.WriteString(help)

	return lipgloss.Place(v.width, v.height, lipgloss.Center, lipgloss.Center, sb.String())
}

func (v *LoginView) SetError(err string) {
	v.error = err
}

func (v *LoginView) SetValidationError(err string) {
	v.validationErr = err
}

func (v *LoginView) GetCredentials() (string, string) {
	return v.username, v.password
}

func (v *LoginView) IsRegisterMode() bool {
	return v.mode == AuthModeRegister
}

func (v *LoginView) Reset() {
	v.username = ""
	v.password = ""
	v.confirmPass = ""
	v.focus = 0
	v.error = ""
	v.validationErr = ""
}
