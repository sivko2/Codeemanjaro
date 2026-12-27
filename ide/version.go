package ide

import (
	_ "embed"
	"fmt"
	"strings"
)

// Application name shown in the title.
const appName = "Codeemanjaro"

// Major version number of the application.
const versionMajor = 1

// Minor version number of the application.
const versionMinor = 14

// Content of the BUILD_COUNTER file, embedded at build time so that every
// build, including a plain "go build", shows the current build number.
//
//go:embed BUILD_COUNTER
var buildCounterFile string

/* Returns the build number stored in the embedded BUILD_COUNTER file.
   Returns:
   - string: the build number, "0" if the file is empty
 */
func buildCounter() string {
	build := strings.TrimSpace(buildCounterFile)

	if build == "" {

		return "0"
	}

	return build
}

/* Returns the full application title in the form Codeemanjaro v<MAJOR>.<MINOR>-b<BUILD_COUNTER>.
   Returns:
   - string: the formatted title
 */
func appTitle() string {

	return fmt.Sprintf("%s v%d.%d-b%s", appName, versionMajor, versionMinor, buildCounter())
}
