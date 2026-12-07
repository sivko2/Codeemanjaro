// Build tool for Codeemanjaro. Increments the build counter stored in the
// ide/BUILD_COUNTER file and builds the codee executable, whose sources in
// the ide directory embed that file. Run it from the project root with:
// go run ./tools/build
package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"codee/tools/internal/buildcounter"
)

// Base name of the built executable.
const outputName = "codee"

/* Entry point of the build tool. Increments the build counter and builds
   the application, exiting with a non-zero code on failure.
 */
func main() {
	build, err := buildcounter.Next()

	if err != nil {
		fmt.Fprintf(os.Stderr, "build: %v\n", err)
		os.Exit(1)
	}

	output := outputName

	if runtime.GOOS == "windows" {
		output += ".exe"
	}

	cmd := exec.Command("go", "build", "-o", output, ".")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "build: go build failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Built %s (build %d)\n", output, build)
}
