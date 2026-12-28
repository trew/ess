package ess

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMerge(t *testing.T) {
	parts, err := Split("my-secret", 3, 2)
	require.NoError(t, err)

	merged, err := Merge(parts)
	require.NoError(t, err)
	assert.Equal(t, "my-secret", merged)
}
