package aws

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"

	"github.com/sathwick/terraform-drift-detector/internal/model"
	"github.com/sathwick/terraform-drift-detector/internal/provider"
)

type vpcHandler struct {
	p *Provider
}

func newVPCHandler(p *Provider) provider.ResourceHandler {
	return &vpcHandler{p: p}
}

func (h *vpcHandler) Type() string { return "aws_vpc" }

func (h *vpcHandler) ComparableAttributes() []string {
	return []string{"cidr_block", "enable_dns_hostnames", "enable_dns_support"}
}

func (h *vpcHandler) IgnoreAttributes() []string { return []string{"arn", "owner_id"} }

func (h *vpcHandler) Fetch(ctx context.Context, id, region string) (provider.CloudResource, error) {
	clients, err := h.p.clients(ctx, region)
	if err != nil {
		return provider.CloudResource{}, err
	}
	out, err := clients.EC2.DescribeVpcs(ctx, &ec2.DescribeVpcsInput{
		VpcIds: []string{id},
	})
	if err != nil {
		return provider.CloudResource{}, err
	}
	if len(out.Vpcs) == 0 {
		return provider.CloudResource{}, fmt.Errorf("vpc %s not found", id)
	}
	vpc := out.Vpcs[0]
	attrs := map[string]any{
		"id":         id,
		"cidr_block": aws.ToString(vpc.CidrBlock),
	}
	attrOut, err := clients.EC2.DescribeVpcAttribute(ctx, &ec2.DescribeVpcAttributeInput{
		VpcId:     aws.String(id),
		Attribute: "enableDnsHostnames",
	})
	if err == nil && attrOut.EnableDnsHostnames != nil {
		attrs["enable_dns_hostnames"] = aws.ToBool(attrOut.EnableDnsHostnames.Value)
	}
	attrOut2, err := clients.EC2.DescribeVpcAttribute(ctx, &ec2.DescribeVpcAttributeInput{
		VpcId:     aws.String(id),
		Attribute: "enableDnsSupport",
	})
	if err == nil && attrOut2.EnableDnsSupport != nil {
		attrs["enable_dns_support"] = aws.ToBool(attrOut2.EnableDnsSupport.Value)
	}
	return provider.CloudResource{
		Type:       h.Type(),
		ID:         id,
		Region:     region,
		Attributes: attrs,
		Tags:       ec2TagsToMap(vpc.Tags),
	}, nil
}

func (h *vpcHandler) Normalize(raw provider.CloudResource) model.NormalizedResource {
	return normalizeBase(raw)
}

func (h *vpcHandler) List(ctx context.Context, region string) ([]provider.CloudResource, error) {
	clients, err := h.p.clients(ctx, region)
	if err != nil {
		return nil, err
	}
	out, err := clients.EC2.DescribeVpcs(ctx, &ec2.DescribeVpcsInput{})
	if err != nil {
		return nil, err
	}
	var resources []provider.CloudResource
	for _, vpc := range out.Vpcs {
		id := aws.ToString(vpc.VpcId)
		raw, err := h.Fetch(ctx, id, region)
		if err != nil {
			continue
		}
		resources = append(resources, raw)
	}
	return resources, nil
}
