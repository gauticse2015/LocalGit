package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zed-base/zed-base/internal/models"
	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	conn *sql.DB
}

func NewDB(dbPath string) (*DB, error) {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create db directory: %w", err)
		}
	}

	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db := &DB{conn: conn}
	if err := db.init(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	return db, nil
}

func (db *DB) init() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT UNIQUE NOT NULL,
			password TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS repositories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			path TEXT UNIQUE NOT NULL,
			remote_url TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS issues (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			repo_id INTEGER NOT NULL,
			title TEXT NOT NULL,
			body TEXT,
			status TEXT DEFAULT 'open',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (repo_id) REFERENCES repositories(id)
		)`,
		`CREATE TABLE IF NOT EXISTS issue_comments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			issue_id INTEGER NOT NULL,
			body TEXT NOT NULL,
			author TEXT DEFAULT 'user',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (issue_id) REFERENCES issues(id)
		)`,
		`CREATE TABLE IF NOT EXISTS pull_requests (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			repo_id INTEGER NOT NULL,
			title TEXT NOT NULL,
			body TEXT,
			source_branch TEXT NOT NULL,
			target_branch TEXT NOT NULL,
			status TEXT DEFAULT 'open',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (repo_id) REFERENCES repositories(id)
		)`,
	}

	for _, query := range queries {
		if _, err := db.conn.Exec(query); err != nil {
			return err
		}
	}

	return nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

// User operations
func (db *DB) CreateUser(username, password string) (*models.User, error) {
	result, err := db.conn.Exec(
		"INSERT INTO users (username, password) VALUES (?, ?)",
		username, password,
	)
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &models.User{
		ID:        int(id),
		Username:  username,
		CreatedAt: time.Now(),
	}, nil
}

func (db *DB) GetUserByUsername(username string) (*models.User, error) {
	var u models.User
	err := db.conn.QueryRow(
		"SELECT id, username, password, created_at FROM users WHERE username = ?",
		username,
	).Scan(&u.ID, &u.Username, &u.Password, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (db *DB) VerifyUser(username, password string) (*models.User, error) {
	u, err := db.GetUserByUsername(username)
	if err != nil {
		return nil, err
	}
	// Note: In a real app we'd use bcrypt, but here we use direct matching as per earlier implementation
	if strings.TrimSpace(u.Password) != strings.TrimSpace(password) {
		return nil, fmt.Errorf("invalid password")
	}
	return u, nil
}

// Repository operations
func (db *DB) CreateRepository(name, path, remoteURL string) (*models.Repository, error) {
	result, err := db.conn.Exec(
		"INSERT INTO repositories (name, path, remote_url) VALUES (?, ?, ?)",
		name, path, remoteURL,
	)
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &models.Repository{
		ID:        int(id),
		Name:      name,
		Path:      path,
		RemoteURL: remoteURL,
		CreatedAt: time.Now(),
	}, nil
}

func (db *DB) GetRepository(id int) (*models.Repository, error) {
	var r models.Repository
	err := db.conn.QueryRow(
		"SELECT id, name, path, remote_url, created_at FROM repositories WHERE id = ?",
		id,
	).Scan(&r.ID, &r.Name, &r.Path, &r.RemoteURL, &r.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (db *DB) GetRepositoryByPath(path string) (*models.Repository, error) {
	var r models.Repository
	err := db.conn.QueryRow(
		"SELECT id, name, path, remote_url, created_at FROM repositories WHERE path = ?",
		path,
	).Scan(&r.ID, &r.Name, &r.Path, &r.RemoteURL, &r.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (db *DB) ListRepositories() ([]models.Repository, error) {
	rows, err := db.conn.Query(
		"SELECT id, name, path, remote_url, created_at FROM repositories ORDER BY created_at DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var repos []models.Repository
	for rows.Next() {
		var r models.Repository
		if err := rows.Scan(&r.ID, &r.Name, &r.Path, &r.RemoteURL, &r.CreatedAt); err != nil {
			return nil, err
		}
		repos = append(repos, r)
	}
	return repos, nil
}

func (db *DB) DeleteRepository(id int) error {
	_, err := db.conn.Exec("DELETE FROM repositories WHERE id = ?", id)
	return err
}

// Issue operations
func (db *DB) CreateIssue(repoID int, title, body string) (*models.Issue, error) {
	result, err := db.conn.Exec(
		"INSERT INTO issues (repo_id, title, body, status) VALUES (?, ?, ?, 'open')",
		repoID, title, body,
	)
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	now := time.Now()
	return &models.Issue{
		ID:        int(id),
		RepoID:    repoID,
		Title:     title,
		Body:      body,
		Status:    "open",
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func (db *DB) GetIssue(id int) (*models.Issue, error) {
	var i models.Issue
	err := db.conn.QueryRow(
		"SELECT id, repo_id, title, body, status, created_at, updated_at FROM issues WHERE id = ?",
		id,
	).Scan(&i.ID, &i.RepoID, &i.Title, &i.Body, &i.Status, &i.CreatedAt, &i.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func (db *DB) ListIssues(repoID int) ([]models.Issue, error) {
	rows, err := db.conn.Query(
		"SELECT id, repo_id, title, body, status, created_at, updated_at FROM issues WHERE repo_id = ? ORDER BY created_at DESC",
		repoID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var issues []models.Issue
	for rows.Next() {
		var i models.Issue
		if err := rows.Scan(&i.ID, &i.RepoID, &i.Title, &i.Body, &i.Status, &i.CreatedAt, &i.UpdatedAt); err != nil {
			return nil, err
		}
		issues = append(issues, i)
	}
	return issues, nil
}

func (db *DB) CloseIssue(id int) error {
	_, err := db.conn.Exec(
		"UPDATE issues SET status = 'closed', updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		id,
	)
	return err
}

func (db *DB) ReopenIssue(id int) error {
	_, err := db.conn.Exec(
		"UPDATE issues SET status = 'open', updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		id,
	)
	return err
}

func (db *DB) DeleteIssue(id int) error {
	_, err := db.conn.Exec("DELETE FROM issues WHERE id = ?", id)
	return err
}

// Issue comment operations
func (db *DB) AddIssueComment(issueID int, body, author string) (*models.IssueComment, error) {
	result, err := db.conn.Exec(
		"INSERT INTO issue_comments (issue_id, body, author) VALUES (?, ?, ?)",
		issueID, body, author,
	)
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &models.IssueComment{
		ID:        int(id),
		IssueID:   issueID,
		Body:      body,
		Author:    author,
		CreatedAt: time.Now(),
	}, nil
}

func (db *DB) ListIssueComments(issueID int) ([]models.IssueComment, error) {
	rows, err := db.conn.Query(
		"SELECT id, issue_id, body, author, created_at FROM issue_comments WHERE issue_id = ? ORDER BY created_at ASC",
		issueID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []models.IssueComment
	for rows.Next() {
		var c models.IssueComment
		if err := rows.Scan(&c.ID, &c.IssueID, &c.Body, &c.Author, &c.CreatedAt); err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, nil
}

// Pull Request operations
func (db *DB) CreatePullRequest(repoID int, title, body, source, target string) (*models.PullRequest, error) {
	result, err := db.conn.Exec(
		"INSERT INTO pull_requests (repo_id, title, body, source_branch, target_branch, status) VALUES (?, ?, ?, ?, ?, 'open')",
		repoID, title, body, source, target,
	)
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	now := time.Now()
	return &models.PullRequest{
		ID:        int(id),
		RepoID:    repoID,
		Title:     title,
		Body:      body,
		Source:    source,
		Target:    target,
		Status:    "open",
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func (db *DB) ListPullRequests(repoID int) ([]models.PullRequest, error) {
	rows, err := db.conn.Query(
		"SELECT id, repo_id, title, body, source_branch, target_branch, status, created_at, updated_at FROM pull_requests WHERE repo_id = ? ORDER BY created_at DESC",
		repoID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prs []models.PullRequest
	for rows.Next() {
		var pr models.PullRequest
		if err := rows.Scan(&pr.ID, &pr.RepoID, &pr.Title, &pr.Body, &pr.Source, &pr.Target, &pr.Status, &pr.CreatedAt, &pr.UpdatedAt); err != nil {
			return nil, err
		}
		prs = append(prs, pr)
	}
	return prs, nil
}

func (db *DB) ClosePullRequest(id int) error {
	_, err := db.conn.Exec(
		"UPDATE pull_requests SET status = 'closed', updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		id,
	)
	return err
}

func (db *DB) MergePullRequest(id int) error {
	_, err := db.conn.Exec(
		"UPDATE pull_requests SET status = 'merged', updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		id,
	)
	return err
}
