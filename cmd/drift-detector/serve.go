package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/spf13/cobra"

	"github.com/sathwick/terraform-drift-detector/internal/config"
	"github.com/sathwick/terraform-drift-detector/internal/scheduler"
	"github.com/sathwick/terraform-drift-detector/pkg/scanner"
)

func newServeCmd() *cobra.Command {
	var configPath string

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Run scheduled drift scans",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(configPath)
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}
			if cfg.StatePath == "" {
				return fmt.Errorf("state_path is required in config")
			}
			if cfg.Schedule == "" {
				return fmt.Errorf("schedule is required in config")
			}

			reg, err := buildRegistry(cfg)
			if err != nil {
				return err
			}
			s := scanner.New(reg)
			logger := log.New(os.Stdout, "", log.LstdFlags)
			runner := scheduler.NewRunner(cfg, s, logger)
			return runner.Run(context.Background())
		},
	}

	cmd.Flags().StringVarP(&configPath, "config", "c", "drift-detector.yaml", "Config file path")
	return cmd
}
