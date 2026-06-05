// "package cmd" groups all the command-line files under the same namespace so they
// can easily share code and call one another's commands.
package cmd

import (
	// "fmt" is a standard Go package for formatting text and printing to the screen.
	"fmt"

	// "color" is a third-party library used to style and paint terminal outputs.
	"github.com/fatih/color"

	// "cobra" is the industry-standard library used in Go to build command line apps
	// (also used by tools like Docker, Kubernetes kubectl, and Hugo).
	"github.com/spf13/cobra"

	// "updater" is an internal helper module we wrote to check for new releases of plabs.
	"github.com/DataDog/pathfinding-labs/internal/updater"
)

// "var (...)" declares package-level variables. Go variables store data.
// Here we store the version details. These are replaced with real values when building the binary.
var (
	version = "dev"
	commit  = "unknown"
)

// "rootCmd" is the base command for our CLI. It defines what happens when you just run `plabs`.
// We use a struct pointer ("&cobra.Command{...}") to configure its settings.
var rootCmd = &cobra.Command{
	Use:   "plabs",                                                  // The name of the CLI executable itself
	Short: "Pathfinding Labs - AWS attack path scenario management", // Brief summary shown in help listings
	Long: `plabs is a CLI tool for managing Pathfinding Labs scenarios.

Pathfinding Labs deploys intentionally vulnerable AWS configurations
to validate Cloud Security Posture Management (CSPM) tools and
train security teams on cloud attack paths.

Running 'plabs' with no arguments launches the interactive TUI dashboard.
All commands are also available for scripting:

  plabs              - Launch the interactive TUI dashboard
  plabs help         - Show this help message
  plabs init         - Set up plabs and configure your AWS accounts
  plabs scenarios    - Browse available attack scenarios
  plabs enable       - Enable a specific scenario
  plabs apply        - Deploy enabled scenarios to AWS`, // Detailed description shown when calling 'plabs help'

	// Silences the default help output when an error occurs so the user only sees the clean error.
	SilenceUsage:  true,
	SilenceErrors: true,

	// "RunE" is the function that gets called when this command runs.
	// In this case, if the user runs just `plabs` with no subcommand, we launch the TUI (Text User Interface).
	RunE: func(cmd *cobra.Command, args []string) error {
		return runTUI(cmd, args)
	},
}

// "Execute" is the public entrypoint function. The main.go file calls this function
// to parse command-line arguments and run the corresponding command handler.
func Execute() error {
	return rootCmd.Execute()
}

// "func init()" is a special Go function that runs automatically before the program starts.
// We use it here to wire up all our individual subcommands (like `init`, `enable`, `apply`)
// to the base "rootCmd".
func init() {
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(updateCmd)
	rootCmd.AddCommand(infoCmd)
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(scenariosCmd)
	rootCmd.AddCommand(enableCmd)
	rootCmd.AddCommand(disableCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(deployCmd)
	rootCmd.AddCommand(planCmd)
	rootCmd.AddCommand(destroyCmd)
	rootCmd.AddCommand(demoCmd)
	rootCmd.AddCommand(cleanupCmd)
	rootCmd.AddCommand(credentialsCmd)
	rootCmd.AddCommand(outputCmd)
	rootCmd.AddCommand(workspaceCmd)
	rootCmd.AddCommand(versionCmd)
}

// "versionCmd" defines the command `plabs version`. It prints out the active version.
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number",
	// "Run" is similar to RunE but does not return an error value.
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("plabs %s (commit: %s)\n", version, commit)
		// If there is an update available, print it in yellow.
		if notice := updater.Check(version); notice != "" {
			yellow := color.New(color.FgYellow).SprintFunc()
			fmt.Println()
			fmt.Println(yellow(notice))
		}
	},
}
