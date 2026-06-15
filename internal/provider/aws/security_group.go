package aws

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"

	"github.com/sathwick/terraform-drift-detector/internal/model"
	"github.com/sathwick/terraform-drift-detector/internal/provider"
)

type securityGroupHandler struct {
	p *Provider
}

func newSecurityGroupHandler(p *Provider) provider.ResourceHandler {
	return &securityGroupHandler{p: p}
}

func (h *securityGroupHandler) Type() string { return "aws_security_group" }

func (h *securityGroupHandler) ComparableAttributes() []string {
	return []string{"name", "description", "vpc_id", "ingress", "egress"}
}

func (h *securityGroupHandler) IgnoreAttributes() []string { return []string{"arn", "owner_id"} }

func (h *securityGroupHandler) Fetch(ctx context.Context, id, region string) (provider.CloudResource, error) {
	clients, err := h.p.clients(ctx, region)
	if err != nil {
		return provider.CloudResource{}, err
	}
	out, err := clients.EC2.DescribeSecurityGroups(ctx, &ec2.DescribeSecurityGroupsInput{
		GroupIds: []string{id},
	})
	if err != nil {
		return provider.CloudResource{}, err
	}
	if len(out.SecurityGroups) == 0 {
		return provider.CloudResource{}, fmt.Errorf("security group %s not found", id)
	}
	sg := out.SecurityGroups[0]
	return provider.CloudResource{
		Type:   h.Type(),
		ID:     id,
		Region: region,
		Attributes: map[string]any{
			"id":          id,
			"name":        aws.ToString(sg.GroupName),
			"description": aws.ToString(sg.Description),
			"vpc_id":      aws.ToString(sg.VpcId),
			"ingress":     normalizeRules(sg.IpPermissions),
			"egress":      normalizeRules(sg.IpPermissionsEgress),
		},
		Tags: ec2TagsToMap(sg.Tags),
	}, nil
}

func normalizeRules(perms []types.IpPermission) []map[string]any {
	rules := make([]map[string]any, 0, len(perms))
	for _, p := range perms {
		rule := map[string]any{
			"protocol": aws.ToString(p.IpProtocol),
		}
		if p.FromPort != nil {
			rule["from_port"] = *p.FromPort
		}
		if p.ToPort != nil {
			rule["to_port"] = *p.ToPort
		}
		cidrs := make([]string, 0)
		for _, r := range p.IpRanges {
			cidrs = append(cidrs, aws.ToString(r.CidrIp))
		}
		sort.Strings(cidrs)
		rule["cidr_blocks"] = cidrs
		rules = append(rules, rule)
	}
	sort.Slice(rules, func(i, j int) bool {
		a, _ := json.Marshal(rules[i])
		b, _ := json.Marshal(rules[j])
		return string(a) < string(b)
	})
	return rules
}

func (h *securityGroupHandler) Normalize(raw provider.CloudResource) model.NormalizedResource {
	return normalizeBase(raw)
}

func (h *securityGroupHandler) List(ctx context.Context, region string) ([]provider.CloudResource, error) {
	clients, err := h.p.clients(ctx, region)
	if err != nil {
		return nil, err
	}
	out, err := clients.EC2.DescribeSecurityGroups(ctx, &ec2.DescribeSecurityGroupsInput{})
	if err != nil {
		return nil, err
	}
	var resources []provider.CloudResource
	for _, sg := range out.SecurityGroups {
		id := aws.ToString(sg.GroupId)
		raw, err := h.Fetch(ctx, id, region)
		if err != nil {
			continue
		}
		resources = append(resources, raw)
	}
	return resources, nil
}
