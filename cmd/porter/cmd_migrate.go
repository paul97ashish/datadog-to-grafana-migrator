package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/observability-porter/porter/internal/audit"
	"github.com/observability-porter/porter/internal/parser"
	"github.com/observability-porter/porter/internal/serializer"
	"github.com/observability-porter/porter/internal/transform"
)

var (
	outputPath  string
	mappingFile string
	reportDir   string
	dryRun      bool
	verbose     bool
)

var migrateCmd = &cobra.Command{
	Use:   "migrate [input.json]",
	Short: "Migrate a Datadog dashboard to Grafana",
	Long: `Migrate a Datadog dashboard JSON file to a Grafana dashboard JSON file with an audit report.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		inputFile := args[0]

		if _, err := os.Stat(inputFile); os.IsNotExist(err) {
			return fmt.Errorf("input file not found: %s", inputFile)
		}

		cmd.Println("Starting migration...")
		cmd.Printf("Input: %s\n", inputFile)
		cmd.Printf("Output: %s\n", outputPath)
		cmd.Printf("Report directory: %s\n", reportDir)

		if dryRun {
			cmd.Println("Dry run mode - validation only")
		}

		data, err := os.ReadFile(inputFile)
		if err != nil {
			return fmt.Errorf("failed to read input file: %w", err)
		}

		cmd.Println("Step 1: Parsing Datadog dashboard...")
		p := parser.New()
		dashboard, err := p.Parse(data)
		if err != nil {
			return fmt.Errorf("parsing failed: %w", err)
		}
		cmd.Printf("  Schema version: %s\n", p.GetSchemaVersion())
		cmd.Printf("  Found %d widgets\n", len(dashboard.Widgets))

		cmd.Println("Step 2: Building Intermediate Representation...")
		builder := parser.NewIRBuilder()
		ir, err := builder.Build(dashboard)
		if err != nil {
			return fmt.Errorf("IR build failed: %w", err)
		}
		cmd.Printf("  Built %d panels\n", ir.PanelCount())

		cmd.Println("Step 3: Transforming queries...")
		auditLogger := audit.New()
		t := transform.New(nil, auditLogger)
		if err := t.Transform(ir); err != nil {
			return fmt.Errorf("transformation failed: %w", err)
		}
		cmd.Printf("  Warnings: %d\n", auditLogger.WarningCount())

		if dryRun {
			cmd.Println("Dry run complete - no files written")
			return nil
		}

		cmd.Println("Step 4: Serializing to Grafana format...")
		s := serializer.New()
		output, err := s.Serialize(ir)
		if err != nil {
			return fmt.Errorf("serialization failed: %w", err)
		}

		if err := os.WriteFile(outputPath, output, 0644); err != nil {
			return fmt.Errorf("failed to write output: %w", err)
		}
		cmd.Printf("  Output written to: %s\n", outputPath)

		cmd.Println("Step 5: Generating audit reports...")
		htmlPath := filepath.Join(reportDir, "migration_debt.html")
		txtPath := filepath.Join(reportDir, "migration_debt.txt")

		if err := auditLogger.GenerateHTMLReport(htmlPath); err != nil {
			cmd.Printf("  Warning: Failed to generate HTML report: %v\n", err)
		} else {
			cmd.Printf("  HTML report: %s\n", htmlPath)
		}

		if err := auditLogger.GenerateTextReport(txtPath); err != nil {
			cmd.Printf("  Warning: Failed to generate text report: %v\n", err)
		} else {
			cmd.Printf("  Text report: %s\n", txtPath)
		}

		cmd.Println("Migration complete!")
		return nil
	},
}

func init() {
	migrateCmd.Flags().StringVarP(&outputPath, "output", "o", "grafana_export.json", "Output file path")
	migrateCmd.Flags().StringVarP(&mappingFile, "mapping", "m", "", "Custom metric mapping file")
	migrateCmd.Flags().StringVar(&reportDir, "report-dir", ".", "Directory for audit reports")
	migrateCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Validate without writing output")
	migrateCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output")
}
