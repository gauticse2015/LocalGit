package git

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/zed-base/zed-base/internal/models"
)

type GitRepo struct {
	path string
	repo *git.Repository
}

func OpenRepository(path string) (*GitRepo, error) {
	repo, err := git.PlainOpen(path)
	if err != nil {
		return nil, err
	}
	return &GitRepo{path: path, repo: repo}, nil
}

func InitRepository(path string) (*GitRepo, error) {
	if err := os.MkdirAll(path, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}
	repo, err := git.PlainInit(path, false)
	if err != nil {
		return nil, fmt.Errorf("failed to init git repo: %w", err)
	}
	return &GitRepo{path: path, repo: repo}, nil
}

func (g *GitRepo) Path() string {
	return g.path
}

// File operations
func (g *GitRepo) GetFileTree() ([]models.FileNode, error) {
	var nodes []models.FileNode

	err := filepath.Walk(g.path, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		// Skip .git directory
		if info.IsDir() && info.Name() == ".git" {
			return filepath.SkipDir
		}

		relPath, _ := filepath.Rel(g.path, path)
		if relPath == "." {
			return nil
		}

		// Build tree structure - simplified for now
		node := models.FileNode{
			Name:  info.Name(),
			Path:  relPath,
			IsDir: info.IsDir(),
		}
		nodes = append(nodes, node)
		return nil
	})

	if err != nil {
		return nil, err
	}

	// Sort: directories first, then files
	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].IsDir != nodes[j].IsDir {
			return nodes[i].IsDir
		}
		return nodes[i].Name < nodes[j].Name
	})

	return nodes, nil
}

func (g *GitRepo) GetFileContent(path string) (string, error) {
	fullPath := filepath.Join(g.path, path)
	content, err := os.ReadFile(fullPath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

// Commit operations
func (g *GitRepo) GetCommits(limit int) ([]models.Commit, error) {
	commits := []models.Commit{}

	ref, err := g.repo.Head()
	if err != nil {
		// No commits yet
		return commits, nil
	}

	commitIter, err := g.repo.Log(&git.LogOptions{From: ref.Hash()})
	if err != nil {
		// Fallback to exec
		return g.getCommitsExec(limit)
	}

	count := 0
	err = commitIter.ForEach(func(c *object.Commit) error {
		if count >= limit {
			return fmt.Errorf("limit reached")
		}
		commits = append(commits, models.Commit{
			Hash:      c.Hash.String(),
			ShortHash: c.Hash.String()[:7],
			Author:    c.Author.Name,
			Email:     c.Author.Email,
			Message:   strings.TrimSpace(c.Message),
			Date:      c.Author.When,
		})
		count++
		return nil
	})

	if err != nil && err.Error() != "limit reached" {
		return commits, nil
	}

	return commits, nil
}

func (g *GitRepo) getCommitsExec(limit int) ([]models.Commit, error) {
	cmd := exec.Command("git", "-C", g.path, "log", "--oneline", "-n", fmt.Sprintf("%d", limit), "--format=%H|%an|%ae|%ad|%s", "--date=iso")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	var commits []models.Commit
	for _, line := range strings.Split(out.String(), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 5)
		if len(parts) >= 5 {
			date, _ := time.Parse("2006-01-02 15:04:05 -0700", parts[3])
			commits = append(commits, models.Commit{
				Hash:      parts[0],
				ShortHash: parts[0][:7],
				Author:    parts[1],
				Email:     parts[2],
				Message:   parts[4],
				Date:      date,
			})
		}
	}
	return commits, nil
}

func (g *GitRepo) CreateCommit(message string, files []string) error {
	worktree, err := g.repo.Worktree()
	if err != nil {
		return g.createCommitExec(message, files)
	}

	if len(files) == 0 {
		// If no files specified, add all (existing behavior fallback)
		_, err = worktree.Add(".")
	} else {
		for _, f := range files {
			_, err = worktree.Add(f)
			if err != nil {
				return err
			}
		}
	}

	if err != nil {
		return g.createCommitExec(message, files)
	}

	_, err = worktree.Commit(message, &git.CommitOptions{
		Author: &object.Signature{
			Name:  "zed-base",
			Email: "zed-base@localhost",
			When:  time.Now(),
		},
	})
	if err != nil {
		return g.createCommitExec(message, files)
	}
	return nil
}

func (g *GitRepo) createCommitExec(message string, files []string) error {
	if len(files) == 0 {
		cmd := exec.Command("git", "-C", g.path, "add", ".")
		if err := cmd.Run(); err != nil {
			return err
		}
	} else {
		for _, f := range files {
			cmd := exec.Command("git", "-C", g.path, "add", f)
			if err := cmd.Run(); err != nil {
				return err
			}
		}
	}
	cmd := exec.Command("git", "-C", g.path, "commit", "-m", message)
	return cmd.Run()
}

// Branch operations
func (g *GitRepo) GetBranches() ([]models.Branch, error) {
	branches := []models.Branch{}

	branchIter, err := g.repo.Branches()
	if err != nil {
		return g.getBranchesExec()
	}

	currentRef, _ := g.repo.Head()

	err = branchIter.ForEach(func(ref *plumbing.Reference) error {
		name := ref.Name().Short()
		isCurrent := currentRef != nil && ref.Hash() == currentRef.Hash() && !ref.Name().IsRemote()
		branches = append(branches, models.Branch{
			Name:      name,
			IsCurrent: isCurrent,
			IsRemote:  ref.Name().IsRemote(),
		})
		return nil
	})

	if err != nil {
		return g.getBranchesExec()
	}

	return branches, nil
}

func (g *GitRepo) getBranchesExec() ([]models.Branch, error) {
	cmd := exec.Command("git", "-C", g.path, "branch", "-a")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	currentBranch := g.getCurrentBranchExec()

	var branches []models.Branch
	for _, line := range strings.Split(out.String(), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		isCurrent := strings.HasPrefix(line, "*")
		name := strings.TrimPrefix(line, "*")
		name = strings.TrimSpace(name)
		isRemote := strings.HasPrefix(name, "remotes/")
		if isRemote {
			name = strings.TrimPrefix(name, "remotes/")
		}
		branches = append(branches, models.Branch{
			Name:      name,
			IsCurrent: isCurrent || name == currentBranch,
			IsRemote:  isRemote,
		})
	}
	return branches, nil
}

func (g *GitRepo) getCurrentBranchExec() string {
	cmd := exec.Command("git", "-C", g.path, "rev-parse", "--abbrev-ref", "HEAD")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return ""
	}
	return strings.TrimSpace(out.String())
}

func (g *GitRepo) CreateBranch(name string) error {
	cmd := exec.Command("git", "-C", g.path, "branch", name)
	return cmd.Run()
}

func (g *GitRepo) CheckoutBranch(name string) error {
	worktree, err := g.repo.Worktree()
	if err != nil {
		cmd := exec.Command("git", "-C", g.path, "checkout", name)
		return cmd.Run()
	}
	return worktree.Checkout(&git.CheckoutOptions{Branch: plumbing.NewBranchReferenceName(name)})
}

// Status and diff
func (g *GitRepo) GetStatus() (string, error) {
	worktree, err := g.repo.Worktree()
	if err != nil {
		return g.getStatusExec()
	}

	status, err := worktree.Status()
	if err != nil {
		return g.getStatusExec()
	}

	if status.IsClean() {
		return "Working directory clean", nil
	}

	var sb strings.Builder
	for path, fileStatus := range status {
		switch fileStatus.Staging {
		case git.Modified:
			sb.WriteString(fmt.Sprintf("M  %s\n", path))
		case git.Added:
			sb.WriteString(fmt.Sprintf("A  %s\n", path))
		case git.Deleted:
			sb.WriteString(fmt.Sprintf("D  %s\n", path))
		default:
			switch fileStatus.Worktree {
			case git.Modified:
				sb.WriteString(fmt.Sprintf(" M %s\n", path))
			case git.Deleted:
				sb.WriteString(fmt.Sprintf(" D %s\n", path))
			case git.Untracked:
				sb.WriteString(fmt.Sprintf("?? %s\n", path))
			}
		}
	}
	return sb.String(), nil
}

func (g *GitRepo) getStatusExec() (string, error) {
	cmd := exec.Command("git", "-C", g.path, "status", "--short")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", err
	}
	if out.Len() == 0 {
		return "Working directory clean", nil
	}
	return out.String(), nil
}

// Clone repository
func CloneRepository(url, path string) error {
	_, err := git.PlainClone(path, false, &git.CloneOptions{
		URL:      url,
		Progress: os.Stdout,
	})
	if err != nil {
		// Fallback to exec
		cmd := exec.Command("git", "clone", url, path)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}
	return nil
}

// IsGitRepo checks if path is a git repository
func IsGitRepo(path string) bool {
	_, err := git.PlainOpen(path)
	return err == nil
}
