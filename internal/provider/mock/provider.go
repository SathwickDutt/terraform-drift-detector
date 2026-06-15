package mock

import (
	"context"
	"fmt"

	"github.com/sathwick/terraform-drift-detector/internal/model"
	"github.com/sathwick/terraform-drift-detector/internal/provider"
)

// Provider is an in-memory provider for tests.
type Provider struct {
	Resources map[string]provider.CloudResource
}

// NewProvider creates a mock provider indexed by type:id.
func NewProvider(resources []provider.CloudResource) *Provider {
	m := make(map[string]provider.CloudResource, len(resources))
	for _, r := range resources {
		m[key(r.Type, r.ID)] = r
	}
	return &Provider{Resources: m}
}

func key(typ, id string) string { return typ + ":" + id }

func (p *Provider) Name() string { return "mock" }

func (p *Provider) SupportedTypes() []string {
	types := make(map[string]struct{})
	for k := range p.Resources {
		parts := splitKey(k)
		if len(parts) == 2 {
			types[parts[0]] = struct{}{}
		}
	}
	out := make([]string, 0, len(types))
	for t := range types {
		out = append(out, t)
	}
	return out
}

func splitKey(k string) []string {
	for i := 0; i < len(k); i++ {
		if k[i] == ':' {
			return []string{k[:i], k[i+1:]}
		}
	}
	return []string{k}
}

func (p *Provider) GetHandler(resourceType string) (provider.ResourceHandler, bool) {
	return nil, false
}

func (p *Provider) Fetch(ctx context.Context, refs []provider.ResourceRef) ([]provider.CloudResource, error) {
	out := make([]provider.CloudResource, 0, len(refs))
	for _, ref := range refs {
		r, ok := p.Resources[key(ref.Type, ref.ID)]
		if !ok {
			return nil, fmt.Errorf("resource not found: %s", key(ref.Type, ref.ID))
		}
		r.Address = ref.Address
		r.Name = ref.Name
		out = append(out, r)
	}
	return out, nil
}

func (p *Provider) Normalize(raw provider.CloudResource) model.NormalizedResource {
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

func (p *Provider) ListExtra(ctx context.Context, resourceType string, region string, knownIDs map[string]struct{}) ([]provider.CloudResource, error) {
	var extras []provider.CloudResource
	for k, r := range p.Resources {
		parts := splitKey(k)
		if len(parts) != 2 || parts[0] != resourceType {
			continue
		}
		if _, ok := knownIDs[parts[1]]; !ok {
			extras = append(extras, r)
		}
	}
	return extras, nil
}
