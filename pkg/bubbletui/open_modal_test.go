package bubbletui

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenModalEnterLoadsFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "script.sql")
	content := "SELECT 1;\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))

	modal := NewOpenModal(ModalTheme{})
	modal.input.SetValue(path)

	updated, cmd := modal.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.Nil(t, updated.err)
	require.NotNil(t, cmd)

	msg := cmd()
	done, ok := msg.(openDoneMsg)
	require.True(t, ok)
	assert.Equal(t, path, done.path)
	assert.Equal(t, content, done.content)
}

func TestOpenModalEnterKeepsReadError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "missing.sql")

	modal := NewOpenModal(ModalTheme{})
	modal.input.SetValue(path)

	updated, cmd := modal.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	assert.Nil(t, cmd)
	require.Error(t, updated.err)

	view := updated.View()
	assert.Contains(t, view, updated.err.Error())
	assert.NotContains(t, view, "opened")
}

func TestOpenModalDirectoryStaysOpen(t *testing.T) {
	dir := t.TempDir()

	modal := NewOpenModal(ModalTheme{})
	modal.input.SetValue(dir)

	updated, cmd := modal.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	assert.Nil(t, cmd)
	require.Error(t, updated.err)
	assert.Contains(t, updated.View(), "path is a directory")
}

func TestOpenModalEscCancels(t *testing.T) {
	modal := NewOpenModal(ModalTheme{})

	_, cmd := modal.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	require.NotNil(t, cmd)
	_, ok := cmd().(openCancelledMsg)
	assert.True(t, ok)
}

func TestOpenModalTabCompletesPath(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "script.sql"), []byte("SELECT 1;"), 0o644))

	modal := NewOpenModal(ModalTheme{})
	modal.input.SetValue(filepath.Join(dir, "scr"))

	updated, cmd := modal.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	assert.Nil(t, cmd)
	assert.Equal(t, filepath.Join(dir, "script.sql"), updated.input.Value())
}
