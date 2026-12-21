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

	original := probe.Baseline{
		LedgerSequence: 123456,
		FeeCharged:     100,
		Success:        true,
	}

	data, err := json.Marshal(original)
	require.NoError(t, err)

	var decoded probe.Baseline
	require.NoError(t, json.Unmarshal(data, &decoded))

	assert.Equal(t, original, decoded)
}
