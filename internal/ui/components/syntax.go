package components

import (
	"fmt"

	"github.com/alecthomas/chroma"
	"github.com/alecthomas/chroma/formatters"
	"github.com/alecthomas/chroma/lexers"
	chromastyles "github.com/alecthomas/chroma/styles"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	uistyles "github.com/zed-base/zed-base/internal/ui/styles"
)

type CodeViewer struct {
	content   string
	filename  string
	viewport  viewport.Model
	width     int
	height    int
	highlighted string
}

func NewCodeViewer(width, height int) CodeViewer {
	vp := viewport.New(width, height-3)
	return CodeViewer{
		width:    width,
		height:   height,
		viewport: vp,
	}
}

func (cv *CodeViewer) SetContent(filename, content string) {
	cv.filename = filename
	cv.content = content
	cv.highlighted = cv.highlight(content, filename)
	cv.viewport.SetContent(cv.highlighted)
}

func (cv *CodeViewer) SetSize(width, height int) {
	cv.width = width
	cv.height = height
	cv.viewport.Width = width
	cv.viewport.Height = height - 3
	cv.viewport.SetContent(cv.highlighted)
}

func (cv *CodeViewer) highlight(content, filename string) string {
	lexer := lexers.Match(filename)
	if lexer == nil {
		lexer = lexers.Fallback
	}
	lexer = chroma.Coalesce(lexer)

	style := chromastyles.Get("github-dark")
	if style == nil {
		style = chromastyles.Fallback
	}

	formatter := formatters.Get("terminal256")
	if formatter == nil {
		return uistyles.MutedStyle.Render(content)
	}

	iterator, err := lexer.Tokenise(nil, content)
	if err != nil {
		return uistyles.NormalStyle.Render(content)
	}

	var result string
	for token := iterator(); token != chroma.EOF; token = iterator() {
		entry := style.Get(token.Type)
		var color string
		if entry.Colour.IsSet() {
			color = fmt.Sprintf("#%06x", entry.Colour)
		} else {
			color = ""
		}

		text := token.Value
		if color != "" {
			result += lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(text)
		} else {
			result += text
		}
	}

	return result
}

func (cv *CodeViewer) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	cv.viewport, cmd = cv.viewport.Update(msg)
	return cmd
}

func (cv *CodeViewer) View() string {
	header := uistyles.HeaderStyle.Render(fmt.Sprintf("📄 %s", cv.filename))
	if cv.filename == "" {
		header = uistyles.MutedStyle.Render("No file selected")
	}
	return header + "\n" + cv.viewport.View()
}

func (cv *CodeViewer) Content() string {
	return cv.content
}
