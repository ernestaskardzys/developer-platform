package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "devctl",
	Short: "Developer platform CLI — generate apps and infrastructure",
	Long: `devctl is the developer platform CLI.

It generates application skeletons and infrastructure configurations
so you can get from zero to deployed without writing boilerplate.

Examples:
  devctl new go my-service          Generate a Go web service
  devctl new python my-service      Generate a Python web service
  devctl infra add redis            Add Redis infrastructure to current app
  devctl infra list                 List available infrastructure modules`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(newCmd)
	rootCmd.AddCommand(infraCmd)
}
