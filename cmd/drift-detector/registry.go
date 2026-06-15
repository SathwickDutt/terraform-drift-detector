package main

import (
	"fmt"

	"github.com/sathwick/terraform-drift-detector/internal/config"
	"github.com/sathwick/terraform-drift-detector/internal/provider"
	awsp "github.com/sathwick/terraform-drift-detector/internal/provider/aws"
)

func buildRegistry(cfg config.Config) (*provider.Registry, error) {
	reg := provider.NewRegistry()
	awsProv, err := awsp.NewProvider(
		awsp.WithProfile(cfg.AWSProfile),
		awsp.WithDefaultRegion(defaultRegion(cfg.AWSRegion)),
		awsp.WithConcurrency(cfg.Concurrency),
	)
	if err != nil {
		return nil, fmt.Errorf("init aws provider: %w", err)
	}
	reg.Register(awsProv)
	return reg, nil
}

func defaultRegion(region string) string {
	if region != "" {
		return region
	}
	return "us-east-1"
}
