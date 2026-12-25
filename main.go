q// Command codee starts Codeemanjaro, a terminal IDE. The application itself
// lives in the ide directory; this file only lets "go build" in the project
// root produce the codee executable.
package main

import "codee/ide"

/* Entry point of the executable; runs the application.
 */
func main() {
	ide.Main()
}
