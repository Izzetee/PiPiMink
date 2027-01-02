package benchmark

import (
	"context"
	"testing"

	"github.com/Izzetee/pipimink/internal/config"
	"github.com/Izzetee/pipimink/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A suite without tasks asks no model, whatever is compiled in.
func TestSuiteWithoutTasksMeasuresNothing(t *testing.T) {
	calls := 0
	chat := func(models.ModelInfo, string, []map[string]interface{}) (string, error) {
		calls++
		return "", assert.AnError
	}
	for _, s := range []*Suite{
		NewSuite(nil, &config.Config{}, chat),
		NewSuite(nil, &config.Config{}, chat).WithTasks(nil),
	} {
		require.NoError(t, s.Run(context.Background(), map[string]models.ModelInfo{"m": {}}, "", ""))
		require.NoError(t, s.RunForModel(context.Background(), "m", models.ModelInfo{}, ""))
	}
	assert.Zero(t, calls)
}
