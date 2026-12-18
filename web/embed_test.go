package web

import (
	"io/fs"
	"testing"
)

func TestDist(t *testing.T) {
	_, err := fs.Stat(Dist(), "index.html")
	if Built() != (err == nil) {
		t.Errorf("Built() = %v, but index.html: %v", Built(), err)
	}
}
