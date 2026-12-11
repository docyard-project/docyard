// Package version is the release the command line was built as.
package version

// Version is set by release builds with
// -ldflags "-X github.com/docyard-project/docyard/packages/docyard/internal/version.Version=1.2.3".
var Version = "dev"
