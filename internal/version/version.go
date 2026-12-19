package version

const (
	Name = "fury"
	// Bumped by tagpr in release pull requests.
	Version = "0.4.1"
)

// GoReleaser sets it with -ldflags.
var Revision = "HEAD"

func UserAgent() string { return Name + "/" + Version }
