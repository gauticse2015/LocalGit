package views

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/zed-base/zed-base/internal/models"
	"github.com/zed-base/zed-base/internal/ui/styles"
)

type DashboardView struct {
	width       int
	height      int
	repos       []models.Repository
	cursor      int
	showAddForm bool
	newRepoName string
	newRepoPath string
	formFocus   int // 0 = name, 1 = path, 2 = submit
	error       string
}

func NewDashboardView() DashboardView {
	return DashboardView{}
}

func (v *DashboardView) SetSize(width, height int) {
	v.width = width
	v.height = height
}

func (v *DashboardView) SetRepos(repos []models.Repository) {
	v.repos = repos
	if v.cursor >= len(repos) && len(repos) > 0 {
		v.cursor = len(repos) - 1
	}
}

func (v *DashboardView) Update(msg tea.Msg) tea.Cmd {
	if v.showAddForm {
		return v.updateForm(msg)
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if v.cursor > 0 {
				v.cursor--
			}
		case "down", "j":
			if v.cursor < len(v.repos)-1 {
				v.cursor++
			}
		case "n", "a":
			v.showAddForm = true
			v.formFocus = 0
			v.newRepoName = ""
			v.newRepoPath = ""
			v.error = ""
		case "enter":
			// Will be handled by parent to open repo
			return nil
		case "d", "delete":
			// Will be handled by parent to delete repo
			return nil
		}
	}
	return nil
}

func (v *DashboardView) updateForm(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab":
			v.formFocus = (v.formFocus + 1) % 3
		case "shift+tab":
			v.formFocus = (v.formFocus - 1 + 3) % 3
		case "enter":
			if v.formFocus == 2 {
				return nil // Submit - handled by parent
			}
			v.formFocus = (v.formFocus + 1) % 3
		case "esc":
			v.showAddForm = false
			v.error = ""
		case "backspace":
			if v.formFocus == 0 && len(v.newRepoName) > 0 {
				v.newRepoName = v.newRepoName[:len(v.newRepoName)-1]
			} else if v.formFocus == 1 && len(v.newRepoPath) > 0 {
				v.newRepoPath = v.newRepoPath[:len(v.newRepoPath)-1]
			}
		default:
			if len(msg.String()) == 1 {
				if v.formFocus == 0 {
					v.newRepoName += msg.String()
				} else if v.formFocus == 1 {
					v.newRepoPath += msg.String()
				}
			}
		}
	}
	return nil
}

func (v *DashboardView) View() string {
	if v.showAddForm {
		return v.renderForm()
	}
	return v.renderList()
}

func (v *DashboardView) renderList() string {
	title := styles.TitleStyle.Render("📚 Dashboard - Local Repositories")

	var sb strings.Builder
	sb.WriteString(title + "\n\n")

	if len(v.repos) == 0 {
		sb.WriteString(styles.MutedStyle.Render("No repositories found.\n"))
		sb.WriteString(styles.HelpStyle.Render("Press 'n' or 'a' to add a new repository.\n"))
	} else {
		for i, repo := range v.repos {
			prefix := "  "
			if i == v.cursor {
				prefix = "▶ "
			}

			name := repo.Name
			if i == v.cursor {
				name = styles.SelectedStyle.Render(name)
			}

			path := styles.MutedStyle.Render(fmt.Sprintf("  %s", repo.Path))

			line := prefix + "📁 " + name + path
			sb.WriteString(line + "\n")
		}
	}

	sb.WriteString("\n")
	sb.WriteString(styles.HelpStyle.Render("↑/↓: navigate • Enter: open • n/a: add new • d: delete • q: quit"))

	return sb.String()
}

func (v *DashboardView) renderForm() string {
	title := styles.TitleStyle.Render("➕ Add New Repository")

	nameLabel := "Repository Name:"
	if v.formFocus == 0 {
		nameLabel = styles.HighlightStyle.Render("► Repository Name:")
	}
	nameInput := styles.BoxStyle.Width(50).Render(v.newRepoName)
	if v.formFocus == 0 {
		nameInput = styles.BoxStyle.Width(50).Render(v.newRepoName + "█")
	}

	pathLabel := "Path:"
	if v.formFocus == 1 {
		pathLabel = styles.HighlightStyle.Render("► Path:")
	}
	pathInput := styles.BoxStyle.Width(50).Render(v.newRepoPath)
	if v.formFocus == 1 {
		pathInput = styles.BoxStyle.Width(50).Render(v.newRepoPath + "█")
	}

	submitStyle := styles.BoxStyle
	if v.formFocus == 2 {
		submitStyle = styles.SelectedStyle.Copy().Border(lipgloss.RoundedBorder()).Padding(1, 2)
	}
	submitBtn := submitStyle.Render("Create Repository")

	var sb strings.Builder
	sb.WriteString(title + "\n\n")
	sb.WriteString(nameLabel + "\n")
	sb.WriteString(nameInput + "\n\n")
	sb.WriteString(pathLabel + "\n")
	sb.WriteString(pathInput + "\n\n")
	sb.WriteString(submitBtn + "\n\n")

	if v.error != "" {
		sb.WriteString(styles.ErrorStyle.Render(v.error) + "\n\n")
	}

	sb.WriteString(styles.HelpStyle.Render("Tab: navigate • Enter: submit • Esc: cancel"))

	return lipgloss.Place(v.width, v.height, lipgloss.Center, lipgloss.Center, sb.String())
}

func (v *DashboardView) SelectedRepo() *models.Repository {
	if v.cursor < len(v.repos) {
		return &v.repos[v.cursor]
	}
	return nil
}

func (v *DashboardView) ShowAddForm() bool {
	return v.showAddForm
}

func (v *DashboardView) GetNewRepoInfo() (string, string) {
	return v.newRepoName, v.newRepoPath
}

func (v *DashboardView) SetError(err string) {
	v.error = err
}

func (v *DashboardView) HideForm() {
	v.showAddForm = false
	v.error = ""
}

func (v *DashboardView) GetCursor() int {
	return v.cursor
}
