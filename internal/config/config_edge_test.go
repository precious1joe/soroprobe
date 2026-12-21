package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/soroworks/soroprobe/internal/config"
)

func TestLoadEdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("empty path or invalid file", func(t *testing.T) {
		_, err := config.Load("non_existent_config_file_abc123.json")
		assert.Error(t, err)
	})
}
