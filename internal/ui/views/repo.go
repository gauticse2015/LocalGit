package views

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/zed-base/zed-base/internal/git"
	"github.com/zed-base/zed-base/internal/models"
	"github.com/zed-base/zed-base/internal/ui/components"
	"github.com/zed-base/zed-base/internal/ui/styles"
)

type Tab int

const (
	TabFiles Tab = iota
	TabCommits
	TabIssues
	TabBranches
	TabPR
)

type RepoView struct {
	width        int
	height       int
	repo         *models.Repository
	gitRepo      *git.GitRepo
	activeTab    Tab
	cursor       int

	// Components
	fileTree     components.FileTree
	codeViewer   components.CodeViewer
	commitsList  components.ListView
	issuesList   components.ListView
	branchesList components.ListView
	prList       components.ListView

	// Data
	files        []models.FileNode
	commits      []models.Commit
	issues       []models.Issue
	branches     []models.Branch
	prs          []models.PullRequest

	// Issue creation
	showIssueForm bool
	issueTitle    string
	issueBody     string
	issueFormFocus int

	// Comment on issue
	showCommentForm bool
	commentText     string
	selectedIssue   *models.Issue

	// PR creation
	showPRForm    bool
	prTitle       string
	prBody        string
	prSource      string
	prTarget      string
	prFormFocus   int

	// Branch creation
	showBranchForm bool
	branchName     string

	// File creation
	showFileForm   bool
	newFileName    string
	newFileContent string
	fileFormFocus  int // 0 = name, 1 = content, 2 = submit

	// Commit
	showCommitForm  bool
	commitMessage   string

	error string
}

func NewRepoView() RepoView {
	return RepoView{
		activeTab: TabFiles,
	}
}

func (v *RepoView) SetRepo(repo *models.Repository) {
	v.repo = repo
	var err error
	v.gitRepo, err = git.OpenRepository(repo.Path)
	if err != nil {
		// Try to init if not a git repo
		v.gitRepo, err = git.InitRepository(repo.Path)
	}
	v.loadData()
}

func (v *RepoView) loadData() {
	if v.gitRepo == nil {
		return
	}

	// Load files
	v.files, _ = v.gitRepo.GetFileTree()
	v.fileTree.SetFiles(v.files)

	// Load commits
	v.commits, _ = v.gitRepo.GetCommits(100)
	v.commitsList = components.NewListView("📝 Commits", "No commits yet", v.width, v.height)
	v.commitsList.SetItems(components.CommitsToItems(v.commits))

	// Load branches
	v.branches, _ = v.gitRepo.GetBranches()
	v.branchesList = components.NewListView("🌿 Branches", "No branches", v.width, v.height)
	v.branchesList.SetItems(components.BranchesToItems(v.branches))
}

func (v *RepoView) SetSize(width, height int) {
	v.width = width
	v.height = height
	v.fileTree.SetSize(width/2-2, height-8)
	v.codeViewer.SetSize(width/2-2, height-8)
	v.commitsList.SetSize(width-4, height-8)
	v.issuesList.SetSize(width-4, height-8)
	v.branchesList.SetSize(width-4, height-8)
	v.prList.SetSize(width-4, height-8)
}

func (v *RepoView) SetIssues(issues []models.Issue) {
	v.issues = issues
	v.issuesList = components.NewListView("🐛 Issues", "No issues yet. Press 'n' to create one.", v.width, v.height)
	v.issuesList.SetItems(components.IssuesToItems(issues))
	v.issuesList.SetSize(v.width-4, v.height-8)
}

func (v *RepoView) SetPRs(prs []models.PullRequest) {
	v.prs = prs
	v.prList = components.NewListView("🔀 Pull Requests", "No pull requests yet. Press 'n' to create one.", v.width, v.height)
	v.prList.SetItems(components.PRsToItems(prs))
	v.prList.SetSize(v.width-4, v.height-8)
}

func (v *RepoView) Update(msg tea.Msg) tea.Cmd {
	if v.showIssueForm {
		return v.updateIssueForm(msg)
	}
	if v.showCommentForm {
		return v.updateCommentForm(msg)
	}
	if v.showPRForm {
		return v.updatePRForm(msg)
	}
	if v.showBranchForm {
		return v.updateBranchForm(msg)
	}
	if v.showFileForm {
		return v.updateFileForm(msg)
	}
	if v.showCommitForm {
		return v.updateCommitForm(msg)
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab":
			v.activeTab = Tab((int(v.activeTab) + 1) % 5)
		case "shift+tab":
			v.activeTab = Tab((int(v.activeTab) - 1 + 5) % 5)
		case "1":
			v.activeTab = TabFiles
		case "2":
			v.activeTab = TabCommits
		case "3":
			v.activeTab = TabIssues
		case "4":
			v.activeTab = TabBranches
		case "5":
			v.activeTab = TabPR
		case "back", "esc":
			// Signal to go back to dashboard
			return nil
		}

		switch v.activeTab {
		case TabFiles:
			v.fileTree.Update(msg)
			switch msg.String() {
			case "n":
				v.showFileForm = true
				v.newFileName = ""
				v.newFileContent = ""
				v.fileFormFocus = 0
			case "c":
				// Show commit form
				v.showCommitForm = true
				v.commitMessage = ""
			}
		case TabCommits:
			v.commitsList.Update(msg)
		case TabIssues:
			v.issuesList.Update(msg)
			switch msg.String() {
			case "n":
				v.showIssueForm = true
				v.issueTitle = ""
				v.issueBody = ""
				v.issueFormFocus = 0
			case "c":
				if item := v.issuesList.SelectedItem(); item != nil {
					if issue, ok := item.Data.(models.Issue); ok {
						v.selectedIssue = &issue
						v.showCommentForm = true
						v.commentText = ""
					}
				}
			case "x":
				if item := v.issuesList.SelectedItem(); item != nil {
					if issue, ok := item.Data.(models.Issue); ok {
						v.selectedIssue = &issue
					}
				}
			}
		case TabBranches:
			v.branchesList.Update(msg)
			switch msg.String() {
			case "n":
				v.showBranchForm = true
				v.branchName = ""
			case "enter":
				if item := v.branchesList.SelectedItem(); item != nil {
					if branch, ok := item.Data.(models.Branch); ok {
						v.gitRepo.CheckoutBranch(branch.Name)
						v.loadData()
					}
				}
			}
		case TabPR:
			v.prList.Update(msg)
			switch msg.String() {
			case "n":
				v.showPRForm = true
				v.prTitle = ""
				v.prBody = ""
				v.prSource = ""
				v.prTarget = ""
				v.prFormFocus = 0
			}
		}
	}
	return nil
}

func (v *RepoView) updateIssueForm(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab":
			v.issueFormFocus = (v.issueFormFocus + 1) % 3
		case "enter":
			if v.issueFormFocus == 2 {
				return nil // Submit - handled by parent
			}
			v.issueFormFocus = (v.issueFormFocus + 1) % 3
		case "esc":
			v.showIssueForm = false
		case "backspace":
			if v.issueFormFocus == 0 && len(v.issueTitle) > 0 {
				v.issueTitle = v.issueTitle[:len(v.issueTitle)-1]
			} else if v.issueFormFocus == 1 && len(v.issueBody) > 0 {
				v.issueBody = v.issueBody[:len(v.issueBody)-1]
			}
		default:
			if len(msg.String()) == 1 {
				if v.issueFormFocus == 0 {
					v.issueTitle += msg.String()
				} else if v.issueFormFocus == 1 {
					v.issueBody += msg.String()
				}
			}
		}
	}
	return nil
}

func (v *RepoView) updateCommentForm(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			return nil // Submit - handled by parent
		case "esc":
			v.showCommentForm = false
		case "backspace":
			if len(v.commentText) > 0 {
				v.commentText = v.commentText[:len(v.commentText)-1]
			}
		default:
			if len(msg.String()) == 1 {
				v.commentText += msg.String()
			}
		}
	}
	return nil
}

func (v *RepoView) updatePRForm(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab":
			v.prFormFocus = (v.prFormFocus + 1) % 5
		case "enter":
			if v.prFormFocus == 4 {
				return nil // Submit - handled by parent
			}
			v.prFormFocus = (v.prFormFocus + 1) % 5
		case "esc":
			v.showPRForm = false
		case "backspace":
			switch v.prFormFocus {
			case 0:
				if len(v.prTitle) > 0 { v.prTitle = v.prTitle[:len(v.prTitle)-1] }
			case 1:
				if len(v.prBody) > 0 { v.prBody = v.prBody[:len(v.prBody)-1] }
			case 2:
				if len(v.prSource) > 0 { v.prSource = v.prSource[:len(v.prSource)-1] }
			case 3:
				if len(v.prTarget) > 0 { v.prTarget = v.prTarget[:len(v.prTarget)-1] }
			}
		default:
			if len(msg.String()) == 1 {
				switch v.prFormFocus {
				case 0: v.prTitle += msg.String()
				case 1: v.prBody += msg.String()
				case 2: v.prSource += msg.String()
				case 3: v.prTarget += msg.String()
				}
			}
		}
	}
	return nil
}

func (v *RepoView) updateBranchForm(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			return nil // Submit - handled by parent
		case "esc":
			v.showBranchForm = false
		case "backspace":
			if len(v.branchName) > 0 {
				v.branchName = v.branchName[:len(v.branchName)-1]
			}
		default:
			if len(msg.String()) == 1 {
				v.branchName += msg.String()
			}
		}
	}
	return nil
}

func (v *RepoView) updateFileForm(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab":
			v.fileFormFocus = (v.fileFormFocus + 1) % 3
		case "enter":
			if v.fileFormFocus == 2 {
				return nil // Submit - handled by parent
			}
			v.fileFormFocus = (v.fileFormFocus + 1) % 3
		case "esc":
			v.showFileForm = false
		case "backspace":
			if v.fileFormFocus == 0 && len(v.newFileName) > 0 {
				v.newFileName = v.newFileName[:len(v.newFileName)-1]
			} else if v.fileFormFocus == 1 && len(v.newFileContent) > 0 {
				v.newFileContent = v.newFileContent[:len(v.newFileContent)-1]
			}
		default:
			if len(msg.String()) == 1 {
				if v.fileFormFocus == 0 {
					v.newFileName += msg.String()
				} else if v.fileFormFocus == 1 {
					v.newFileContent += msg.String()
				}
			}
		}
	}
	return nil
}

func (v *RepoView) updateCommitForm(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			return nil // Submit - handled by parent
		case "esc":
			v.showCommitForm = false
		case "backspace":
			if len(v.commitMessage) > 0 {
				v.commitMessage = v.commitMessage[:len(v.commitMessage)-1]
			}
		default:
			if len(msg.String()) == 1 {
				v.commitMessage += msg.String()
			}
		}
	}
	return nil
}

func (v *RepoView) View() string {
	if v.showIssueForm {
		return v.renderIssueForm()
	}
	if v.showCommentForm {
		return v.renderCommentForm()
	}
	if v.showPRForm {
		return v.renderPRForm()
	}
	if v.showBranchForm {
		return v.renderBranchForm()
	}
	if v.showFileForm {
		return v.renderFileForm()
	}
	if v.showCommitForm {
		return v.renderCommitForm()
	}

	var sb strings.Builder

	// Header with repo name
	header := styles.TitleStyle.Render(fmt.Sprintf("📁 %s", v.repo.Name))
	if v.repo.RemoteURL != "" {
		header += styles.MutedStyle.Render(fmt.Sprintf("  •  %s", v.repo.RemoteURL))
	}
	sb.WriteString(header + "\n")

	// Tabs
	sb.WriteString(v.renderTabs() + "\n\n")

	// Content based on active tab
	switch v.activeTab {
	case TabFiles:
		sb.WriteString(v.renderFilesTab())
	case TabCommits:
		sb.WriteString(v.renderCommitsTab())
	case TabIssues:
		sb.WriteString(v.renderIssuesTab())
	case TabBranches:
		sb.WriteString(v.renderBranchesTab())
	case TabPR:
		sb.WriteString(v.renderPRTab())
	}

	// Help bar
	sb.WriteString("\n" + styles.HelpStyle.Render(v.getHelpText()))

	return sb.String()
}

func (v *RepoView) renderTabs() string {
	var tabs []string
	for i, name := range styles.TabNames {
		style := styles.GetTabStyle(int(v.activeTab) == i)
		tab := style.Render(fmt.Sprintf("%d %s", i+1, name))
		tabs = append(tabs, tab)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
}

func (v *RepoView) renderFilesTab() string {
	// Split view: tree on left, content on right
	left := v.fileTree.View()
	right := v.codeViewer.View()

	// If a file is selected, show its content
	if selected := v.fileTree.SelectedFile(); selected != "" {
		content, _ := v.gitRepo.GetFileContent(selected)
		v.codeViewer.SetContent(selected, content)
		right = v.codeViewer.View()
	}

	return lipgloss.JoinHorizontal(lipgloss.Top,
		styles.PanelStyle.Width(v.width/2).Height(v.height-12).Render(left),
		styles.PanelStyle.Width(v.width/2).Height(v.height-12).Render(right),
	)
}

func (v *RepoView) renderCommitsTab() string {
	return v.commitsList.View()
}

func (v *RepoView) renderIssuesTab() string {
	return v.issuesList.View()
}

func (v *RepoView) renderBranchesTab() string {
	return v.branchesList.View()
}

func (v *RepoView) renderPRTab() string {
	return v.prList.View()
}

func (v *RepoView) renderIssueForm() string {
	title := styles.TitleStyle.Render("🐛 Create New Issue")

	titleLabel := "Title:"
	if v.issueFormFocus == 0 {
		titleLabel = styles.HighlightStyle.Render("► Title:")
	}
	titleInput := styles.BoxStyle.Width(60).Render(v.issueTitle)
	if v.issueFormFocus == 0 {
		titleInput = styles.BoxStyle.Width(60).Render(v.issueTitle + "█")
	}

	bodyLabel := "Description:"
	if v.issueFormFocus == 1 {
		bodyLabel = styles.HighlightStyle.Render("► Description:")
	}
	bodyInput := styles.BoxStyle.Width(60).Height(5).Render(v.issueBody)
	if v.issueFormFocus == 1 {
		bodyInput = styles.BoxStyle.Width(60).Height(5).Render(v.issueBody + "█")
	}

	submitStyle := styles.BoxStyle
	if v.issueFormFocus == 2 {
		submitStyle = styles.SelectedStyle.Copy().Border(lipgloss.RoundedBorder()).Padding(1, 2)
	}
	submitBtn := submitStyle.Render("Create Issue")

	var sb strings.Builder
	sb.WriteString(title + "\n\n")
	sb.WriteString(titleLabel + "\n")
	sb.WriteString(titleInput + "\n\n")
	sb.WriteString(bodyLabel + "\n")
	sb.WriteString(bodyInput + "\n\n")
	sb.WriteString(submitBtn + "\n\n")
	sb.WriteString(styles.HelpStyle.Render("Tab: navigate • Enter: submit • Esc: cancel"))

	return lipgloss.Place(v.width, v.height, lipgloss.Center, lipgloss.Center, sb.String())
}

func (v *RepoView) renderCommentForm() string {
	title := styles.TitleStyle.Render("💬 Add Comment")
	if v.selectedIssue != nil {
		title += styles.MutedStyle.Render(fmt.Sprintf(" to #%d %s", v.selectedIssue.ID, v.selectedIssue.Title))
	}

	textInput := styles.BoxStyle.Width(60).Height(5).Render(v.commentText)
	if len(v.commentText) == 0 {
		textInput = styles.BoxStyle.Width(60).Height(5).Render("█")
	} else {
		textInput = styles.BoxStyle.Width(60).Height(5).Render(v.commentText + "█")
	}

	var sb strings.Builder
	sb.WriteString(title + "\n\n")
	sb.WriteString(styles.MutedStyle.Render("Comment:") + "\n")
	sb.WriteString(textInput + "\n\n")
	sb.WriteString(styles.BoxStyle.Render("Submit") + "\n\n")
	sb.WriteString(styles.HelpStyle.Render("Enter: submit • Esc: cancel"))

	return lipgloss.Place(v.width, v.height, lipgloss.Center, lipgloss.Center, sb.String())
}

func (v *RepoView) renderPRForm() string {
	title := styles.TitleStyle.Render("🔀 Create Pull Request")

	fields := []struct {
		label string
		value string
		focus int
	}{
		{"Title:", v.prTitle, 0},
		{"Description:", v.prBody, 1},
		{"Source Branch:", v.prSource, 2},
		{"Target Branch:", v.prTarget, 3},
	}

	var sb strings.Builder
	sb.WriteString(title + "\n\n")

	for _, f := range fields {
		label := f.label
		if v.prFormFocus == f.focus {
			label = styles.HighlightStyle.Render("► " + f.label)
		}
		input := styles.BoxStyle.Width(50).Render(f.value)
		if v.prFormFocus == f.focus {
			input = styles.BoxStyle.Width(50).Render(f.value + "█")
		}
		sb.WriteString(label + "\n")
		sb.WriteString(input + "\n\n")
	}

	submitStyle := styles.BoxStyle
	if v.prFormFocus == 4 {
		submitStyle = styles.SelectedStyle.Copy().Border(lipgloss.RoundedBorder()).Padding(1, 2)
	}
	sb.WriteString(submitStyle.Render("Create PR") + "\n\n")
	sb.WriteString(styles.HelpStyle.Render("Tab: navigate • Enter: submit • Esc: cancel"))

	return lipgloss.Place(v.width, v.height, lipgloss.Center, lipgloss.Center, sb.String())
}

func (v *RepoView) renderBranchForm() string {
	title := styles.TitleStyle.Render("🌿 Create New Branch")

	label := "Branch Name:"
	if len(v.branchName) == 0 {
		label = styles.HighlightStyle.Render("► Branch Name:")
	}
	input := styles.BoxStyle.Width(40).Render(v.branchName + "█")

	var sb strings.Builder
	sb.WriteString(title + "\n\n")
	sb.WriteString(label + "\n")
	sb.WriteString(input + "\n\n")
	sb.WriteString(styles.BoxStyle.Render("Create") + "\n\n")
	sb.WriteString(styles.HelpStyle.Render("Enter: create • Esc: cancel"))

	return lipgloss.Place(v.width, v.height, lipgloss.Center, lipgloss.Center, sb.String())
}

func (v *RepoView) renderFileForm() string {
	title := styles.TitleStyle.Render("📄 Create New File")

	nameLabel := "File Name:"
	if v.fileFormFocus == 0 {
		nameLabel = styles.HighlightStyle.Render("► File Name:")
	}
	nameInput := styles.BoxStyle.Width(50).Render(v.newFileName)
	if v.fileFormFocus == 0 {
		nameInput = styles.BoxStyle.Width(50).Render(v.newFileName + "█")
	}

	contentLabel := "Content:"
	if v.fileFormFocus == 1 {
		contentLabel = styles.HighlightStyle.Render("► Content:")
	}
	contentInput := styles.BoxStyle.Width(50).Height(8).Render(v.newFileContent)
	if v.fileFormFocus == 1 {
		contentInput = styles.BoxStyle.Width(50).Height(8).Render(v.newFileContent + "█")
	}

	submitStyle := styles.BoxStyle
	if v.fileFormFocus == 2 {
		submitStyle = styles.SelectedStyle.Copy().Border(lipgloss.RoundedBorder()).Padding(1, 2)
	}
	submitBtn := submitStyle.Render("Create File")

	var sb strings.Builder
	sb.WriteString(title + "\n\n")
	sb.WriteString(nameLabel + "\n")
	sb.WriteString(nameInput + "\n\n")
	sb.WriteString(contentLabel + "\n")
	sb.WriteString(contentInput + "\n\n")
	sb.WriteString(submitBtn + "\n\n")
	sb.WriteString(styles.HelpStyle.Render("Tab: navigate • Enter: submit • Esc: cancel"))

	return lipgloss.Place(v.width, v.height, lipgloss.Center, lipgloss.Center, sb.String())
}

func (v *RepoView) renderCommitForm() string {
	title := styles.TitleStyle.Render("💾 Commit Changes")

	// Show staged files
	staged := v.fileTree.StagedFiles()
	var stagedList string
	if len(staged) == 0 {
		stagedList = styles.WarningStyle.Render("No files staged! Press 's' in Files tab to stage files.")
	} else {
		stagedList = styles.SuccessStyle.Render("Staged Files:\n")
		for _, f := range staged {
			stagedList += "  ● " + f + "\n"
		}
	}
	statusBox := styles.PanelStyle.Width(60).Render(stagedList)

	label := "Commit Message:"
	if len(v.commitMessage) == 0 {
		label = styles.HighlightStyle.Render("► Commit Message:")
	}
	input := styles.BoxStyle.Width(60).Render(v.commitMessage)
	if len(v.commitMessage) == 0 {
		input = styles.BoxStyle.Width(60).Render("█")
	} else {
		input = styles.BoxStyle.Width(60).Render(v.commitMessage + "█")
	}

	var sb strings.Builder
	sb.WriteString(title + "\n\n")
	sb.WriteString(statusBox + "\n\n")
	sb.WriteString(label + "\n")
	sb.WriteString(input + "\n\n")
	sb.WriteString(styles.BoxStyle.Render("Commit") + "\n\n")
	sb.WriteString(styles.HelpStyle.Render("Enter: commit • Esc: cancel"))

	return lipgloss.Place(v.width, v.height, lipgloss.Center, lipgloss.Center, sb.String())
}

func (v *RepoView) StagedFiles() []string {
	return v.fileTree.StagedFiles()
}

func (v *RepoView) ClearStaged() {
	v.fileTree.ClearStaged()
}

func (v *RepoView) getHelpText() string {
	base := "Tab: switch tab • 1-5: direct tab • Esc: back • q: quit"
	switch v.activeTab {
	case TabFiles:
		return base + " • ↑/↓: navigate • Enter: select file • n: new file • s: stage • c: commit"
	case TabCommits:
		return base + " • ↑/↓: navigate"
	case TabIssues:
		return base + " • ↑/↓: navigate • n: new • c: comment • x: close/reopen"
	case TabBranches:
		return base + " • ↑/↓: navigate • n: new • Enter: checkout"
	case TabPR:
		return base + " • ↑/↓: navigate • n: new"
	}
	return base
}

func (v *RepoView) ActiveTab() Tab {
	return v.activeTab
}

func (v *RepoView) GetIssueFormData() (string, string) {
	return v.issueTitle, v.issueBody
}

func (v *RepoView) GetCommentText() string {
	return v.commentText
}

func (v *RepoView) GetSelectedIssue() *models.Issue {
	return v.selectedIssue
}

func (v *RepoView) GetPRFormData() (string, string, string, string) {
	return v.prTitle, v.prBody, v.prSource, v.prTarget
}

func (v *RepoView) GetBranchName() string {
	return v.branchName
}

func (v *RepoView) HideIssueForm() {
	v.showIssueForm = false
}

func (v *RepoView) HideCommentForm() {
	v.showCommentForm = false
}

func (v *RepoView) HidePRForm() {
	v.showPRForm = false
}

func (v *RepoView) HideBranchForm() {
	v.showBranchForm = false
}

func (v *RepoView) ShowFileForm() bool { return v.showFileForm }
func (v *RepoView) ShowCommitForm() bool { return v.showCommitForm }

func (v *RepoView) GetFileFormData() (string, string) {
	return v.newFileName, v.newFileContent
}

func (v *RepoView) GetCommitMessage() string {
	return v.commitMessage
}

func (v *RepoView) HideFileForm() {
	v.showFileForm = false
}

func (v *RepoView) HideCommitForm() {
	v.showCommitForm = false
}

func (v *RepoView) GitRepo() *git.GitRepo {
	return v.gitRepo
}

func (v *RepoView) SelectedIssue() *models.Issue {
	if item := v.issuesList.SelectedItem(); item != nil {
		if issue, ok := item.Data.(models.Issue); ok {
			return &issue
		}
	}
	return nil
}

func (v *RepoView) SelectedBranch() *models.Branch {
	if item := v.branchesList.SelectedItem(); item != nil {
		if branch, ok := item.Data.(models.Branch); ok {
			return &branch
		}
	}
	return nil
}

func (v *RepoView) SelectedPR() *models.PullRequest {
	if item := v.prList.SelectedItem(); item != nil {
		if pr, ok := item.Data.(models.PullRequest); ok {
			return &pr
		}
	}
	return nil
}

func (v *RepoView) SetError(err string) {
	v.error = err
}

// Public getters for form states
func (v *RepoView) ShowIssueForm() bool    { return v.showIssueForm }
func (v *RepoView) ShowCommentForm() bool  { return v.showCommentForm }
func (v *RepoView) ShowPRForm() bool       { return v.showPRForm }
func (v *RepoView) ShowBranchForm() bool   { return v.showBranchForm }
