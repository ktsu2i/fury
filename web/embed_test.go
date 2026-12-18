package web

import (
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDist(t *testing.T) {
	_, err := fs.Stat(Dist(), "index.html")
	assert.Equal(t, (err == nil), Built(), "Built() = %v, but index.html: %v", Built(), err)
}
