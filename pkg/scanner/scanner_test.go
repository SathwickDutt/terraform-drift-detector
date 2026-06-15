package scanner_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sathwick/terraform-drift-detector/internal/model"
	"github.com/sathwick/terraform-drift-detector/internal/provider"
	"github.com/sathwick/terraform-drift-detector/internal/provider/mock"
	"github.com/sathwick/terraform-drift-detector/pkg/scanner"
)

func TestScanner_Scan_WithMockProvider(t *testing.T) {
	statePath := filepath.Join("..", "..", "test", "fixtures", "state", "sample.tfstate")

	mockProv := mock.NewProvider([]provider.CloudResource{
		{
			Type: "aws_instance", ID: "i-0123456789abcdef0", Region: "us-east-1",
			Attributes: map[string]any{
				"instance_type":          "t3.small",
				"ami":                    "ami-12345678",
				"subnet_id":              "subnet-abc123",
				"vpc_security_group_ids": []string{"sg-11111111"},
			},
			Tags: map[string]string{"Name": "web-server", "Environment": "staging"},
		},
		{
			Type: "aws_vpc", ID: "vpc-0abc123", Region: "us-east-1",
			Attributes: map[string]any{
				"cidr_block":           "10.0.0.0/16",
				"enable_dns_hostnames": true,
				"enable_dns_support":   true,
			},
			Tags: map[string]string{"Name": "main-vpc"},
		},
		{
			Type: "aws_s3_bucket", ID: "my-app-logs", Region: "us-east-1",
			Attributes: map[string]any{"bucket": "my-app-logs", "region": "us-east-1"},
			Tags:       map[string]string{"Environment": "prod"},
		},
	})

	reg := provider.NewRegistry()
	reg.Register(mockProv)
	s := scanner.New(reg)

	rep, err := s.Scan(context.Background(), scanner.ScanRequest{
		StatePath: statePath,
		Provider:  "mock",
	})
	require.NoError(t, err)
	assert.Equal(t, 3, rep.ResourcesScanned)
	assert.GreaterOrEqual(t, rep.Summary.TotalDrifts, 2)

	var hasInstanceDrift, hasTagDrift bool
	for _, item := range rep.Items {
		if item.Kind == model.DriftModified && item.Field == "instance_type" {
			hasInstanceDrift = true
		}
		if item.Kind == model.DriftTagChange && item.ResourceType == "aws_s3_bucket" {
			hasTagDrift = true
		}
	}
	assert.True(t, hasInstanceDrift, "expected instance_type drift")
	assert.True(t, hasTagDrift, "expected s3 tag drift")
}
