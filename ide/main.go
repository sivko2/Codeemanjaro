// Package ide holds the Codeemanjaro application. The main package in the
// project root only calls Main.
package ide

import (
	"fmt"
	"os"
)

/* Runs the application. Determines the working directory, runs the
   terminal UI and reports any fatal error after the original terminal
   screen has been restored. Called by the main package in the project root.
 */
func Main() {
	workDir, err := os.Getwd()

	if err != nil {
		fmt.Fprintf(os.Stderr, "codee: cannot determine working directory: %v\n", err)
		os.Exit(1)
	}

	app := newApp(workDir)

	if err := app.run(); err != nil {
		fmt.Fprintf(os.Stderr, "codee: %v\n", err)
		os.Exit(1)
	}
}
