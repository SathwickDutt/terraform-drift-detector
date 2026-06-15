package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/spf13/cobra"

	"github.com/sathwick/terraform-drift-detector/internal/config"
	"github.com/sathwick/terraform-drift-detector/internal/report"
	"github.com/sathwick/terraform-drift-detector/pkg/scanner"
)

func newScanCmd() *cobra.Command {
	var (
		statePath   string
		provider    string
		region      string
		profile     string
		output      string
		configPath  string
		detectExtra bool
		failOnDrift bool
		noColor     bool
		verbose     bool
	)

	cmd := &cobra.Command{
		Use:   "scan",
		Short: "Run a one-shot drift scan",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.DefaultConfig()
			if configPath != "" {
				loaded, err := config.Load(configPath)
				if err != nil {
					return fmt.Errorf("load config: %w", err)
				}
				cfg = loaded
			}
			if statePath != "" {
				cfg.StatePath = statePath
			}
			if provider != "" {
				cfg.Provider = provider
			}
			if region != "" {
				cfg.AWSRegion = region
			}
			if profile != "" {
				cfg.AWSProfile = profile
			}
			if detectExtra {
				cfg.DetectExtra = true
			}
			cfg.FailOnDrift = failOnDrift
			cfg.Verbose = verbose

			if cfg.StatePath == "" {
				return fmt.Errorf("--state is required")
			}

			if verbose {
				log.SetOutput(os.Stderr)
				log.SetFlags(log.LstdFlags | log.Lshortfile)
			}

			reg, err := buildRegistry(cfg)
			if err != nil {
				return err
			}
			s := scanner.New(reg)

			rep, err := s.Scan(context.Background(), scanner.ScanRequest{
				StatePath:     cfg.StatePath,
				Provider:      cfg.Provider,
				DetectExtra:   cfg.DetectExtra,
				AWSRegion:     cfg.AWSRegion,
				AWSProfile:    cfg.AWSProfile,
				IgnoreAttrs:   cfg.IgnoreAttrs,
				SeverityRules: cfg.SeverityRules,
			})
			if err != nil {
				return err
			}

			if output != "" {
				if err := report.WriteJSONFile(output, rep); err != nil {
					return fmt.Errorf("write json report: %w", err)
				}
			}
			if err := report.WriteCLI(os.Stdout, rep, !noColor); err != nil {
				return err
			}

			if cfg.FailOnDrift && rep.Summary.TotalDrifts > 0 {
				return fmt.Errorf("drift detected: %d findings", rep.Summary.TotalDrifts)
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&statePath, "state", "s", "", "Path to Terraform state file")
	cmd.Flags().StringVarP(&provider, "provider", "p", "aws", "Cloud provider name")
	cmd.Flags().StringVarP(&region, "region", "r", "", "AWS region override")
	cmd.Flags().StringVar(&profile, "profile", "", "AWS shared config profile")
	cmd.Flags().StringVarP(&output, "output", "o", "", "JSON report output path")
	cmd.Flags().StringVarP(&configPath, "config", "c", "", "Config file path")
	cmd.Flags().BoolVar(&detectExtra, "detect-extra", false, "Detect cloud resources not in state")
	cmd.Flags().BoolVar(&failOnDrift, "fail-on-drift", true, "Exit with error when drift is found")
	cmd.Flags().BoolVar(&noColor, "no-color", false, "Disable colored CLI output")
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Enable debug logging")
	return cmd
}
