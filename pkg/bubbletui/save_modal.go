package bubbletui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// saveCancelledMsg is sent when the user dismisses the save modal.
type saveCancelledMsg struct{}

// saveDoneMsg is sent after the editor content has been written.
type saveDoneMsg struct {
	path string
}

// SaveModal asks for a filesystem path and writes the editor content there.
// Escape cancels. Enter saves. A write error stays in the modal.
type SaveModal struct {
	input   textinput.Model
	content string
	err     error
	width   int
	height  int
	theme   ModalTheme
}

// NewSaveModal returns a focused path prompt for content.
func NewSaveModal(content string, theme ModalTheme) SaveModal {
	ti := textinput.New()
	ti.Placeholder = "path/to/script.sql"
	ti.Prompt = "Path: "
	ti.CharLimit = 4096
	ti.SetWidth(48)
	ti.Focus()

	return SaveModal{
		input:   ti,
		content: content,
		theme:   theme,
	}
}

// SetSize records the terminal size used to center the modal.
func (s *SaveModal) SetSize(width, height int) {
	s.width = width
	s.height = height
}

// Update handles the path prompt. Escape cancels, Enter writes the file,
// and any other key edits the path.
func (s SaveModal) Update(msg tea.Msg) (SaveModal, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			return s, func() tea.Msg { return saveCancelledMsg{} }
		case "enter":
			path := strings.TrimSpace(s.input.Value())
			if path == "" {
				s.err = fmt.Errorf("a file path is required")
				return s, nil
			}
			if err := writeEditorFile(path, s.content); err != nil {
				s.err = err
				return s, nil
			}
			return s, func() tea.Msg { return saveDoneMsg{path: path} }
		}
	}

	var cmd tea.Cmd
	s.input, cmd = s.input.Update(msg)
	return s, cmd
}

// View renders the path prompt. A write error is shown in red and the modal stays open.
func (s SaveModal) View() string {
	title := lipgloss.NewStyle().Bold(true).Render("Save editor content")
	hint := "enter save  •  esc cancel"
	body := title + "\n\n" + s.input.View() + "\n\n" + hint
	if s.err != nil {
		errLine := errorStyle.Padding(0).Render(s.err.Error())
		body += "\n\n" + errLine
	}
	return setModalContent(body, s.width, s.height, s.theme.BorderFg)
}

// writeEditorFile creates parent directories and writes content to path.
func writeEditorFile(path, content string) error {
	path = expandHome(path)
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func expandHome(path string) string {
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		if path == "~" {
			return home
		}
		return filepath.Join(home, path[2:])
	}
	return path
}
