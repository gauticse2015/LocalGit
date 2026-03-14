package components

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/zed-base/zed-base/internal/models"
	"github.com/zed-base/zed-base/internal/ui/styles"
)

type FileTree struct {
	files        []models.FileNode
	selectedIdx  int
	cursor       int
	width        int
	height       int
	viewport     viewport.Model
	selectedFile string
	expanded     map[string]bool
	staged       map[string]bool
}

func NewFileTree(width, height int) FileTree {
	vp := viewport.New(width, height-3)
	return FileTree{
		width:    width,
		height:   height,
		viewport: vp,
		expanded: make(map[string]bool),
		staged:   make(map[string]bool),
	}
}

func (ft *FileTree) SetFiles(files []models.FileNode) {
	ft.files = files
	ft.selectedIdx = 0
	ft.cursor = 0
	ft.expanded = make(map[string]bool)
	ft.staged = make(map[string]bool)
	ft.updateViewport()
}

func (ft *FileTree) SetSize(width, height int) {
	ft.width = width
	ft.height = height
	ft.viewport.Width = width
	ft.viewport.Height = height - 3
	ft.updateViewport()
}

func (ft *FileTree) SelectedFile() string {
	if ft.selectedIdx < len(ft.files) {
		return ft.files[ft.selectedIdx].Path
	}
	return ""
}

func (ft *FileTree) updateViewport() {
	ft.viewport.SetContent(ft.renderTree())
}

func (ft *FileTree) renderTree() string {
	if len(ft.files) == 0 {
		return styles.MutedStyle.Render("No files found")
	}

	var sb strings.Builder
	for i, file := range ft.files {
		prefix := "  "
		if i == ft.cursor {
			prefix = styles.SelectedStyle.Render("▶ ")
		} else if i == ft.selectedIdx {
			prefix = "● "
		}

		icon := "📄"
		if file.IsDir {
			if ft.expanded[file.Path] {
				icon = "📂"
			} else {
				icon = "📁"
			}
		}

		name := file.Name
		if i == ft.cursor {
			name = styles.SelectedStyle.Render(name)
		} else if i == ft.selectedIdx {
			name = styles.HighlightStyle.Render(name)
		}

		line := prefix + icon + " " + name
		if ft.staged[file.Path] {
			line += styles.SuccessStyle.Render(" [staged]")
		}
		sb.WriteString(line + "\n")
	}
	return sb.String()
}

func (ft *FileTree) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if ft.cursor > 0 {
				ft.cursor--
				ft.updateViewport()
			}
		case "down", "j":
			if ft.cursor < len(ft.files)-1 {
				ft.cursor++
				ft.updateViewport()
			}
		case "s":
			// Toggle staged status
			if ft.cursor < len(ft.files) {
				file := ft.files[ft.cursor]
				if !file.IsDir {
					ft.staged[file.Path] = !ft.staged[file.Path]
					ft.updateViewport()
				}
			}
		case "enter", " ":
			if ft.cursor < len(ft.files) {
				file := ft.files[ft.cursor]
				if file.IsDir {
					ft.expanded[file.Path] = !ft.expanded[file.Path]
					ft.updateViewport()
				} else {
					ft.selectedIdx = ft.cursor
					ft.selectedFile = file.Path
					ft.updateViewport()
				}
			}
		case "pgup":
			ft.cursor -= 10
			if ft.cursor < 0 {
				ft.cursor = 0
			}
			ft.updateViewport()
		case "pgdown":
			ft.cursor += 10
			if ft.cursor >= len(ft.files) {
				ft.cursor = len(ft.files) - 1
			}
			ft.updateViewport()
		}
	}
	ft.viewport, cmd = ft.viewport.Update(msg)
	return cmd
}

func (ft *FileTree) View() string {
	return ft.viewport.View()
}

func (ft *FileTree) SetSelected(path string) {
	for i, f := range ft.files {
		if f.Path == path {
			ft.selectedIdx = i
			ft.cursor = i
			ft.updateViewport()
			break
		}
	}
}

func (ft *FileTree) StagedFiles() []string {
	var files []string
	for path, isStaged := range ft.staged {
		if isStaged {
			files = append(files, path)
		}
	}
	return files
}

func (ft *FileTree) ClearStaged() {
	ft.staged = make(map[string]bool)
	ft.updateViewport()
}

// BuildFileTree builds a hierarchical file tree from flat list
func BuildFileTree(files []models.FileNode) []models.FileNode {
	// Sort: directories first, then by name
	sort.Slice(files, func(i, j int) bool {
		if files[i].IsDir != files[j].IsDir {
			return files[i].IsDir
		}
		return files[i].Name < files[j].Name
	})

	// Build tree structure
	var result []models.FileNode
	dirMap := make(map[string]*models.FileNode)

	for _, f := range files {
		parts := strings.Split(f.Path, string(filepath.Separator))
		if len(parts) == 1 {
			result = append(result, f)
			if f.IsDir {
				node := f
				dirMap[f.Path] = &node
			}
		} else {
			// Find parent directory
			parentPath := strings.Join(parts[:len(parts)-1], string(filepath.Separator))
			if parent, ok := dirMap[parentPath]; ok {
				parent.Children = append(parent.Children, f)
			} else {
				result = append(result, f)
			}
		}
	}

	return result
}
