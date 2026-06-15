package aws

import (
	"sort"

	"github.com/sathwick/terraform-drift-detector/internal/model"
	"github.com/sathwick/terraform-drift-detector/internal/provider"
)

func normalizeBase(raw provider.CloudResource) model.NormalizedResource {
	attrs := make(map[string]any, len(raw.Attributes))
	for k, v := range raw.Attributes {
		attrs[k] = v
	}
	tags := make(map[string]string, len(raw.Tags))
	for k, v := range raw.Tags {
		tags[k] = v
	}
	return model.NormalizedResource{
		ID:         raw.ID,
		Type:       raw.Type,
		Name:       raw.Name,
		Address:    raw.Address,
		Region:     raw.Region,
		Attributes: attrs,
		Tags:       tags,
	}
}

func sortStringSlice(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func stringPtr(s string) *string {
	return &s
}
