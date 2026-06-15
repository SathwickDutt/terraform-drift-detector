package normalizer

import (
	"github.com/sathwick/terraform-drift-detector/internal/model"
	"github.com/sathwick/terraform-drift-detector/internal/provider"
	"github.com/sathwick/terraform-drift-detector/internal/state"
)

// FromState converts parsed state resources into normalized resources.
func FromState(resources []state.Resource) []model.NormalizedResource {
	out := make([]model.NormalizedResource, 0, len(resources))
	for _, r := range resources {
		attrs := copyAttrs(r.Attributes)
		delete(attrs, "tags")
		delete(attrs, "tags_all")
		out = append(out, model.NormalizedResource{
			ID:         r.ID,
			Type:       r.Type,
			Name:       r.Name,
			Address:    r.Address,
			Region:     r.Region,
			Attributes: attrs,
			Tags:       copyTags(r.Tags),
		})
	}
	return out
}

// FromCloud converts provider cloud resources using the provider normalizer.
func FromCloud(p provider.Provider, raw []provider.CloudResource) []model.NormalizedResource {
	out := make([]model.NormalizedResource, 0, len(raw))
	for _, r := range raw {
		out = append(out, p.Normalize(r))
	}
	return out
}

func copyAttrs(src map[string]any) map[string]any {
	if src == nil {
		return nil
	}
	dst := make(map[string]any, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func copyTags(src map[string]string) map[string]string {
	if src == nil {
		return nil
	}
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}
