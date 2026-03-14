package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDB_UserOperations(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "zed-base-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test.db")
	db, err := NewDB(dbPath)
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer db.Close()

	// Test user creation
	user, err := db.CreateUser("testuser", "Password123")
	if err != nil {
		t.Errorf("failed to create user: %v", err)
	}
	if user.Username != "testuser" {
		t.Errorf("expected username testuser, got %s", user.Username)
	}

	// Test get user
	user2, err := db.GetUserByUsername("testuser")
	if err != nil {
		t.Errorf("failed to get user: %v", err)
	}
	if user2.ID != user.ID {
		t.Errorf("expected ID %d, got %d", user.ID, user2.ID)
	}

	// Test verify user
	verifiedUser, err := db.VerifyUser("testuser", "Password123")
	if err != nil {
		t.Errorf("failed to verify user: %v", err)
	}
	if verifiedUser.ID != user.ID {
		t.Errorf("expected ID %d, got %d", user.ID, verifiedUser.ID)
	}

	// Test verify user invalid password
	_, err = db.VerifyUser("testuser", "wrong")
	if err == nil {
		t.Error("expected error for invalid password, got nil")
	}

	// Test verify user unknown username
	_, err = db.VerifyUser("nonexistent", "Password123")
	if err == nil {
		t.Error("expected error for unknown user, got nil")
	}
}

func TestDB_RepositoryOperations(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "zed-base-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test.db")
	db, err := NewDB(dbPath)
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer db.Close()

	// Create repo
	repo, err := db.CreateRepository("test-repo", "/path/to/repo", "https://github.com/test/repo.git")
	if err != nil {
		t.Fatalf("failed to create repo: %v", err)
	}
	if repo.Name != "test-repo" {
		t.Errorf("expected name test-repo, got %s", repo.Name)
	}

	// Get by ID
	repo2, err := db.GetRepository(repo.ID)
	if err != nil {
		t.Fatalf("failed to get repo: %v", err)
	}
	if repo2.Path != "/path/to/repo" {
		t.Errorf("expected path /path/to/repo, got %s", repo2.Path)
	}

	// Get by path
	repo3, err := db.GetRepositoryByPath("/path/to/repo")
	if err != nil {
		t.Fatalf("failed to get repo by path: %v", err)
	}
	if repo3.ID != repo.ID {
		t.Errorf("expected ID %d, got %d", repo.ID, repo3.ID)
	}

	// List repos
	repos, err := db.ListRepositories()
	if err != nil {
		t.Fatalf("failed to list repos: %v", err)
	}
	if len(repos) != 1 {
		t.Errorf("expected 1 repo, got %d", len(repos))
	}

	// Delete repo
	err = db.DeleteRepository(repo.ID)
	if err != nil {
		t.Fatalf("failed to delete repo: %v", err)
	}
	repos, _ = db.ListRepositories()
	if len(repos) != 0 {
		t.Errorf("expected 0 repos after delete, got %d", len(repos))
	}
}

func TestDB_IssueOperations(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "zed-base-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test.db")
	db, err := NewDB(dbPath)
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer db.Close()

	// Create repo first
	repo, _ := db.CreateRepository("test-repo", "/tmp/test", "")

	// Create issue
	issue, err := db.CreateIssue(repo.ID, "Bug report", "Description here")
	if err != nil {
		t.Fatalf("failed to create issue: %v", err)
	}
	if issue.Status != "open" {
		t.Errorf("expected status open, got %s", issue.Status)
	}

	// List issues
	issues, err := db.ListIssues(repo.ID)
	if err != nil {
		t.Fatalf("failed to list issues: %v", err)
	}
	if len(issues) != 1 {
		t.Errorf("expected 1 issue, got %d", len(issues))
	}

	// Close issue
	err = db.CloseIssue(issue.ID)
	if err != nil {
		t.Fatalf("failed to close issue: %v", err)
	}
	issue, _ = db.GetIssue(issue.ID)
	if issue.Status != "closed" {
		t.Errorf("expected status closed, got %s", issue.Status)
	}

	// Reopen issue
	err = db.ReopenIssue(issue.ID)
	if err != nil {
		t.Fatalf("failed to reopen issue: %v", err)
	}
	issue, _ = db.GetIssue(issue.ID)
	if issue.Status != "open" {
		t.Errorf("expected status open after reopen, got %s", issue.Status)
	}

	// Delete issue
	err = db.DeleteIssue(issue.ID)
	if err != nil {
		t.Fatalf("failed to delete issue: %v", err)
	}
}

func TestDB_IssueCommentOperations(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "zed-base-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test.db")
	db, err := NewDB(dbPath)
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer db.Close()

	repo, _ := db.CreateRepository("test-repo", "/tmp/test", "")
	issue, _ := db.CreateIssue(repo.ID, "Test issue", "")

	// Add comment
	comment, err := db.AddIssueComment(issue.ID, "First comment", "author1")
	if err != nil {
		t.Fatalf("failed to add comment: %v", err)
	}
	if comment.Author != "author1" {
		t.Errorf("expected author author1, got %s", comment.Author)
	}

	// Add another comment
	db.AddIssueComment(issue.ID, "Second comment", "author2")

	// List comments
	comments, err := db.ListIssueComments(issue.ID)
	if err != nil {
		t.Fatalf("failed to list comments: %v", err)
	}
	if len(comments) != 2 {
		t.Errorf("expected 2 comments, got %d", len(comments))
	}
}

func TestDB_PullRequestOperations(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "zed-base-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test.db")
	db, err := NewDB(dbPath)
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer db.Close()

	repo, _ := db.CreateRepository("test-repo", "/tmp/test", "")

	// Create PR
	pr, err := db.CreatePullRequest(repo.ID, "New feature", "PR description", "feature-branch", "main")
	if err != nil {
		t.Fatalf("failed to create PR: %v", err)
	}
	if pr.Status != "open" {
		t.Errorf("expected status open, got %s", pr.Status)
	}

	// List PRs
	prs, err := db.ListPullRequests(repo.ID)
	if err != nil {
		t.Fatalf("failed to list PRs: %v", err)
	}
	if len(prs) != 1 {
		t.Errorf("expected 1 PR, got %d", len(prs))
	}

	// Close PR
	err = db.ClosePullRequest(pr.ID)
	if err != nil {
		t.Fatalf("failed to close PR: %v", err)
	}
	prs, _ = db.ListPullRequests(repo.ID)
	if prs[0].Status != "closed" {
		t.Errorf("expected status closed, got %s", prs[0].Status)
	}

	// Merge PR
	err = db.MergePullRequest(pr.ID)
	if err != nil {
		t.Fatalf("failed to merge PR: %v", err)
	}
	prs, _ = db.ListPullRequests(repo.ID)
	if prs[0].Status != "merged" {
		t.Errorf("expected status merged, got %s", prs[0].Status)
	}
}
