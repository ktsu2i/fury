package config_test

import (
	"testing"

	"github.com/ktsu2i/fury/internal/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitTemplateParses(t *testing.T) {
	c, err := config.Parse([]byte(config.InitTemplate))
	require.NoError(t, err)
	require.Len(t, c.Labels, 1, "unexpected template config: %+v", c)
	assert.Len(t, c.Views, 1, "unexpected template config: %+v", c)
}
