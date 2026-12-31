package app

import (
	"claude-squad/config"
	"claude-squad/ui"
	"testing"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/require"
)

func TestCancelNewNameClearsPromptFlow(t *testing.T) {
	for _, cancel := range []tea.KeyType{tea.KeyEsc, tea.KeyCtrlC} {
		t.Run(tea.KeyMsg{Type: cancel}.String(), func(t *testing.T) {
			s := spinner.New()
			h := &home{
				program: "claude", appConfig: &config.Config{},
				list: ui.NewList(&s, false), menu: ui.NewMenu(),
				tabbedWindow: ui.NewTabbedWindow(ui.NewPreviewPane(), ui.NewDiffPane(), ui.NewTerminalPane()),
			}
			press := func(msg tea.KeyMsg) {
				h.keySent = true
				h.handleKeyPress(msg)
			}
			for attempt := 0; attempt < 2; attempt++ {
				press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("N")})
				require.True(t, h.promptAfterName)
				press(tea.KeyMsg{Type: cancel})
				require.Equal(t, stateDefault, h.state)
				require.Zero(t, h.list.NumInstances())
				require.False(t, h.promptAfterName, "cancel must clear the deferred prompt flow")
			}
			press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})
			press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("next-task")})
			press(tea.KeyMsg{Type: tea.KeyEnter})
			require.Equal(t, stateDefault, h.state, "n must not inherit a canceled N flow")
			require.Nil(t, h.textInputOverlay)
			require.Equal(t, "next-task", h.list.GetSelectedInstance().Title)
			// Returned start commands are deliberately not executed.
		})
	}
}
