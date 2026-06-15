# Adding a Cloud Provider

This guide explains how to add a new cloud provider to Terraform Drift Detector.

## 1. Implement the Provider Interface

Create `internal/provider/<name>/provider.go`:

```go
type Provider struct { /* clients, config */ }

func (p *Provider) Name() string { return "azure" }
func (p *Provider) SupportedTypes() []string { /* ... */ }
func (p *Provider) Fetch(ctx context.Context, refs []provider.ResourceRef) ([]provider.CloudResource, error)
func (p *Provider) Normalize(raw provider.CloudResource) model.NormalizedResource
func (p *Provider) GetHandler(resourceType string) (provider.ResourceHandler, bool)
func (p *Provider) ListExtra(ctx context.Context, resourceType, region string, knownIDs map[string]struct{}) ([]provider.CloudResource, error)
```

## 2. Add Resource Handlers

Each Terraform resource type needs a handler implementing `provider.ResourceHandler`:

```go
type ResourceHandler interface {
    Type() string
    Fetch(ctx context.Context, id, region string) (CloudResource, error)
    Normalize(raw CloudResource) model.NormalizedResource
    ComparableAttributes() []string
    IgnoreAttributes() []string
}
```

Handlers should:

- Fetch live metadata from the cloud SDK
- Map API responses to `CloudResource.Attributes` and `CloudResource.Tags`
- Define which attributes participate in drift comparison

## 3. Register the Provider

In `cmd/drift-detector/registry.go`:

```go
azureProv, err := azure.NewProvider(/* options */)
reg.Register(azureProv)
```

## 4. Add Drift Defaults (Optional)

Add comparable attribute defaults in `internal/drift/engine.go` `builtinTypeDefaults` for resource types without custom handler metadata.

## 5. Document Supported Resources

Add `docs/<PROVIDER>_RESOURCES.md` listing supported types, compared attributes, and known limitations.

## 6. Tests

- Unit tests with mocked SDK clients
- Integration tests behind `//go:build integration`
- Scanner end-to-end test with a mock provider (see `internal/provider/mock`)

## Checklist

- [ ] Provider implements all interface methods
- [ ] At least one resource handler with Fetch + Normalize
- [ ] Registered in CLI registry
- [ ] Unit tests for handlers
- [ ] Documentation updated
