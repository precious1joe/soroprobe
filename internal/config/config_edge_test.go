package config_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soroworks/soroprobe/internal/config"
)

func TestLoadEdgeCases(t *testing.T) {
	t.Parallel()

	tests := []struct {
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

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := config.Load(strings.NewReader(tt.input))
			if tt.want {
				require.NoError(t, err)
			} else {
		assert.Error(t, err)
			}
	})
	}
}
