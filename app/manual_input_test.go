package app

import (
	"claude-squad/config"
	"claude-squad/session"
	"claude-squad/ui"
	"claude-squad/ui/overlay"
	"testing"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/require"
)

func TestManualInputSelectedProfileReplacesInputPolicy(t *testing.T) {
	for _, manual := range []bool{false, true} {
		t.Run(map[bool]string{false: "legacy", true: "manual"}[manual], func(t *testing.T) {
			s := spinner.New()
			program := `"/opt/OMH tools/omh" -p "team bot" --resume session-id`
			cfg := &config.Config{Profiles: []config.Profile{{Name: "selected", Program: program, ManualInput: manual}}}
			input := overlay.NewTextInputOverlayWithBranchPicker("Enter prompt", "", cfg.GetProfiles())
			input.FocusIndex = 2
			h := &home{
				state: statePrompt, appConfig: cfg, textInputOverlay: input,
				list: ui.NewList(&s, false), menu: ui.NewMenu(), errBox: ui.NewErrBox(),
				tabbedWindow: ui.NewTabbedWindow(ui.NewPreviewPane(), ui.NewDiffPane(), ui.NewTerminalPane()),
			}
			instance, err := session.NewInstance(session.InstanceOptions{Title: "task", Path: t.TempDir(), Program: "old", ManualInput: !manual})
			require.NoError(t, err)
			h.list.AddInstance(instance)
			h.newInstanceFinalizer = func() {}
			h.handleKeyPress(tea.KeyMsg{Type: tea.KeyEnter})
			require.Equal(t, program, instance.Program)
			require.Equal(t, manual, instance.ManualInput)
			require.Empty(t, instance.Prompt)
			require.Equal(t, stateDefault, h.state)
			// Do not execute the returned start command: no real agent or tmux is needed.
		})
	}
}

func TestManualInputProfileRejectsPromptBeforeStarting(t *testing.T) {
	s := spinner.New()
	cfg := &config.Config{Profiles: []config.Profile{{Name: "omh", Program: "omh -r", ManualInput: true}}}
	input := overlay.NewTextInputOverlayWithBranchPicker("Enter prompt", "keep this prompt", cfg.GetProfiles())
	input.FocusIndex = 2 // submit button, with a single profile
	h := &home{
		state: statePrompt, appConfig: cfg,
		list: ui.NewList(&s, false), menu: ui.NewMenu(), errBox: ui.NewErrBox(),
		tabbedWindow:     ui.NewTabbedWindow(ui.NewPreviewPane(), ui.NewDiffPane(), ui.NewTerminalPane()),
		textInputOverlay: input,
	}
	instance, err := session.NewInstance(session.InstanceOptions{Title: "task", Path: t.TempDir(), Program: "claude"})
	require.NoError(t, err)
	finalized := false
	h.list.AddInstance(instance)
	h.newInstanceFinalizer = func() { finalized = true }
	h.handleKeyPress(tea.KeyMsg{Type: tea.KeyEnter})
	require.False(t, finalized, "must reject before starting the worktree or terminal")
	require.Equal(t, statePrompt, h.state)
	require.Same(t, input, h.textInputOverlay)
	require.Equal(t, "keep this prompt", input.GetValue())
	require.Contains(t, h.errBox.String(), "attach")
}

func TestManualInputNewSessionKeepsProfileContract(t *testing.T) {
	for _, key := range []string{"n", "N"} {
		t.Run(key, func(t *testing.T) {
			s := spinner.New()
			program := `"/opt/OMH tools/omh" -p "team bot" --resume`
			h := &home{
				program:   program,
				appConfig: &config.Config{Profiles: []config.Profile{{Name: "omh", Program: program, ManualInput: true}}},
				list:      ui.NewList(&s, false), menu: ui.NewMenu(), keySent: true,
			}
			h.handleKeyPress(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
			require.Len(t, h.list.GetInstances(), 1)
			instance := h.list.GetInstances()[0]
			require.True(t, instance.ManualInput)
			require.Equal(t, program, instance.Program, "do not rewrite profile or native resume arguments")
		})
	}
}
