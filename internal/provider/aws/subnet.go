package aws

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"

	"github.com/sathwick/terraform-drift-detector/internal/model"
	"github.com/sathwick/terraform-drift-detector/internal/provider"
)

type subnetHandler struct {
	p *Provider
}

func newSubnetHandler(p *Provider) provider.ResourceHandler {
	return &subnetHandler{p: p}
}

func (h *subnetHandler) Type() string { return "aws_subnet" }

func (h *subnetHandler) ComparableAttributes() []string {
	return []string{"cidr_block", "availability_zone", "vpc_id"}
}

func (h *subnetHandler) IgnoreAttributes() []string { return []string{"arn"} }

func (h *subnetHandler) Fetch(ctx context.Context, id, region string) (provider.CloudResource, error) {
	clients, err := h.p.clients(ctx, region)
	if err != nil {
		return provider.CloudResource{}, err
	}
	out, err := clients.EC2.DescribeSubnets(ctx, &ec2.DescribeSubnetsInput{
		SubnetIds: []string{id},
	})
	if err != nil {
		return provider.CloudResource{}, err
	}
	if len(out.Subnets) == 0 {
		return provider.CloudResource{}, fmt.Errorf("subnet %s not found", id)
	}
	sn := out.Subnets[0]
	return provider.CloudResource{
		Type:   h.Type(),
		ID:     id,
		Region: region,
		Attributes: map[string]any{
			"id":                id,
			"cidr_block":        aws.ToString(sn.CidrBlock),
			"availability_zone": aws.ToString(sn.AvailabilityZone),
			"vpc_id":            aws.ToString(sn.VpcId),
		},
		Tags: ec2TagsToMap(sn.Tags),
	}, nil
}

func (h *subnetHandler) Normalize(raw provider.CloudResource) model.NormalizedResource {
	return normalizeBase(raw)
}

func (h *subnetHandler) List(ctx context.Context, region string) ([]provider.CloudResource, error) {
	clients, err := h.p.clients(ctx, region)
	if err != nil {
		return nil, err
	}
	out, err := clients.EC2.DescribeSubnets(ctx, &ec2.DescribeSubnetsInput{})
	if err != nil {
		return nil, err
	}
	var resources []provider.CloudResource
	for _, sn := range out.Subnets {
		id := aws.ToString(sn.SubnetId)
		raw, err := h.Fetch(ctx, id, region)
		if err != nil {
			continue
		}
		resources = append(resources, raw)
	}
	return resources, nil
}
