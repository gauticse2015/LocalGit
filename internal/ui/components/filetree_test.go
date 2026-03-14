package components

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/zed-base/zed-base/internal/models"
)

func TestFileTree_Init(t *testing.T) {
	ft := NewFileTree(80, 24)
	if ft.width != 80 || ft.height != 24 {
		t.Errorf("expected width=80, height=24, got width=%d, height=%d", ft.width, ft.height)
	}
}

func TestFileTree_SetFiles(t *testing.T) {
	ft := NewFileTree(80, 24)

	files := []models.FileNode{
		{Path: "file1.txt", Name: "file1.txt", IsDir: false},
		{Path: "dir1", Name: "dir1", IsDir: true},
	}

	ft.SetFiles(files)
	if len(ft.files) != 2 {
		t.Errorf("expected 2 files, got %d", len(ft.files))
	}
	if ft.selectedIdx != 0 {
		t.Error("expected selectedIdx reset to 0")
	}
}

func TestFileTree_Navigation(t *testing.T) {
	ft := NewFileTree(80, 24)
	files := []models.FileNode{
		{Path: "a.txt", Name: "a.txt", IsDir: false},
		{Path: "b.txt", Name: "b.txt", IsDir: false},
	}
	ft.SetFiles(files)

	ft.Update(tea.KeyMsg{Type: tea.KeyDown})
	if ft.cursor != 1 {
		t.Errorf("expected cursor 1 after down, got %d", ft.cursor)
	}

	ft.Update(tea.KeyMsg{Type: tea.KeyUp})
	if ft.cursor != 0 {
		t.Errorf("expected cursor 0 after up, got %d", ft.cursor)
	}

	// Can't go below 0
	ft.Update(tea.KeyMsg{Type: tea.KeyUp})
	if ft.cursor != 0 {
		t.Errorf("expected cursor 0 at top, got %d", ft.cursor)
	}
}

func TestFileTree_StageViaStagedMap(t *testing.T) {
	ft := NewFileTree(80, 24)
	files := []models.FileNode{
		{Path: "test.txt", Name: "test.txt", IsDir: false},
	}
	ft.SetFiles(files)

	// Initially not staged (staged map is empty)
	if len(ft.staged) != 0 {
		t.Error("expected staged map empty initially")
	}

	// Manually stage (simulating app behavior)
	ft.staged["test.txt"] = true
	if !ft.staged["test.txt"] {
		t.Error("expected file staged after setting")
	}
}

func TestFileTree_View(t *testing.T) {
	ft := NewFileTree(80, 24)
	files := []models.FileNode{
		{Path: "file.txt", Name: "file.txt", IsDir: false},
	}
	ft.SetFiles(files)

	out := ft.View()
	if len(out) == 0 {
		t.Error("expected non-empty View() output")
	}
}

func TestFileTree_EmptyFiles(t *testing.T) {
	ft := NewFileTree(80, 24)
	ft.SetFiles([]models.FileNode{})

	out := ft.View()
	if len(out) == 0 {
		t.Error("expected non-empty View() even for empty files")
	}
}

func TestFileTree_SetSize(t *testing.T) {
	ft := NewFileTree(40, 20)
	ft.SetSize(100, 30)

	if ft.width != 100 || ft.height != 30 {
		t.Errorf("expected width=100, height=30, got width=%d, height=%d", ft.width, ft.height)
	}
}

func TestFileTree_SelectedFile(t *testing.T) {
	ft := NewFileTree(80, 24)
	files := []models.FileNode{
		{Path: "a.txt", Name: "a.txt", IsDir: false},
		{Path: "b.txt", Name: "b.txt", IsDir: false},
	}
	ft.SetFiles(files)

	selected := ft.SelectedFile()
	if selected != "a.txt" {
		t.Errorf("expected selected 'a.txt', got %s", selected)
	}

	// SelectedFile uses selectedIdx (not cursor)
	ft.selectedIdx = 1
	selected = ft.SelectedFile()
	if selected != "b.txt" {
		t.Errorf("expected selected 'b.txt', got %s", selected)
	}
}
