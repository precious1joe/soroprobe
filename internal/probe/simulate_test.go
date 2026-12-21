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
		ContractID: "CDLZFC3SYJYDZT7K67VZ75HPJVIEUVNIXF47ZG2FB2RMQQVU2HHGCYSC",
		Function:   "decimals",
		Cost: probe.Cost{
			Instructions: 1000,
		},
	}

	data, err := json.Marshal(original)
	require.NoError(t, err)

	var decoded probe.Baseline
	require.NoError(t, json.Unmarshal(data, &decoded))

	assert.Equal(t, original, decoded)
}
