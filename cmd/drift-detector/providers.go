package main

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"

	"github.com/sathwick/terraform-drift-detector/internal/config"
)

func newProvidersCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "providers",
		Short: "List registered providers and supported resource types",
		RunE: func(cmd *cobra.Command, args []string) error {
			reg, err := buildRegistry(config.DefaultConfig())
			if err != nil {
				return err
			}
			names := reg.List()
			sort.Strings(names)
			for _, name := range names {
				p, err := reg.Get(name)
				if err != nil {
					return err
				}
				types := p.SupportedTypes()
				sort.Strings(types)
				fmt.Printf("%s (%d types)\n", name, len(types))
				for _, t := range types {
					fmt.Printf("  - %s\n", t)
				}
			}
			return nil
		},
	}
}
