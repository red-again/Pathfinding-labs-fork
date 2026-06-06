// "package main" tells the Go compiler that this file contains the main starting point 
// of our program (rather than being a helper library or reusable plugin).
package main

import (
	// "os" is a standard Go library used to interact with the operating system (like exiting).
	"os"

	// This imports our own internal "cmd" package, which contains all the CLI commands 
	// (like init, enable, apply, etc.) that the plabs tool supports.
	"github.com/DataDog/pathfinding-labs/internal/cmd"
)

// "func main()" is the special starting function where the operating system begins 
// executing our program. Every Go executable must have exactly one main function.
func main() {
	// Here, we call the "Execute" function from our "cmd" package.
	// This block uses Go's short variable declaration within the scope of an if statement to catch execution errors.
	if err := cmd.Execute(); err != nil {
		// "os.Exit(1)" terminates the program immediately and tells the operating system 
		// that the program failed (exit code 1 indicates an error, 0 indicates success).
		os.Exit(1)
	}
}
