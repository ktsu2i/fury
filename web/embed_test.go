package web_test

import (
	"io/fs"
	"testing"

	"github.com/ktsu2i/fury/web"

	"github.com/stretchr/testify/assert"
)

func TestDist(t *testing.T) {
	_, err := fs.Stat(web.Dist(), "index.html")
	assert.Equal(t, (err == nil), web.Built(), "Built() = %v, but index.html: %v", web.Built(), err)
}
