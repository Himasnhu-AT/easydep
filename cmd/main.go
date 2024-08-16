package easydep

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "easydep",
	Short: "A CLI tool for Docker and Kubernetes",
	Long:  "This CLI helps in building Docker images and deploying them to Kubernetes with ease.",
}

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Build a Docker image",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Building Docker and k8s from configuration file...")
		// You would call your Docker build function here
	},
}

func init() {
	rootCmd.AddCommand(buildCmd)
}

// export the cmd function
func Cmd() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
