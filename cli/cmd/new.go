package cmd

import (
	"fmt"
	"os"

	"github.com/developer-platform/devctl/internal/generator"
	"github.com/developer-platform/devctl/internal/infra"
	"github.com/spf13/cobra"
)

var newCmd = &cobra.Command{
	Use:   "new <language> <app-name>",
	Short: "Generate a new application skeleton",
	Long: `Generate a new application skeleton for the specified language.

Supported languages: go, python

The generated app includes:
  - HTTP server with /health and /api/hello endpoints
  - Dockerfile (multi-stage build)
  - Makefile with lint, test, build targets
  - GitHub Actions CI pipeline (lint → test → deploy-staging)
  - infrastructure/values/ directory with staging and production YAML files

Examples:
  devctl new go my-service
  devctl new python my-api`,
	Args: cobra.ExactArgs(2),
	RunE: runNew,
}

func runNew(cmd *cobra.Command, args []string) error {
	language := args[0]
	appName := args[1]

	outputDir := appName
	if _, err := os.Stat(outputDir); err == nil {
		return fmt.Errorf("directory %q already exists", outputDir)
	}

	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	ctx := generator.NewAppContext(appName)

	fmt.Printf("Generating %s app skeleton: %s\n", language, appName)

	var genErr error
	switch language {
	case "go":
		genErr = generator.GenerateGo(outputDir, ctx)
	case "python":
		genErr = generator.GeneratePython(outputDir, ctx)
	default:
		// Clean up the directory we just created
		_ = os.Remove(outputDir)
		return fmt.Errorf("unsupported language %q — supported: go, python", language)
	}

	if genErr != nil {
		_ = os.RemoveAll(outputDir)
		return fmt.Errorf("generating app: %w", genErr)
	}

	fmt.Println("\nCreating Terragrunt live configs:")
	absOutputDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getting working directory: %w", err)
	}
	absOutputDir = absOutputDir + "/" + outputDir
	infraErr := infra.CreateAppTerragruntConfig(absOutputDir)
	if infraErr == nil {
		infraErr = infra.AddModule(absOutputDir, "redis")
	}
	if infraErr != nil {
		fmt.Printf("  warning: could not create terragrunt configs: %v\n", infraErr)
		fmt.Println("  (run from inside a git repository to generate infra configs automatically)")
	}

	fmt.Printf("\nDone! Your %s app is ready in ./%s\n", language, appName)
	fmt.Println("\nNext steps:")
	fmt.Printf("  cd %s\n", appName)
	fmt.Println("  make install        # install dependencies")
	fmt.Println("  make test           # run tests")
	fmt.Println("  make run            # start the server")

	return nil
}
