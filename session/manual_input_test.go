package session

import (
	"claude-squad/cmd/cmd_test"
	"claude-squad/session/tmux"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

type recordingPtyFactory struct {
	t     *testing.T
	files []*os.File
}

func (p *recordingPtyFactory) Start(_ *exec.Cmd) (*os.File, error) {
	f, err := os.CreateTemp(p.t.TempDir(), "pty")
	if err == nil {
		p.files = append(p.files, f)
		p.t.Cleanup(func() { f.Close() })
	}
	return f, err
}

func (p *recordingPtyFactory) Close() {}

func manualInputInstance(t *testing.T) (*Instance, *os.File) {
	t.Helper()
	var data InstanceData
	require.NoError(t, json.Unmarshal([]byte(`{"title":"manual","program":"omh -p engineering --resume","status":3,"manual_input":true}`), &data))
	instance, err := FromInstanceData(data)
	require.NoError(t, err)
	factory := &recordingPtyFactory{t: t}
	executor := cmd_test.MockCmdExec{
		RunFunc: func(_ *exec.Cmd) error { return nil },
		OutputFunc: func(_ *exec.Cmd) ([]byte, error) {
			t.Fatal("manual input must not inspect screen text to accept trust prompts")
			return nil, nil
		},
	}
	instance.SetTmuxSession(tmux.NewTmuxSessionWithDeps(instance.Title, instance.Program, factory, executor))
	require.NoError(t, instance.Start(false))
	require.Len(t, factory.files, 1)
	return instance, factory.files[0]
}

func TestManualInputRejectsAutomaticEnterAndTrustHandling(t *testing.T) {
	instance, file := manualInputInstance(t)
	instance.AutoYes = true
	instance.Program = "claude" // The explicit input contract also applies to wrapped commands.
	instance.TapEnter()
	require.False(t, instance.CheckAndHandleTrustPrompt())
	info, err := file.Stat()
	require.NoError(t, err)
	require.Zero(t, info.Size(), "AutoYes must not press Enter in manual input sessions")
}

func TestManualInputSurvivesSerialization(t *testing.T) {
	for _, program := range []string{"omh", "omh -r", `omh -p "team bot" --resume session-id`, `"/opt/OMH tools/omh" --profile=team --continue`, `env OMH_HOME=/opt/omh omh -p team`} {
		instance, err := NewInstance(InstanceOptions{Title: "saved", Path: t.TempDir(), Program: program, ManualInput: true})
		require.NoError(t, err)
		instance.Status = Paused
		encoded, err := json.Marshal(instance.ToInstanceData())
		require.NoError(t, err)
		var data InstanceData
		require.NoError(t, json.Unmarshal(encoded, &data))
		restored, err := FromInstanceData(data)
		require.NoError(t, err)
		require.True(t, restored.ManualInput)
		require.Equal(t, program, restored.Program)
		require.ErrorContains(t, restored.SendPrompt("never injected"), "attach")
	}
	var legacy InstanceData
	require.NoError(t, json.Unmarshal([]byte(`{"title":"legacy","program":"claude","status":3}`), &legacy))
	restored, err := FromInstanceData(legacy)
	require.NoError(t, err)
	require.False(t, restored.ManualInput)
}

func TestManualInputOptOutKeepsExistingPromptAndAutoYes(t *testing.T) {
	instance, file := manualInputInstance(t)
	instance.ManualInput = false
	require.NoError(t, instance.SendPrompt("legacy prompt"))
	instance.AutoYes = true
	instance.TapEnter()
	content, err := os.ReadFile(file.Name())
	require.NoError(t, err)
	require.Equal(t, "legacy prompt\r\r", string(content))
}

func TestManualInputRejectsPromptBeforeWriting(t *testing.T) {
	instance, file := manualInputInstance(t)
	err := instance.SendPrompt("do not submit into a picker or draft")
	require.ErrorContains(t, err, "attach")
	info, err := file.Stat()
	require.NoError(t, err)
	require.Zero(t, info.Size(), "neither prompt text nor Enter may reach the PTY")
	// The interactive input path must remain available.
	require.NoError(t, instance.SendKeys("a manual draft"))
	content, err := os.ReadFile(filepath.Clean(file.Name()))
	require.NoError(t, err)
	require.Equal(t, "a manual draft", string(content))
}
