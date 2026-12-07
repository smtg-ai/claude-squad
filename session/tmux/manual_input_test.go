package tmux

import (
	"claude-squad/cmd/cmd_test"
	"fmt"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
)

type manualInputPtyFactory struct {
	*MockPtyFactory
}

func (p *manualInputPtyFactory) Start(command *exec.Cmd) (*os.File, error) {
	file, err := os.CreateTemp(p.t.TempDir(), "pty")
	if err == nil {
		p.cmds = append(p.cmds, command)
		p.files = append(p.files, file)
	}
	return file, err
}

func TestManualInputLaunchCommandIsPassedThrough(t *testing.T) {
	for _, program := range []string{"omh", "omh -p engineering --resume", `"/opt/OMH tools/omh" --profile="team bot" --resume session-id`, "claude", "aider", "gemini", "hermes", "pi"} {
		t.Run(program, func(t *testing.T) {
			factory := &manualInputPtyFactory{NewMockPtyFactory(t)}
			created := false
			executor := cmd_test.MockCmdExec{RunFunc: func(command *exec.Cmd) error {
				if command.Args[1] == "has-session" && !created {
					created = true
					return fmt.Errorf("not yet created")
				}
				return nil
			}}
			workdir := t.TempDir()
			session := NewTmuxSessionWithDeps("manual", program, factory, executor)
			require.NoError(t, session.Start(workdir))
			require.Equal(t, []string{"tmux", "new-session", "-d", "-s", "claudesquad_manual", "-c", workdir, program}, factory.cmds[0].Args)
			t.Cleanup(func() { factory.files[1].Close() })
			info, err := factory.files[1].Stat()
			require.NoError(t, err)
			require.Zero(t, info.Size(), "launching must not type into the TUI")
		})
	}
}
