package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"

	"github.com/DataDog/pathfinding-labs/internal/config"
	"github.com/DataDog/pathfinding-labs/internal/repo"
	"github.com/DataDog/pathfinding-labs/internal/terraform"
)

// DefaultFlagFileName is the file plabs looks for in the repo root during
// `plabs init` when no --flag-file override is supplied.
const DefaultFlagFileName = "flags.default.yaml"

var initFlagFile string

// "initCmd" defines the CLI subcommand: `plabs init`.
// We configure its usage descriptions, help prompts, and tell it which function to run.
var initCmd = &cobra.Command{
	Use:   "init", // What the user writes in the command line (e.g. `plabs init`)
	Short: "Initialize plabs and configure your AWS accounts", // Short help overview
	Long: `Initialize plabs by:
  1. Checking for/downloading terraform
  2. Cloning the pathfinding-labs repository
  3. Running the setup wizard to configure AWS accounts
  4. Loading CTF flag values (from --flag-file or flags.default.yaml in the repo)
  5. Creating terraform.tfvars
  6. Running terraform init`, // Full help details
	
	// "RunE" points to the function to execute when this command is run by the user.
	RunE: runInit,
}

// "runInit" is the core function called when the user types `plabs init`.
// It takes two inputs:
// - "cmd": a reference to the Cobra command itself.
// - "args": any trailing text arguments the user typed (like "plabs init arg1 arg2").
// It returns an "error" if something fails, or "nil" (empty/no error) if it succeeds.
func runInit(cmd *cobra.Command, args []string) error {
	// First, load any existing configuration from disk (stored in the user's home directory).
	// "Load()" returns the configuration and an error. We ignore the error using "_" since it's okay 
	// if this is the very first time plabs is run and no config file exists yet.
	existingCfg, _ := config.Load()
	activeWorkspace := "default"
	var existingWS *config.WorkspaceConfig
	if existingCfg != nil {
		activeWorkspace = existingCfg.ActiveName()
		existingWS = existingCfg.Active()
	}

	// Determine if the user is running in "dev-mode" (using their local copy of this repository 
	// for testing changes) rather than the default managed copy.
	var devMode bool
	var devModePath string
	if existingWS != nil {
		devMode = existingWS.DevMode
		devModePath = existingWS.DevModePath
	}
	
	// Compute the filesystem paths (where to clone, store binaries, etc.) for the current workspace.
	paths, err := repo.GetPathsForWorkspace(activeWorkspace, devMode, devModePath)
	if err != nil {
		// If we can't figure out paths, we stop and return the error.
		// "fmt.Errorf" wraps our custom message around the original error ("%w") so it remains clear.
		return fmt.Errorf("failed to get paths: %w", err)
	}

	// Create reusable text coloration functions so we can print pretty green, yellow, cyan, and red text.
	green := color.New(color.FgGreen).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()
	cyan := color.New(color.FgCyan).SprintFunc()
	red := color.New(color.FgRed).SprintFunc()

	fmt.Println()
	if activeWorkspace != "default" {
		fmt.Printf("%s (workspace: %s)\n", cyan("Initializing Pathfinding Labs..."), activeWorkspace)
	} else {
		fmt.Println(cyan("Initializing Pathfinding Labs..."))
	}
	fmt.Println()

	// Step 1: Check required tools
	// We call our helper function "checkDependencies" to verify if git and the AWS CLI are installed.
	fmt.Println("[1/5] Checking required tools...")
	if err := checkDependencies(green, yellow, red); err != nil {
		return err
	}

	// Step 2: Create directories
	// We need local directories on disk to store configurations, logs, and downloaded binaries.
	// We call "paths.EnsureDirectories()" to create these folders if they don't already exist.
	fmt.Printf("[2/5] Creating directories at %s\n", paths.PlabsRoot)
	if err := paths.EnsureDirectories(); err != nil {
		return fmt.Errorf("failed to create directories: %w", err)
	}
	// If the user has a custom workspace name (like "lab-1" instead of "default"), 
	// we create a separate sub-folder for that workspace's files.
	if activeWorkspace != "default" {
		if err := os.MkdirAll(filepath.Dir(paths.RepoPath), 0755); err != nil {
			return fmt.Errorf("failed to create workspace directory: %w", err)
		}
	}
	fmt.Println(green("      Directories created"))

	// Step 3: Check for/download terraform
	// Pathfinding Labs uses Terraform to deploy the vulnerable AWS resources.
	// Instead of requiring the user to install Terraform manually, plabs checks if it is present.
	// If it is not, plabs downloads the correct version (1.5.7) automatically.
	fmt.Println("[3/5] Checking for terraform...")
	installer := terraform.NewInstaller(paths.BinPath)
	tfPath, installResult, err := installer.EnsureInstalled()
	if err != nil {
		return fmt.Errorf("failed to ensure terraform is installed: %w", err)
	}
	// Check the results of our check/installation and print a helpful status message.
	switch installResult {
	case terraform.InstallResultFreshInstall:
		fmt.Printf(green("      Terraform v%s installed to %s\n"), terraform.TerraformVersion, tfPath)
	case terraform.InstallResultUpdated:
		fmt.Printf(green("      Terraform updated to v%s at %s\n"), terraform.TerraformVersion, tfPath)
	default:
		fmt.Printf(green("      Terraform v%s ready at %s\n"), terraform.TerraformVersion, tfPath)
	}

	// Step 4: Clone repository (skip for dev mode workspaces)
	// We need all the lab definitions, demo scripts, and Terraform files.
	// If we are in "dev mode", we use your local copy. Otherwise, we clone it from GitHub.
	fmt.Println("[4/5] Setting up pathfinding-labs repository...")
	if devMode {
		fmt.Printf(yellow("      Dev mode: using local repository at %s\n"), devModePath)
		if _, err := os.Stat(filepath.Join(devModePath, "modules", "scenarios")); err != nil {
			return fmt.Errorf("dev mode path does not appear to be a pathfinding-labs repository: %s", devModePath)
		}
	} else if paths.RepoExists() {
		// If the repository is already present on disk, we don't need to clone it again.
		fmt.Println(yellow("      Repository already exists, skipping clone"))

		hasChanges, err := repo.HasLocalChanges(paths.RepoPath)
		if err != nil {
			fmt.Printf(yellow("      Warning: could not check for local changes: %v\n"), err)
		} else if hasChanges {
			fmt.Println(yellow("      Note: Local changes detected in repository"))
		}
	} else {
		// If the folder is empty, we execute a git clone command to download the code.
		fmt.Printf("      Cloning to %s\n", paths.RepoPath)
		if err := repo.Clone(paths.RepoPath); err != nil {
			return fmt.Errorf("failed to clone repository: %w", err)
		}
		fmt.Println(green("      Repository cloned"))
	}

	// Step 5: Run setup wizard
	// We run an interactive wizard that prompts the user in the command line for 
	// their AWS CLI profile names (like "default" or "my-prod-profile") and regions.
	fmt.Println("[5/5] Running setup wizard (AWS profile configuration)...")

	wizard := config.NewWizard()
	newWS, err := wizard.Run()
	if err != nil {
		return fmt.Errorf("setup wizard failed: %w", err)
	}

	// Load CTF flag values. 
	// Each challenge has a hidden flag value (like flag{EXAMPLE_FLAG}) that you're trying to find.
	// We read these flag definitions from the local file and load them into memory.
	flagFilePath := initFlagFile
	if flagFilePath == "" {
		candidate := filepath.Join(paths.TerraformDir, DefaultFlagFileName)
		if _, err := os.Stat(candidate); err == nil {
			flagFilePath = candidate
		}
	}
	if flagFilePath != "" {
		if err := newWS.LoadFlagsFromFile(flagFilePath); err != nil {
			return fmt.Errorf("failed to load flag file: %w", err)
		}
		fmt.Printf(green("      Loaded %d CTF flag(s) from %s\n"), len(newWS.Flags), flagFilePath)
	} else {
		fmt.Println(yellow("      No flag file found; scenarios will deploy with default flag{MISSING}"))
	}
	newWS.Initialized = true

	// Merge the wizard results (AWS profiles, regions, flags) into the global configuration.
	// If there is no existing configuration file, we initialize a new one.
	topCfg := existingCfg
	if topCfg == nil {
		topCfg = &config.Config{
			ActiveWorkspace: activeWorkspace,
			Workspaces:      make(map[string]*config.WorkspaceConfig),
		}
	}
	if topCfg.Workspaces == nil {
		topCfg.Workspaces = make(map[string]*config.WorkspaceConfig)
	}
	// Preserve dev mode settings from the existing workspace config
	newWS.DevMode = devMode
	newWS.DevModePath = devModePath
	topCfg.Workspaces[activeWorkspace] = newWS

	// Save the updated configuration to the config file on the local filesystem.
	if err := topCfg.Save(); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	// Translate the CLI configuration into a file named "terraform.tfvars".
	// Terraform automatically reads this file to get variable inputs like profile names and regions.
	if err := newWS.SyncTFVars(paths.TerraformDir); err != nil {
		return fmt.Errorf("failed to create terraform.tfvars: %w", err)
	}
	fmt.Println(green("      Configuration saved"))

	// Run terraform init
	// Here, the Go code invokes the downloaded Terraform binary to run `terraform init`.
	// This command tells Terraform to download the AWS provider plugin so it can communicate with AWS APIs.
	fmt.Println()
	fmt.Println("Running terraform init...")
	runner := terraform.NewRunner(paths.BinPath, paths.TerraformDir)
	if err := runner.Init(); err != nil {
		return fmt.Errorf("terraform init failed: %w", err)
	}

	fmt.Println()
	fmt.Println(green("========================================================"))
	fmt.Println(green("  Pathfinding Labs initialization complete!"))
	fmt.Println(green("========================================================"))
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Println()
	fmt.Println("  " + cyan("Option 1: Interactive TUI (recommended)"))
	fmt.Println("    Launch the dashboard to browse, enable, and deploy scenarios:")
	fmt.Println(cyan("      plabs"))
	fmt.Println()
	fmt.Println("  " + cyan("Option 2: Command Line (great for use cases that require scripting)"))
	fmt.Println("    1. Browse available scenarios:")
	fmt.Println(cyan("       plabs scenarios list"))
	fmt.Println()
	fmt.Println("    2. Enable a scenario:")
	fmt.Println(cyan("       plabs enable iam-002-to-admin"))
	fmt.Println()
	fmt.Println("    3. Deploy enabled scenarios:")
	fmt.Println(cyan("       plabs apply"))
	fmt.Println()
	fmt.Println("    4. Run a demo attack:")
	fmt.Println(cyan("       plabs demo iam-002-to-admin"))
	fmt.Println()

	return nil
}

type depCheck struct {
	name     string
	binary   string
	required bool
	// hint shown when missing
	missingNote string
	installHint string
}

// checkDependencies prints a checklist of required and optional tools.
// Returns an error if any required tool is missing.
func checkDependencies(green, yellow, red func(...interface{}) string) error {
	checks := []depCheck{
		{
			name:     "git",
			binary:   "git",
			required: true,
			installHint: "  macOS:          brew install git\n" +
				"  Ubuntu/Debian:  sudo apt-get install git\n" +
				"  RHEL/CentOS:    sudo yum install git",
		},
		{
			name:     "aws CLI",
			binary:   "aws",
			required: true,
			installHint: "  macOS:          brew install awscli\n" +
				"  Linux:          https://docs.aws.amazon.com/cli/latest/userguide/install-cliv2-linux.html\n" +
				"  Windows:        https://docs.aws.amazon.com/cli/latest/userguide/install-cliv2-windows.html",
		},
		{
			name:        "jq",
			binary:      "jq",
			required:    false,
			missingNote: "some demos require it",
			installHint: "  macOS:          brew install jq\n" +
				"  Ubuntu/Debian:  sudo apt-get install jq\n" +
				"  RHEL/CentOS:    sudo yum install jq",
		},
		{
			name:        "session-manager-plugin",
			binary:      "session-manager-plugin",
			required:    false,
			missingNote: "SSM-based demos require it",
			installHint: "  https://docs.aws.amazon.com/systems-manager/latest/userguide/session-manager-working-with-install-plugin.html",
		},
	}

	var missingRequired []depCheck

	for _, c := range checks {
		_, err := exec.LookPath(c.binary)
		found := err == nil

		switch {
		case found:
			fmt.Printf("      %s %s\n", green("✓"), c.name)
		case c.required:
			fmt.Printf("      %s %s %s\n", red("✗"), c.name, red("(required — not installed)"))
			missingRequired = append(missingRequired, c)
		default:
			fmt.Printf("      %s %s %s\n", yellow("⚠"), c.name, yellow("(not installed — "+c.missingNote+")"))
		}
	}

	if len(missingRequired) > 0 {
		fmt.Println()
		fmt.Println(red("The following required tools are missing:"))
		for _, c := range missingRequired {
			fmt.Println()
			fmt.Printf("  %s\n", red(c.name))
			fmt.Println(c.installHint)
		}
		return fmt.Errorf("missing required tools — install them and run 'plabs init' again")
	}

	return nil
}

func init() {
	initCmd.Flags().StringVar(&initFlagFile, "flag-file", "", "Path to a YAML flag-set file (overrides flags.default.yaml in the repo). See flags.default.yaml for the schema.")

	// Check if already initialized when running non-init commands
	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		// Skip check for init, version, help, and tui commands
		// TUI handles its own initialization flow
		// CommandPath() returns the full path e.g. "plabs config set", so we check
		// for " config" to exempt "plabs config" and all its subcommands (set, show, sync).
		if cmd.Name() == "init" || cmd.Name() == "version" || cmd.Name() == "help" || cmd.Name() == "tui" || strings.Contains(cmd.CommandPath(), " config") || strings.Contains(cmd.CommandPath(), " workspace") || strings.Contains(cmd.CommandPath(), " completion") {
			return nil
		}

		// Allow running in dev mode (using local repository)
		if isDevMode() {
			return nil
		}

		paths, err := repo.GetPaths()
		if err != nil {
			return err
		}

		// Check if repo exists
		if !paths.RepoExists() {
			fmt.Fprintln(os.Stderr, "Pathfinding Labs is not initialized.")
			fmt.Fprintln(os.Stderr, "Run 'plabs init' to get started.")
			os.Exit(1)
		}

		return nil
	}
}
