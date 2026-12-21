package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soroworks/soroprobe/internal/config"
)




func TestLoadEdgeCases(t *testing.T) {
	data := []struct {
		name    string
		input   string
		want    bool
		wantCfg config.Config
	}{
		{
			name:  "empty input",
			input: "",
			want:  true,
		},
		{
			name:  "invalid json/yaml syntax",
			input: "rpc_url: [unclosed",
			want:  false,
		},
	}

	for _, tt := range data {
		t.Run(tt.name, func(t *testing.T) {
			_, err := config.Load(tt.input)
			if tt.want {
				require.NoError(t, err)
			} else {
		assert.Error(t, err)
			}
	})
	}
}
func TestLoadEdgeCasesAdditional(t *testing.T) {
	data := []struct {
		name    string
		input   string
		want    bool
		wantCfg config.Config
	}{
		{
			name:  "empty input",
			input: "",
			want:  true,
		},
		{
			name:  "invalid json/yaml syntax",
			input: "rpc_url: [unclosed",
			want:  false,
		},
	}

	for _, tt := range data {
		t.Run(tt.name, func(t *testing.T) {
			_, err := config.Load(tt.input)
			if tt.want {
				require.NoError(t, err)
			} else {
		assert.Error(t, err)
			}
	})
	}
}

