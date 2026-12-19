package version_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/ktsu2i/fury/internal/version"
)

func TestUserAgent(t *testing.T) {
	assert.Equal(t, "fury/"+version.Version, version.UserAgent())
}
