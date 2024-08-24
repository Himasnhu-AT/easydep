package easydep

import (
	"fmt"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	/*
	 * Root command
	 */

	Use:   "easydep",
	Short: "A CLI tool for Docker and Kubernetes",
	Long:  "This CLI helps in building Docker images and deploying them to Kubernetes with ease.",
	// PreRunE: func(cmd *cobra.Command, args []string) error {
	// 	if len(args) == 0 {
	// 		cmd_help()
	// 		os.Exit(0)
	// 	}
	// 	return nil
	// },
}

var buildCmd = &cobra.Command{
	/*
	 * Build command
	 */
	Use:   "build",
	Short: "Build a Docker image",
	Long:  "Build a Docker image from either a Dockerfile, or a easydep configuration file, or using interactive cli mode.",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Building Docker and k8s from configuration file...")
		// You would call your Docker build function here
	},
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		help_build_command()
	},
}

var healthCheck = &cobra.Command{
	/*
	 * Health check command
	 */

	Use:   "health",
	Short: "Check the health of the easydep CLI",
	Long:  "Check the health of the easydep CLI, its dependencies, and the environment.",
	Run: func(cmd *cobra.Command, args []string) {
		check_health()
		// You would call your health check function here
	},
}

var cmdHelp = &cobra.Command{
	/*
	 * Help command
	 */

	Use:   "help",
	Short: "Help command",
	Long:  "Help command for easydep CLI",
	Run: func(cmd *cobra.Command, args []string) {
		cmd_help()
	},
}

func cmd_help() {
	/*
	 * Help command
	 */

	println(`This CLI helps in building Docker images and deploying them to Kubernetes with ease.

Usage:
  easydep [command] <..args> [flags]

Available Commands:
  build       Build a Docker image
  health      Check the health of the easydep CLI
  help        Help command

Flags:
  -h, --help   help for easydep

Use "easydep [command] --help" for more information about a command.
`)
}
