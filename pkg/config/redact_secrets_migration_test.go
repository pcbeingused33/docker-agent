package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/docker/docker-agent/pkg/config/legacy"
)

func TestMigrate_v8_redactSecrets(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		field string
		want  bool
	}{
		{name: "omitted", field: "", want: true},
		{name: "explicit true", field: "redact_secrets: true", want: true},
		{name: "explicit false", field: "redact_secrets: false", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			data := `version: "8"
agents:
  root:
    model: openai/gpt-5
    ` + tt.field + `
  merged: &base
    model: openai/gpt-5
    ` + tt.field + `
  inherits:
    <<: *base
`

			cfg, err := Load(t.Context(), NewBytesSource("v8.yaml", []byte(data)), WithVersions(legacy.Register))
			require.NoError(t, err)

			require.Len(t, cfg.Agents, 3)
			for _, agent := range cfg.Agents {
				assert.Equal(t, tt.want, agent.RedactSecretsEnabled(), agent.Name)
			}
		})
	}
}
