package probe_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soroworks/soroprobe/internal/probe"
)

func TestBaselineJSONRoundTrip(t *testing.T) {
	t.Parallel()

	orig := probe.Baseline{
		CPUInstructions: 1000,
		MemoryBytes:     2048,
	}

	data, err := json.Marshal(orig)
	require.NoError(t, err)

	var decoded probe.Baseline
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, orig, decoded)
}
