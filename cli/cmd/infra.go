package cmd

import (
	"fmt"
	"os"

	"github.com/developer-platform/devctl/internal/catalog"
	"github.com/developer-platform/devctl/internal/infra"
	"github.com/spf13/cobra"
)

var infraCmd = &cobra.Command{
	Use:   "infra",
	Short: "Manage infrastructure modules",
}

var infraAddApp string

var infraAddCmd = &cobra.Command{
	Use:   "add <module>",
	Short: "Add an infrastructure module to an application",
	Long: `Add an infrastructure module to an application.

Creates infrastructure/live/{staging,production}/<app>/<module>/terragrunt.hcl
pre-populated with sensible defaults. Secret values use get_env() — set them
as CI/CD variables before running terragrunt apply.

Run from inside your app directory (app name inferred from cwd):
  cd my-service
  devctl infra add redis

Or specify the app explicitly from anywhere:
  devctl infra add redis --app my-service`,
	Args: cobra.ExactArgs(1),
	RunE: runInfraAdd,
}

var infraListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available infrastructure modules",
	RunE:  runInfraList,
}

func init() {
	infraCmd.AddCommand(infraAddCmd)
	infraCmd.AddCommand(infraListCmd)
	infraAddCmd.Flags().StringVar(&infraAddApp, "app", "", "app name (defaults to current directory name)")
}

func runInfraAdd(cmd *cobra.Command, args []string) error {
	moduleName := args[0]

	var appDir string
	if infraAddApp != "" {
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("getting current directory: %w", err)
		}
		appDir = cwd + "/" + infraAddApp
	} else {
		var err error
		appDir, err = os.Getwd()
		if err != nil {
			return fmt.Errorf("getting current directory: %w", err)
		}
	}

	fmt.Printf("Adding %q infrastructure module...\n", moduleName)

	if err := infra.AddModule(appDir, moduleName); err != nil {
		return err
	}

	return nil
}

func runInfraList(cmd *cobra.Command, args []string) error {
	modules := catalog.List()
	if len(modules) == 0 {
		fmt.Println("No modules registered.")
		return nil
	}

	fmt.Printf("%-12s  %s\n", "MODULE", "DESCRIPTION")
	fmt.Printf("%-12s  %s\n", "------", "-----------")
	for _, m := range modules {
		fmt.Printf("%-12s  %s\n", m.Name, m.Description)
	}

	fmt.Println("\nTo add a module to your app: devctl infra add <module>")
	return nil
}
