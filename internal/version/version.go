package version

import (
	"fmt"
)

var (
	version   string
	gitCommit string
	gitBranch string
	goVersion string
	buildDate string
)

// Obtain returns properly formated version (--version) details.
func Obtain() string {
	return fmt.Sprintf(`Version: %s
Git Commit: %s
Git Branch: %s
Go Version: %s
Built: %s
`, version, gitCommit, gitBranch, goVersion, buildDate)
}

// Version returns Jacamar's current build version.
func Version() string {
	return version
}
