package config

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestManualInputPolicyIsExplicitAndConservative(t *testing.T) {
	cfg := &Config{Profiles: []Profile{
		{Name: "manual", Program: `"/opt/OMH tools/omh" -r`, ManualInput: true},
		{Name: "duplicate", Program: `"/opt/OMH tools/omh" -r`},
		{Name: "claude", Program: "claude"},
	}}
	require.True(t, cfg.RequiresManualInput(`"/opt/OMH tools/omh" -r`))
	for _, program := range []string{"claude", "aider", "gemini", "codex", "hermes", "pi", "omh", "echo omh"} {
		require.False(t, cfg.RequiresManualInput(program), "never infer a contract from a command name or prompt")
	}
}

func TestManualInputProfileRoundTrip(t *testing.T) {
	var cfg Config
	require.NoError(t, json.Unmarshal([]byte(`{"default_program":"omh","profiles":[{"name":"omh","program":"omh -p engineering --resume","manual_input":true},{"name":"claude","program":"claude"}]}`), &cfg))
	require.Equal(t, "omh -p engineering --resume", cfg.GetProgram())
	encoded, err := json.Marshal(cfg.GetProfiles())
	require.NoError(t, err)
	var profiles []map[string]interface{}
	require.NoError(t, json.Unmarshal(encoded, &profiles))
	require.Equal(t, true, profiles[0]["manual_input"], "the selected profile must retain its input contract")
	require.NotEqual(t, true, profiles[1]["manual_input"], "existing agents keep their input behavior")
}
