# Zed-Base

A lightweight, GitHub-like TUI (Terminal User Interface) application for managing local Git repositories. Built with Go, Bubble Tea, Lip Gloss, Bubbles, SQLite, and go-git.

![TUI Application](https://img.shields.io/badge/TUI-Go%20%2B%20Bubble%20Tea-blue)
![License](https://img.shields.io/badge/license-MIT-green)

## Features

- 🔐 **Login/Splash Screen** - Simple authentication with user creation
- 📚 **Dashboard** - View and manage all your local repositories
- ➕ **Create Repositories** - Initialize new git repositories with a guided form
- 📁 **Files Tab** - Tree view of repository files with basic syntax highlighting
- 📝 **Commits Tab** - View git log with author, date, and message
- 🐛 **Issues Tab** - GitHub-style issues with:
  - Create new issues
  - Close/reopen existing issues
  - Add comments to issues
- 🌿 **Branches Tab** - View and checkout branches
- 🔀 **PR Tab** - Pull request management (local simulation)

## Tech Stack

- **Language**: Go 1.21+
- **TUI Framework**: [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- **Styling**: [Lip Gloss](https://github.com/charmbracelet/lipgloss)
- **Components**: [Bubbles](https://github.com/charmbracelet/bubbles)
- **Database**: [SQLite](https://github.com/mattn/go-sqlite3)
- **Git Operations**: [go-git](https://github.com/go-git/go-git) with exec fallback
- **Syntax Highlighting**: [Chroma](https://github.com/alecthomas/chroma)

## Installation

### Prerequisites

- Go 1.21 or higher
- Git (optional, for exec fallback operations)

### Build from Source

1. Clone the repository:
```bash
git clone https://github.com/zed-base/zed-base.git
cd zed-base
```

2. Install dependencies:
```bash
go mod download
```

3. Build the application:
```bash
go build -o zed-base ./cmd/zed-base
```

4. (Optional) Install globally:
```bash
go install ./cmd/zed-base
```

## Usage

### Running the Application

```bash
# Option 1: Run directly (auto-rebuilds, best for dev)
go run ./cmd/zed-base/main.go

# Option 2: Build binary first (fastest startup)
go build -o zed-base ./cmd/zed-base
./zed-base
```

> ⚠️ **Important:** Go compiles to a binary. After editing `.go` files, changes only appear if you rebuild with `go build` or `go run`.

### Running Tests

```bash
# Note: Tests may fail in Go 1.26.1 due to runtime conflict
# Works on Go 1.21-1.25:
go test ./internal/...
```

### Navigation

#### Login Screen (NEW: Toggle modes with L/R or 'r')
- `[L] Login Mode / (R) Register Mode` shown at top
- `r` or `Tab` to toggle Login ↔ Register
- Validation: username 3-20 chars, password needs upper+lower+digit
- **Cannot login with random credentials** - must register first!

#### Splash Screen
- `Enter` - Continue to login
- `q` - Quit

#### Login Screen
- `Tab` - Navigate between fields
- `Enter` - Submit/advance
- Type to enter username/password
- `q` - Quit

#### Dashboard
- `↑/↓` or `j/k` - Navigate repositories
- `Enter` - Open selected repository
- `n` or `a` - Add new repository
- `d` - Delete selected repository
- `q` - Quit

#### Repository View (All Tabs)
- `Tab` or `Shift+Tab` - Switch between tabs
- `1-5` - Direct tab navigation (Files, Commits, Issues, Branches, PR)
- `Esc` or `back` - Go back to dashboard
- `q` - Quit

#### Files Tab
- `↑/↓` or `j/k` - Navigate files
- `Enter` or `Space` - Select file (view content) / Toggle directory
- `PgUp`/`PgDown` - Scroll by pages

#### Commits Tab
- `↑/↓` or `j/k` - Navigate commits
- `PgUp`/`PgDown` - Scroll by pages

#### Issues Tab
- `↑/↓` or `j/k` - Navigate issues
- `n` - Create new issue
- `c` - Add comment to selected issue
- `x` - Close/reopen selected issue
- In forms: `Tab` to navigate, `Enter` to submit, `Esc` to cancel

#### Branches Tab
- `↑/↓` or `j/k` - Navigate branches
- `Enter` - Checkout selected branch
- `n` - Create new branch

#### PR Tab
- `↑/↓` or `j/k` - Navigate pull requests
- `n` - Create new pull request

## Data Storage

- **Database**: SQLite database stored at `~/.zed-base/zed-base.db`
- **Repositories**: Local paths stored in database, actual git repos on disk
- **User Data**: Local user credentials (plain text for demo purposes)

## Project Structure

```
zed-base/
├── cmd/
│   └── zed-base/
│       └── main.go          # Application entry point
├── internal/
│   ├── db/
│   │   └── db.go            # SQLite database layer
│   ├── git/
│   │   └── git.go           # Git operations (go-git + exec fallback)
│   ├── models/
│   │   └── models.go        # Data models
│   └── ui/
│       ├── components/
│       │   ├── filetree.go  # File tree component
│       │   ├── list.go      # Generic list component
│       │   └── syntax.go    # Code viewer with syntax highlighting
│       ├── styles/
│       │   └── styles.go    # Lip Gloss styles
│       └── views/
│           ├── splash.go    # Splash & login views
│           ├── dashboard.go # Repository dashboard
│           └── repo.go      # Repository view with tabs
├── go.mod
└── README.md
```

## Keyboard Shortcuts Summary

| Key | Action |
|-----|--------|
| `↑/↓` or `j/k` | Navigate lists |
| `Tab` | Switch tabs / form fields |
| `Shift+Tab` | Previous tab / field |
| `Enter` | Select / Submit form |
| `Esc` | Go back / Cancel form |
| `q` | Quit |
| `1-5` | Direct tab access |
| `n` / `a` | New (repo, issue, branch, PR) |
| `d` | Delete |
| `x` | Close/reopen (issues) |
| `c` | Comment (issues) |
| `PgUp`/`PgDown` | Scroll by pages |

## Known Limitations

- Issues, PRs, and comments are stored locally in SQLite, not synced to remote
- Syntax highlighting is basic (uses Chroma's terminal256 formatter)
- File tree is flat (no nested hierarchy display, though data supports it)
- Authentication is local-only (demo purposes)
- No remote repository sync

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- [Charmbracelet](https://charmbracelet.io/) - For the amazing TUI libraries
- [go-git](https://github.com/go-git/go-git) - Pure Go git implementation
- [Chroma](https://github.com/alecthomas/chroma) - Syntax highlighting library
