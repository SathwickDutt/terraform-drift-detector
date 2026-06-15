package scanner

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/sathwick/terraform-drift-detector/internal/drift"
	"github.com/sathwick/terraform-drift-detector/internal/model"
	"github.com/sathwick/terraform-drift-detector/internal/normalizer"
	"github.com/sathwick/terraform-drift-detector/internal/provider"
	"github.com/sathwick/terraform-drift-detector/internal/report"
	"github.com/sathwick/terraform-drift-detector/internal/state"
)

// ScanRequest configures a drift scan.
type ScanRequest struct {
	StatePath     string
	Provider      string
	DetectExtra   bool
	AWSRegion     string
	AWSProfile    string
	IgnoreAttrs   map[string][]string
	SeverityRules map[string]string
}

// Scanner orchestrates state parsing, cloud fetch, and drift detection.
type Scanner struct {
	registry *provider.Registry
	parser   *state.Parser
}

// New creates a scanner with the given provider registry.
func New(registry *provider.Registry) *Scanner {
	return &Scanner{
		registry: registry,
		parser:   state.NewParser(),
	}
}

// Scan runs a full drift detection scan.
func (s *Scanner) Scan(ctx context.Context, req ScanRequest) (model.DriftReport, error) {
	started := time.Now().UTC()
	scanID := started.Format(time.RFC3339)

	if req.StatePath == "" {
		return model.DriftReport{}, fmt.Errorf("state path is required")
	}

	resources, err := s.parser.ParseFile(req.StatePath)
	if err != nil {
		return model.DriftReport{}, fmt.Errorf("parse state: %w", err)
	}

	expected := normalizer.FromState(resources)
	prov, err := s.registry.Get(req.Provider)
	if err != nil {
		return model.DriftReport{}, err
	}

	refs := drift.BuildRefs(expected)
	for i := range refs {
		if refs[i].Region == "" && req.AWSRegion != "" {
			refs[i].Region = req.AWSRegion
		}
	}

	rawCloud, err := prov.Fetch(ctx, refs)
	if err != nil {
		return model.DriftReport{}, fmt.Errorf("fetch cloud resources: %w", err)
	}

	actual := normalizer.FromCloud(prov, rawCloud)

	if req.DetectExtra {
		extras, err := s.collectExtras(ctx, prov, expected, req.AWSRegion)
		if err != nil {
			return model.DriftReport{}, fmt.Errorf("detect extra resources: %w", err)
		}
		actual = append(actual, extras...)
	}

	engine := drift.NewEngine(buildOptions(req))
	return engine.Compare(scanID, req.Provider, req.StatePath, expected, actual, started), nil
}

func buildOptions(req ScanRequest) drift.Options {
	opts := drift.DefaultOptions()
	opts.DetectExtra = req.DetectExtra
	if req.IgnoreAttrs != nil {
		opts.IgnoreAttributes = req.IgnoreAttrs
	}
	if req.SeverityRules != nil {
		for k, v := range req.SeverityRules {
			opts.SeverityRules[k] = v
		}
	}
	return opts
}

func (s *Scanner) collectExtras(ctx context.Context, prov provider.Provider, expected []model.NormalizedResource, region string) ([]model.NormalizedResource, error) {
	knownByType := make(map[string]map[string]struct{})
	typesSeen := make(map[string]struct{})
	for _, r := range expected {
		typesSeen[r.Type] = struct{}{}
		if knownByType[r.Type] == nil {
			knownByType[r.Type] = make(map[string]struct{})
		}
		knownByType[r.Type][r.ID] = struct{}{}
	}

	var extras []model.NormalizedResource
	for typ := range typesSeen {
		rawExtras, err := prov.ListExtra(ctx, typ, region, knownByType[typ])
		if err != nil {
			return nil, err
		}
		for _, raw := range rawExtras {
			extras = append(extras, prov.Normalize(raw))
		}
	}
	return extras, nil
}

// WriteReport writes the report in requested formats.
func (s *Scanner) WriteReport(outputPath string, rep model.DriftReport, formats []string) error {
	for _, f := range formats {
		switch f {
		case "json":
			if outputPath == "" {
				return fmt.Errorf("output path required for json format")
			}
			if err := report.WriteJSONFile(outputPath, rep); err != nil {
				return err
			}
		case "cli":
			if err := report.WriteCLI(os.Stdout, rep, true); err != nil {
				return err
			}
		}
	}
	return nil
}
