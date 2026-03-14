package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/zed-base/zed-base/internal/models"
	"github.com/zed-base/zed-base/internal/ui/styles"
)

type ListView struct {
	items       []ListItem
	cursor      int
	selectedIdx int
	width       int
	height      int
	viewport    viewport.Model
	title       string
	emptyMsg    string
}

type ListItem struct {
	ID       int
	Title    string
	Subtitle string
	Status   string
	Data     interface{}
}

func NewListView(title, emptyMsg string, width, height int) ListView {
	vp := viewport.New(width, height-3)
	return ListView{
		title:    title,
		emptyMsg: emptyMsg,
		width:    width,
		height:   height,
		viewport: vp,
	}
}

func (lv *ListView) SetItems(items []ListItem) {
	lv.items = items
	lv.cursor = 0
	lv.selectedIdx = 0
	lv.updateViewport()
}

func (lv *ListView) SetSize(width, height int) {
	lv.width = width
	lv.height = height
	lv.viewport.Width = width
	lv.viewport.Height = height - 3
	lv.updateViewport()
}

func (lv *ListView) SelectedItem() *ListItem {
	if lv.cursor < len(lv.items) {
		return &lv.items[lv.cursor]
	}
	return nil
}

func (lv *ListView) updateViewport() {
	lv.viewport.SetContent(lv.render())
}

func (lv *ListView) render() string {
	if len(lv.items) == 0 {
		return styles.MutedStyle.Render(lv.emptyMsg)
	}

	var sb strings.Builder
	for i, item := range lv.items {
		prefix := "  "
		if i == lv.cursor {
			prefix = "▶ "
		}

		title := item.Title
		if i == lv.cursor {
			title = styles.SelectedStyle.Render(title)
		}

		status := ""
		if item.Status != "" {
			status = " " + styles.GetStatusColor(item.Status).Render(fmt.Sprintf("[%s]", item.Status))
		}

		subtitle := ""
		if item.Subtitle != "" {
			subtitle = "\n    " + styles.MutedStyle.Render(item.Subtitle)
		}

		line := prefix + title + status + subtitle
		sb.WriteString(line + "\n")
	}
	return sb.String()
}

func (lv *ListView) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if lv.cursor > 0 {
				lv.cursor--
				lv.updateViewport()
			}
		case "down", "j":
			if lv.cursor < len(lv.items)-1 {
				lv.cursor++
				lv.updateViewport()
			}
		case "enter":
			lv.selectedIdx = lv.cursor
			lv.updateViewport()
		case "pgup":
			lv.cursor -= 10
			if lv.cursor < 0 {
				lv.cursor = 0
			}
			lv.updateViewport()
		case "pgdown":
			lv.cursor += 10
			if lv.cursor >= len(lv.items) {
				lv.cursor = len(lv.items) - 1
			}
			lv.updateViewport()
		}
	}
	lv.viewport, cmd = lv.viewport.Update(msg)
	return cmd
}

func (lv *ListView) View() string {
	header := styles.TitleStyle.Render(lv.title)
	if len(lv.items) > 0 {
		header += styles.MutedStyle.Render(fmt.Sprintf(" (%d items)", len(lv.items)))
	}
	return header + "\n" + lv.viewport.View()
}

func (lv *ListView) SetTitle(title string) {
	lv.title = title
}

// CommitsToItems converts commits to list items
func CommitsToItems(commits []models.Commit) []ListItem {
	items := make([]ListItem, len(commits))
	for i, c := range commits {
		items[i] = ListItem{
			ID:       i,
			Title:    fmt.Sprintf("%s %s", c.ShortHash, c.Message),
			Subtitle: fmt.Sprintf("%s <%s> • %s", c.Author, c.Email, c.Date.Format("Jan 02, 2006")),
			Data:     c,
		}
	}
	return items
}

// IssuesToItems converts issues to list items
func IssuesToItems(issues []models.Issue) []ListItem {
	items := make([]ListItem, len(issues))
	for i, issue := range issues {
		subtitle := ""
		if issue.Body != "" {
			body := issue.Body
			if len(body) > 60 {
				body = body[:60] + "..."
			}
			subtitle = body
		}
		items[i] = ListItem{
			ID:       issue.ID,
			Title:    fmt.Sprintf("#%d %s", issue.ID, issue.Title),
			Subtitle: subtitle,
			Status:   issue.Status,
			Data:     issue,
		}
	}
	return items
}

// BranchesToItems converts branches to list items
func BranchesToItems(branches []models.Branch) []ListItem {
	items := make([]ListItem, len(branches))
	for i, b := range branches {
		title := b.Name
		if b.IsCurrent {
			title = "* " + title
		}
		subtitle := ""
		if b.IsRemote {
			subtitle = "remote"
		}
		items[i] = ListItem{
			ID:       i,
			Title:    title,
			Subtitle: subtitle,
			Status:   map[bool]string{true: "current", false: ""}[b.IsCurrent],
			Data:     b,
		}
	}
	return items
}

// PRsToItems converts pull requests to list items
func PRsToItems(prs []models.PullRequest) []ListItem {
	items := make([]ListItem, len(prs))
	for i, pr := range prs {
		subtitle := fmt.Sprintf("%s → %s", pr.Source, pr.Target)
		items[i] = ListItem{
			ID:       pr.ID,
			Title:    fmt.Sprintf("#%d %s", pr.ID, pr.Title),
			Subtitle: subtitle,
			Status:   pr.Status,
			Data:     pr,
		}
	}
	return items
}
