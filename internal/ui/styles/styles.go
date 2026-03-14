package styles

import (
	"github.com/charmbracelet/lipgloss"
)

// Color palette - GitHub-inspired dark theme
var (
	PrimaryColor   = lipgloss.Color("#58a6ff") // GitHub blue
	SecondaryColor = lipgloss.Color("#8b949e") // Muted text
	SuccessColor   = lipgloss.Color("#3fb950") // Green
	DangerColor    = lipgloss.Color("#f85149") // Red
	WarningColor   = lipgloss.Color("#d29922") // Yellow
	BackgroundColor = lipgloss.Color("#0d1117") // Dark background
	SurfaceColor   = lipgloss.Color("#161b22") // Surface
	BorderColor    = lipgloss.Color("#30363d") // Border
	TextColor      = lipgloss.Color("#c9d1d9") // Main text
	HighlightColor = lipgloss.Color("#58a6ff") // Highlight
)

// Base styles
var (
	TitleStyle = lipgloss.NewStyle().
		Foreground(PrimaryColor).
		Bold(true).
		MarginBottom(1)

	SubtitleStyle = lipgloss.NewStyle().
		Foreground(SecondaryColor).
		Italic(true)

	NormalStyle = lipgloss.NewStyle().
		Foreground(TextColor)

	MutedStyle = lipgloss.NewStyle().
		Foreground(SecondaryColor)

	SuccessStyle = lipgloss.NewStyle().
		Foreground(SuccessColor).
		Bold(true)

	ErrorStyle = lipgloss.NewStyle().
		Foreground(DangerColor).
		Bold(true)

	WarningStyle = lipgloss.NewStyle().
		Foreground(WarningColor).
		Bold(true)

	HighlightStyle = lipgloss.NewStyle().
		Foreground(HighlightColor).
		Bold(true)

	SelectedStyle = lipgloss.NewStyle().
		Foreground(BackgroundColor).
		Background(PrimaryColor).
		Bold(true)

	BoxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(BorderColor).
		Padding(1, 2)

	TabStyle = lipgloss.NewStyle().
		Foreground(SecondaryColor).
		Padding(0, 2)

	ActiveTabStyle = lipgloss.NewStyle().
		Foreground(TextColor).
		Background(SurfaceColor).
		Padding(0, 2).
		Bold(true)

	HeaderStyle = lipgloss.NewStyle().
		Foreground(PrimaryColor).
		Bold(true).
		Underline(true)

	ListItemStyle = lipgloss.NewStyle().
		Foreground(TextColor).
		PaddingLeft(2)

	ListItemSelectedStyle = lipgloss.NewStyle().
		Foreground(BackgroundColor).
		Background(PrimaryColor).
		PaddingLeft(1).
		Bold(true)

	PanelStyle = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(BorderColor).
		Padding(0, 1)

	StatusBarStyle = lipgloss.NewStyle().
		Foreground(TextColor).
		Background(SurfaceColor).
		Padding(0, 1)

	HelpStyle = lipgloss.NewStyle().
		Foreground(SecondaryColor).
		MarginTop(1)
)

// Tab names
var TabNames = []string{"Files", "Commits", "Issues", "Branches", "PR"}

// GetTabStyle returns the appropriate style for a tab based on whether it's active
func GetTabStyle(active bool) lipgloss.Style {
	if active {
		return ActiveTabStyle
	}
	return TabStyle
}

// GetStatusColor returns the appropriate color for a status
func GetStatusColor(status string) lipgloss.Style {
	switch status {
	case "open":
		return lipgloss.NewStyle().Foreground(SuccessColor)
	case "closed":
		return lipgloss.NewStyle().Foreground(DangerColor)
	case "merged":
		return lipgloss.NewStyle().Foreground(PrimaryColor)
	default:
		return lipgloss.NewStyle().Foreground(SecondaryColor)
	}
}
