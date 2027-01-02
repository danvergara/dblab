package bubbletui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// openCancelledMsg is sent when the user dismisses the open modal.
type openCancelledMsg struct{}

// openDoneMsg is sent after a SQL script has been read.
type openDoneMsg struct {
	path    string
	content string
}

// OpenModal asks for a filesystem path and loads that file into the editor.
// Escape cancels. Enter reads the file. Tab completes the path.
// A read error stays in the modal.
type OpenModal struct {
	input  textinput.Model
	err    error
	width  int
	height int
	theme  ModalTheme
}

// NewOpenModal returns a focused path prompt. The field starts at the
// current directory, or the home directory when that cannot be read.
func NewOpenModal(theme ModalTheme) OpenModal {
	ti := textinput.New()
	ti.Placeholder = "path/to/script.sql"
	ti.Prompt = "Path: "
	ti.CharLimit = 4096
	ti.SetWidth(48)
	ti.SetValue(defaultOpenDir())
	ti.Focus()

	return OpenModal{
		input: ti,
		theme: theme,
	}
}

// SetSize records the terminal size used to center the modal.
func (o *OpenModal) SetSize(width, height int) {
	o.width = width
	o.height = height
}

// Update handles the path prompt. Escape cancels, Tab completes, Enter reads
// the file, and any other key edits the path.
func (o OpenModal) Update(msg tea.Msg) (OpenModal, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			return o, func() tea.Msg { return openCancelledMsg{} }
		case "tab":
			completed := completePath(o.input.Value())
			o.input.SetValue(completed)
			o.err = nil
			return o, nil
		case "enter":
			path := strings.TrimSpace(o.input.Value())
			if path == "" {
				o.err = fmt.Errorf("a file path is required")
				return o, nil
			}
			content, err := readEditorFile(path)
			if err != nil {
				o.err = err
				return o, nil
			}
			expanded, err := expandHome(path)
			if err != nil {
				o.err = err
				return o, nil
			}
			return o, func() tea.Msg { return openDoneMsg{path: expanded, content: content} }
		}
	}

	var cmd tea.Cmd
	o.input, cmd = o.input.Update(msg)
	return o, cmd
}

// View renders the path prompt. A read error is shown in red and the modal stays open.
func (o OpenModal) View() string {
	title := lipgloss.NewStyle().Bold(true).Render("Open SQL script")
	hint := "tab complete  •  enter open  •  esc cancel"
	body := title + "\n\n" + o.input.View() + "\n\n" + hint
	if o.err != nil {
		errLine := errorStyle.Padding(0).Render(o.err.Error())
		body += "\n\n" + errLine
	}
	return setModalContent(body, o.width, o.height, o.theme.BorderFg)
}

func defaultOpenDir() string {
	dir, err := os.Getwd()
	if err != nil || dir == "" {
		home, homeErr := os.UserHomeDir()
		if homeErr != nil {
			return ""
		}
		return home + string(os.PathSeparator)
	}
	return dir + string(os.PathSeparator)
}

// readEditorFile reads a regular file. A directory is an error and the modal stays open.
func readEditorFile(path string) (string, error) {
	path, err := expandHome(path)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return "", fmt.Errorf("cannot open %q: path is a directory", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// completePath extends value to the longest shared prefix of matching names.
// A single directory match gains a trailing separator so the next tab looks inside it.
func completePath(value string) string {
	expanded, err := expandHome(value)
	if err != nil {
		return value
	}
	dir, base := filepath.Split(expanded)
	if dir == "" {
		dir = "."
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return value
	}
	var matches []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, base) {
			matches = append(matches, name)
		}
	}
	if len(matches) == 0 {
		return value
	}
	sort.Strings(matches)
	shared := matches[0]
	for _, name := range matches[1:] {
		shared = commonPrefix(shared, name)
	}
	completed := filepath.Join(dir, shared)
	if len(matches) == 1 {
		info, err := os.Stat(completed)
		if err == nil && info.IsDir() {
			completed += string(os.PathSeparator)
		}
	}
	if strings.HasPrefix(value, "~/") || strings.HasPrefix(value, `~\`) {
		home, err := os.UserHomeDir()
		if err == nil && strings.HasPrefix(completed, home) {
			rest := strings.TrimPrefix(completed, home)
			rest = strings.TrimPrefix(rest, string(os.PathSeparator))
			if rest == "" {
				return "~" + string(os.PathSeparator)
			}
			return "~" + string(os.PathSeparator) + rest
		}
	}
	return completed
}

func commonPrefix(a, b string) string {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	i := 0
	for i < n && a[i] == b[i] {
		i++
	}
	return a[:i]
}
