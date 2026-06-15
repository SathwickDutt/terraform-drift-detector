package aws

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"golang.org/x/sync/errgroup"

	"github.com/sathwick/terraform-drift-detector/internal/model"
	"github.com/sathwick/terraform-drift-detector/internal/provider"
)

// Provider implements the cloud provider interface for AWS.
type Provider struct {
	defaultRegion string
	profile       string
	concurrency   int
	handlers      map[string]provider.ResourceHandler
	loadConfig    func(ctx context.Context, region string) (aws.Config, error)
}

// Option configures the AWS provider.
type Option func(*Provider)

// WithProfile sets the AWS profile.
func WithProfile(profile string) Option {
	return func(p *Provider) { p.profile = profile }
}

// WithDefaultRegion sets the fallback region.
func WithDefaultRegion(region string) Option {
	return func(p *Provider) { p.defaultRegion = region }
}

// WithConcurrency sets fetch concurrency.
func WithConcurrency(n int) Option {
	return func(p *Provider) { p.concurrency = n }
}

// NewProvider creates an AWS provider with registered handlers.
func NewProvider(opts ...Option) (*Provider, error) {
	p := &Provider{
		defaultRegion: "us-east-1",
		concurrency:   10,
		handlers:      make(map[string]provider.ResourceHandler),
	}
	for _, o := range opts {
		o(p)
	}
	p.loadConfig = p.defaultLoadConfig
	p.registerHandlers()
	return p, nil
}

func (p *Provider) defaultLoadConfig(ctx context.Context, region string) (aws.Config, error) {
	if region == "" {
		region = p.defaultRegion
	}
	var opts []func(*awsconfig.LoadOptions) error
	opts = append(opts, awsconfig.WithRegion(region))
	if p.profile != "" {
		opts = append(opts, awsconfig.WithSharedConfigProfile(p.profile))
	}
	return awsconfig.LoadDefaultConfig(ctx, opts...)
}

func (p *Provider) registerHandlers() {
	handlers := []provider.ResourceHandler{
		newInstanceHandler(p),
		newS3BucketHandler(p),
		newVPCHandler(p),
		newSubnetHandler(p),
		newSecurityGroupHandler(p),
		newIAMRoleHandler(p),
		newDBInstanceHandler(p),
	}
	for _, h := range handlers {
		p.handlers[h.Type()] = h
	}
}

// Name returns the provider name.
func (p *Provider) Name() string { return "aws" }

// SupportedTypes lists handled Terraform resource types.
func (p *Provider) SupportedTypes() []string {
	types := make([]string, 0, len(p.handlers))
	for t := range p.handlers {
		types = append(types, t)
	}
	return types
}

// GetHandler returns a resource handler by type.
func (p *Provider) GetHandler(resourceType string) (provider.ResourceHandler, bool) {
	h, ok := p.handlers[resourceType]
	return h, ok
}

// Fetch retrieves cloud resources for the given refs concurrently.
func (p *Provider) Fetch(ctx context.Context, refs []provider.ResourceRef) ([]provider.CloudResource, error) {
	var results []provider.CloudResource
	var mu sync.Mutex
	sem := make(chan struct{}, p.concurrency)
	g, ctx := errgroup.WithContext(ctx)

	for _, ref := range refs {
		ref := ref
		g.Go(func() error {
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return ctx.Err()
			}
			defer func() { <-sem }()

			h, ok := p.handlers[ref.Type]
			if !ok {
				return fmt.Errorf("unsupported resource type %q", ref.Type)
			}
			region := ref.Region
			if region == "" {
				region = p.defaultRegion
			}
			raw, err := h.Fetch(ctx, ref.ID, region)
			if err != nil {
				if isNotFound(err) {
					return nil
				}
				return fmt.Errorf("fetch %s %s: %w", ref.Type, ref.ID, err)
			}
			raw.Address = ref.Address
			raw.Name = ref.Name
			mu.Lock()
			results = append(results, raw)
			mu.Unlock()
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}
	return results, nil
}

func isNotFound(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "not found")
}

// Normalize converts a cloud resource to the common model.
func (p *Provider) Normalize(raw provider.CloudResource) model.NormalizedResource {
	if h, ok := p.handlers[raw.Type]; ok {
		return h.Normalize(raw)
	}
	return model.NormalizedResource{
		ID:         raw.ID,
		Type:       raw.Type,
		Name:       raw.Name,
		Address:    raw.Address,
		Region:     raw.Region,
		Attributes: raw.Attributes,
		Tags:       raw.Tags,
	}
}

// ListExtra lists cloud resources of a type not in knownIDs.
func (p *Provider) ListExtra(ctx context.Context, resourceType string, region string, knownIDs map[string]struct{}) ([]provider.CloudResource, error) {
	h, ok := p.handlers[resourceType]
	if !ok {
		return nil, nil
	}
	lister, ok := h.(ExtraLister)
	if !ok {
		return nil, nil
	}
	if region == "" {
		region = p.defaultRegion
	}
	all, err := lister.List(ctx, region)
	if err != nil {
		return nil, err
	}
	var extras []provider.CloudResource
	for _, r := range all {
		if _, known := knownIDs[r.ID]; !known {
			extras = append(extras, r)
		}
	}
	return extras, nil
}

// ExtraLister can list all resources of a type in a region.
type ExtraLister interface {
	List(ctx context.Context, region string) ([]provider.CloudResource, error)
}

// Clients holds AWS service clients for a region.
type Clients struct {
	EC2 *ec2.Client
	S3  *s3.Client
	IAM *iam.Client
	RDS *rds.Client
}

func (p *Provider) clients(ctx context.Context, region string) (*Clients, error) {
	cfg, err := p.loadConfig(ctx, region)
	if err != nil {
		return nil, err
	}
	return &Clients{
		EC2: ec2.NewFromConfig(cfg),
		S3:  s3.NewFromConfig(cfg),
		IAM: iam.NewFromConfig(cfg),
		RDS: rds.NewFromConfig(cfg),
	}, nil
}

