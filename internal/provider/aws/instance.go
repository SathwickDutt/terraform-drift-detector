package aws

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"

	"github.com/sathwick/terraform-drift-detector/internal/model"
	"github.com/sathwick/terraform-drift-detector/internal/provider"
)

type instanceHandler struct {
	p *Provider
}

func newInstanceHandler(p *Provider) provider.ResourceHandler {
	return &instanceHandler{p: p}
}

func (h *instanceHandler) Type() string { return "aws_instance" }

func (h *instanceHandler) ComparableAttributes() []string {
	return []string{"instance_type", "ami", "subnet_id", "vpc_security_group_ids"}
}

func (h *instanceHandler) IgnoreAttributes() []string {
	return []string{"arn", "cpu_core_count", "primary_network_interface_id"}
}

func (h *instanceHandler) Fetch(ctx context.Context, id, region string) (provider.CloudResource, error) {
	clients, err := h.p.clients(ctx, region)
	if err != nil {
		return provider.CloudResource{}, err
	}
	out, err := clients.EC2.DescribeInstances(ctx, &ec2.DescribeInstancesInput{
		InstanceIds: []string{id},
	})
	if err != nil {
		return provider.CloudResource{}, err
	}
	if len(out.Reservations) == 0 || len(out.Reservations[0].Instances) == 0 {
		return provider.CloudResource{}, fmt.Errorf("instance %s not found", id)
	}
	inst := out.Reservations[0].Instances[0]
	sgIDs := make([]string, 0, len(inst.SecurityGroups))
	for _, sg := range inst.SecurityGroups {
		sgIDs = append(sgIDs, aws.ToString(sg.GroupId))
	}
	tags := ec2TagsToMap(inst.Tags)
	return provider.CloudResource{
		Type:   h.Type(),
		ID:     id,
		Region: region,
		Attributes: map[string]any{
			"id":                      id,
			"instance_type":           string(inst.InstanceType),
			"ami":                     aws.ToString(inst.ImageId),
			"subnet_id":               aws.ToString(inst.SubnetId),
			"vpc_security_group_ids":  sortStringSlice(sgIDs),
		},
		Tags: tags,
	}, nil
}

func (h *instanceHandler) Normalize(raw provider.CloudResource) model.NormalizedResource {
	return normalizeBase(raw)
}

func (h *instanceHandler) List(ctx context.Context, region string) ([]provider.CloudResource, error) {
	clients, err := h.p.clients(ctx, region)
	if err != nil {
		return nil, err
	}
	out, err := clients.EC2.DescribeInstances(ctx, &ec2.DescribeInstancesInput{})
	if err != nil {
		return nil, err
	}
	var resources []provider.CloudResource
	for _, res := range out.Reservations {
		for _, inst := range res.Instances {
			id := aws.ToString(inst.InstanceId)
			raw, err := h.Fetch(ctx, id, region)
			if err != nil {
				continue
			}
			resources = append(resources, raw)
		}
	}
	return resources, nil
}

func ec2TagsToMap(tags []types.Tag) map[string]string {
	m := make(map[string]string, len(tags))
	for _, t := range tags {
		m[aws.ToString(t.Key)] = aws.ToString(t.Value)
	}
	return m
}
