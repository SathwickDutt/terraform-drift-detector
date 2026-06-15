package aws

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/sathwick/terraform-drift-detector/internal/model"
	"github.com/sathwick/terraform-drift-detector/internal/provider"
)

type s3BucketHandler struct {
	p *Provider
}

func newS3BucketHandler(p *Provider) provider.ResourceHandler {
	return &s3BucketHandler{p: p}
}

func (h *s3BucketHandler) Type() string { return "aws_s3_bucket" }

func (h *s3BucketHandler) ComparableAttributes() []string {
	return []string{"bucket", "region"}
}

func (h *s3BucketHandler) IgnoreAttributes() []string { return nil }

func (h *s3BucketHandler) Fetch(ctx context.Context, id, region string) (provider.CloudResource, error) {
	clients, err := h.p.clients(ctx, region)
	if err != nil {
		return provider.CloudResource{}, err
	}
	bucket := id
	_, err = clients.S3.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(bucket)})
	if err != nil {
		return provider.CloudResource{}, fmt.Errorf("bucket %s not found: %w", bucket, err)
	}
	tags := make(map[string]string)
	tagOut, err := clients.S3.GetBucketTagging(ctx, &s3.GetBucketTaggingInput{Bucket: aws.String(bucket)})
	if err == nil {
		for _, t := range tagOut.TagSet {
			tags[aws.ToString(t.Key)] = aws.ToString(t.Value)
		}
	}
	locOut, _ := clients.S3.GetBucketLocation(ctx, &s3.GetBucketLocationInput{Bucket: aws.String(bucket)})
	bucketRegion := string(locOut.LocationConstraint)
	if bucketRegion == "" {
		bucketRegion = "us-east-1"
	}
	return provider.CloudResource{
		Type:   h.Type(),
		ID:     bucket,
		Region: bucketRegion,
		Attributes: map[string]any{
			"bucket": bucket,
			"region": bucketRegion,
		},
		Tags: tags,
	}, nil
}

func (h *s3BucketHandler) Normalize(raw provider.CloudResource) model.NormalizedResource {
	return normalizeBase(raw)
}

func (h *s3BucketHandler) List(ctx context.Context, region string) ([]provider.CloudResource, error) {
	clients, err := h.p.clients(ctx, region)
	if err != nil {
		return nil, err
	}
	out, err := clients.S3.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		return nil, err
	}
	var resources []provider.CloudResource
	for _, b := range out.Buckets {
		name := aws.ToString(b.Name)
		raw, err := h.Fetch(ctx, name, region)
		if err != nil {
			continue
		}
		resources = append(resources, raw)
	}
	return resources, nil
}
