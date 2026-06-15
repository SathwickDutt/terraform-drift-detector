package provider

import (
	"context"
	"fmt"

	"github.com/sathwick/terraform-drift-detector/internal/model"
)

// ResourceRef identifies a resource to fetch from the cloud.
type ResourceRef struct {
	Type    string
	ID      string
	Region  string
	Address string
	Name    string
}

// CloudResource is raw provider-specific data before normalization.
type CloudResource struct {
	Type       string
	ID         string
	Region     string
	Address    string
	Name       string
	Attributes map[string]any
	Tags       map[string]string
}

// ResourceHandler fetches and normalizes a single resource type.
type ResourceHandler interface {
	Type() string
	Fetch(ctx context.Context, id string, region string) (CloudResource, error)
	Normalize(raw CloudResource) model.NormalizedResource
	ComparableAttributes() []string
	IgnoreAttributes() []string
}

// Provider fetches live cloud resources and normalizes them.
type Provider interface {
	Name() string
	SupportedTypes() []string
	Fetch(ctx context.Context, refs []ResourceRef) ([]CloudResource, error)
	Normalize(raw CloudResource) model.NormalizedResource
	GetHandler(resourceType string) (ResourceHandler, bool)
	ListExtra(ctx context.Context, resourceType string, region string, knownIDs map[string]struct{}) ([]CloudResource, error)
}

// Registry holds registered cloud providers.
type Registry struct {
	providers map[string]Provider
}

// NewRegistry creates an empty provider registry.
func NewRegistry() *Registry {
	return &Registry{providers: make(map[string]Provider)}
}

// Register adds a provider to the registry.
func (r *Registry) Register(p Provider) {
	r.providers[p.Name()] = p
}

// Get returns a provider by name.
func (r *Registry) Get(name string) (Provider, error) {
	p, ok := r.providers[name]
	if !ok {
		return nil, fmt.Errorf("provider %q not registered", name)
	}
	return p, nil
}

// List returns all registered provider names.
func (r *Registry) List() []string {
	names := make([]string, 0, len(r.providers))
	for n := range r.providers {
		names = append(names, n)
	}
	return names
}
