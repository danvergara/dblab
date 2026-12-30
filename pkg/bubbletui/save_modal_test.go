package bubbletui

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSaveModalEnterWritesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "script.sql")
	content := "SELECT 1;\n"

	modal := NewSaveModal(content, ModalTheme{})
	modal.input.SetValue(path)

	updated, cmd := modal.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.Nil(t, updated.err)
	require.NotNil(t, cmd)

	msg := cmd()
	done, ok := msg.(saveDoneMsg)
	require.True(t, ok)
	assert.Equal(t, path, done.path)

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, content, string(got))
}

func TestSaveModalEnterKeepsWriteError(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "not-a-dir")
	require.NoError(t, os.WriteFile(blocker, []byte("x"), 0o644))
	path := filepath.Join(blocker, "script.sql")

	modal := NewSaveModal("SELECT 1;", ModalTheme{})
	modal.input.SetValue(path)

	updated, cmd := modal.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	assert.Nil(t, cmd)
	require.Error(t, updated.err)

	view := updated.View()
	assert.Contains(t, view, updated.err.Error())
	assert.NotContains(t, view, "saved")
}

func TestSaveModalEscCancelsWithoutWriting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "script.sql")

	modal := NewSaveModal("SELECT 1;", ModalTheme{})
	modal.input.SetValue(path)

	_, cmd := modal.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	require.NotNil(t, cmd)
	_, ok := cmd().(saveCancelledMsg)
	assert.True(t, ok)

	_, err := os.Stat(path)
	assert.True(t, os.IsNotExist(err))
}

func TestSaveModalEmptyPathStaysOpen(t *testing.T) {
	modal := NewSaveModal("SELECT 1;", ModalTheme{})

	updated, cmd := modal.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	assert.Nil(t, cmd)
	require.Error(t, updated.err)
	assert.Contains(t, updated.View(), "a file path is required")
}
