// Package buildcounter manages the Codeemanjaro build counter shared by
// the build and packaging tools.
package buildcounter

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// File holding the number of the last build, relative to the project root.
// It lies next to the application sources because they embed it.
const counterFile = "ide/BUILD_COUNTER"

/* Reads the last build number, increments it by one and stores it back.
   A missing counter file means no build has been made yet, so the first
   build gets number 1.
   Returns:
   - int: the build number to use for this build
   - error: an error if the counter file could not be read or written
 */
func Next() (int, error) {
	last := 0
	data, err := os.ReadFile(counterFile)

	if err == nil {
		last, err = strconv.Atoi(strings.TrimSpace(string(data)))

		if err != nil {

			return 0, fmt.Errorf("invalid %s content: %v", counterFile, err)
		}
	} else if !os.IsNotExist(err) {

		return 0, err
	}

	next := last + 1

	if err := os.WriteFile(counterFile, []byte(strconv.Itoa(next)+"\n"), 0o644); err != nil {

		return 0, err
	}

	return next, nil
}
