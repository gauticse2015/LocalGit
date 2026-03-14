package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/zed-base/zed-base/internal/db"
	"github.com/zed-base/zed-base/internal/git"
	"github.com/zed-base/zed-base/internal/models"
	"github.com/zed-base/zed-base/internal/ui/styles"
	"github.com/zed-base/zed-base/internal/ui/views"
)

type State int

const (
	StateSplash State = iota
	StateLogin
	StateDashboard
	StateRepo
)

type App struct {
	state        State
	width        int
	height       int

	// Data
	db           *db.DB
	currentUser  *models.User
	repos        []models.Repository
	currentRepo  *models.Repository

	// Views
	splash       views.SplashView
	login        views.LoginView
	dashboard    views.DashboardView
	repoView     views.RepoView

	// Status
	error        string
	message      string
}

func NewApp() (*App, error) {
	// Initialize database
	homeDir, _ := os.UserHomeDir()
	dbPath := filepath.Join(homeDir, ".zed-base", "zed-base.db")
	database, err := db.NewDB(dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	app := &App{
		state:     StateSplash,
		db:        database,
		splash:    views.NewSplashView(),
		login:     views.NewLoginView(),
		dashboard: views.NewDashboardView(),
		repoView:  views.NewRepoView(),
	}

	// Load repos
	app.loadRepos()

	return app, nil
}

func (a *App) loadRepos() {
	repos, err := a.db.ListRepositories()
	if err != nil {
		a.error = err.Error()
		return
	}
	a.repos = repos
	a.dashboard.SetRepos(repos)
}

func (a *App) Init() tea.Cmd {
	return nil
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.splash.SetSize(msg.Width, msg.Height)
		a.login.SetSize(msg.Width, msg.Height)
		a.dashboard.SetSize(msg.Width, msg.Height)
		a.repoView.SetSize(msg.Width, msg.Height)
		return a, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return a, tea.Quit
		case "q":
			switch a.state {
			case StateSplash, StateLogin:
				return a, tea.Quit
			case StateDashboard:
				if !a.dashboard.ShowAddForm() {
					return a, tea.Quit
				}
			case StateRepo:
				// Let repo view handle q
			}
		}
	}

	switch a.state {
	case StateSplash:
		return a.updateSplash(msg)
	case StateLogin:
		return a.updateLogin(msg)
	case StateDashboard:
		return a.updateDashboard(msg)
	case StateRepo:
		return a.updateRepo(msg)
	}

	return a, cmd
}

func (a *App) updateSplash(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			a.state = StateLogin
			return a, nil
		case "q":
			return a, tea.Quit
		}
	}
	return a, nil
}

func (a *App) updateLogin(msg tea.Msg) (tea.Model, tea.Cmd) {
	a.login.Update(msg)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if !a.login.IsSubmitted() {
				return a, nil
			}

			// Validate first
			valErr := a.login.ValidateCredentials()
			if valErr != "" {
				a.login.SetValidationError(valErr)
				return a, nil
			}

			username, password := a.login.GetCredentials()
			if username != "" && password != "" {
				if a.login.IsRegisterMode() {
					// Register: create new user
					// Check if user already exists
					_, err := a.db.GetUserByUsername(username)
					if err == nil {
						a.login.SetError("Username already exists")
						return a, nil
					}
					user, err := a.db.CreateUser(username, password)
					if err != nil {
						a.login.SetError("Failed to create user: " + err.Error())
						return a, nil
					}
					a.currentUser = user
					a.state = StateDashboard
					return a, nil
				} else {
					// Login: verify existing user (don't create)
					user, err := a.db.VerifyUser(username, password)
					if err != nil {
						a.login.SetError("Invalid username or password")
						return a, nil
					}
					a.currentUser = user
					a.state = StateDashboard
					return a, nil
				}
			}
		case "q":
			return a, tea.Quit
		}
	}
	return a, nil
}

func (a *App) updateDashboard(msg tea.Msg) (tea.Model, tea.Cmd) {
	a.dashboard.Update(msg)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if a.dashboard.ShowAddForm() {
				// Submit form
				name, path := a.dashboard.GetNewRepoInfo()
				if name != "" && path != "" {
					// Create repo
					if err := os.MkdirAll(path, 0755); err != nil {
						a.dashboard.SetError("Failed to create directory: " + err.Error())
						return a, nil
					}
					_, err := git.InitRepository(path)
					if err != nil {
						a.dashboard.SetError("Failed to init git repo: " + err.Error())
						return a, nil
					}
					repo, err := a.db.CreateRepository(name, path, "")
					if err != nil {
						a.dashboard.SetError("Failed to save repo: " + err.Error())
						return a, nil
					}
					a.repos = append(a.repos, *repo)
					a.dashboard.SetRepos(a.repos)
					a.dashboard.HideForm()
				}
			} else if repo := a.dashboard.SelectedRepo(); repo != nil {
				a.currentRepo = repo
				a.repoView.SetRepo(repo)
				// Load issues and PRs
				issues, _ := a.db.ListIssues(repo.ID)
				a.repoView.SetIssues(issues)
				prs, _ := a.db.ListPullRequests(repo.ID)
				a.repoView.SetPRs(prs)
				a.state = StateRepo
			}
		case "d":
			if !a.dashboard.ShowAddForm() {
				if repo := a.dashboard.SelectedRepo(); repo != nil {
					a.db.DeleteRepository(repo.ID)
					a.loadRepos()
				}
			}
		case "esc":
			if a.dashboard.ShowAddForm() {
				a.dashboard.HideForm()
			}
		}
	}
	return a, nil
}

func (a *App) updateRepo(msg tea.Msg) (tea.Model, tea.Cmd) {
	a.repoView.Update(msg)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q":
			// Quit only if not in any form
			if !a.repoView.ShowIssueForm() && !a.repoView.ShowCommentForm() && !a.repoView.ShowPRForm() && !a.repoView.ShowBranchForm() && !a.repoView.ShowFileForm() && !a.repoView.ShowCommitForm() {
				return a, tea.Quit
			}
			return a, nil
		case "esc", "back":
			// Go back to dashboard (only if not in form)
			if !a.repoView.ShowIssueForm() && !a.repoView.ShowCommentForm() && !a.repoView.ShowPRForm() && !a.repoView.ShowBranchForm() && !a.repoView.ShowFileForm() && !a.repoView.ShowCommitForm() {
				a.state = StateDashboard
				a.loadRepos()
			}
			return a, nil
		case "enter":
			// Handle form submissions
			if a.repoView.ShowFileForm() {
				name, content := a.repoView.GetFileFormData()
				if name != "" {
					fullPath := a.currentRepo.Path + "/" + name
					if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
						a.repoView.SetError("Failed to create file: " + err.Error())
					} else {
						a.repoView.HideFileForm()
						// Reload files
						a.repoView.SetRepo(a.currentRepo)
					}
				}
			} else if a.repoView.ShowCommitForm() {
				msg := a.repoView.GetCommitMessage()
				files := a.repoView.StagedFiles()
				if msg != "" {
					if err := a.repoView.GitRepo().CreateCommit(msg, files); err != nil {
						a.repoView.SetError("Failed to commit: " + err.Error())
					} else {
						a.repoView.HideCommitForm()
						a.repoView.ClearStaged()
						// Reload commits
						a.repoView.SetRepo(a.currentRepo)
					}
				}
			} else if a.repoView.ShowIssueForm() {
				title, body := a.repoView.GetIssueFormData()
				if title != "" {
					_, err := a.db.CreateIssue(a.currentRepo.ID, title, body)
					if err != nil {
						a.repoView.SetError("Failed to create issue: " + err.Error())
					} else {
						a.repoView.HideIssueForm()
						// Reload issues
						issues, _ := a.db.ListIssues(a.currentRepo.ID)
						a.repoView.SetIssues(issues)
					}
				}
			} else if a.repoView.ShowCommentForm() {
				text := a.repoView.GetCommentText()
				issue := a.repoView.GetSelectedIssue()
				if text != "" && issue != nil {
					_, err := a.db.AddIssueComment(issue.ID, text, a.currentUser.Username)
					if err != nil {
						a.repoView.SetError("Failed to add comment: " + err.Error())
					} else {
						a.repoView.HideCommentForm()
					}
				}
			} else if a.repoView.ShowPRForm() {
				title, body, source, target := a.repoView.GetPRFormData()
				if title != "" && source != "" && target != "" {
					_, err := a.db.CreatePullRequest(a.currentRepo.ID, title, body, source, target)
					if err != nil {
						a.repoView.SetError("Failed to create PR: " + err.Error())
					} else {
						a.repoView.HidePRForm()
						// Reload PRs
						prs, _ := a.db.ListPullRequests(a.currentRepo.ID)
						a.repoView.SetPRs(prs)
					}
				}
			} else if a.repoView.ShowBranchForm() {
				name := a.repoView.GetBranchName()
				if name != "" {
					if err := a.repoView.GitRepo().CreateBranch(name); err != nil {
						a.repoView.SetError("Failed to create branch: " + err.Error())
					} else {
						a.repoView.HideBranchForm()
						// Reload branches
						a.repoView.SetRepo(a.currentRepo)
					}
				}
			}
		case "x":
			if a.repoView.ActiveTab() == views.TabIssues && !a.repoView.ShowIssueForm() && !a.repoView.ShowCommentForm() {
				if issue := a.repoView.SelectedIssue(); issue != nil {
					if issue.Status == "open" {
						a.db.CloseIssue(issue.ID)
					} else {
						a.db.ReopenIssue(issue.ID)
					}
					issues, _ := a.db.ListIssues(a.currentRepo.ID)
					a.repoView.SetIssues(issues)
				}
			}
		}
	}
	return a, nil
}

func (a *App) View() string {
	switch a.state {
	case StateSplash:
		return a.splash.View()
	case StateLogin:
		return a.login.View()
	case StateDashboard:
		return a.dashboard.View()
	case StateRepo:
		return a.repoView.View()
	default:
		return styles.ErrorStyle.Render("Unknown state")
	}
}

func main() {
	app, err := NewApp()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing app: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(app, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running app: %v\n", err)
		os.Exit(1)
	}
}


