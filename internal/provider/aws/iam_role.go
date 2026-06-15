package aws

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"

	"github.com/sathwick/terraform-drift-detector/internal/model"
	"github.com/sathwick/terraform-drift-detector/internal/provider"
)

type iamRoleHandler struct {
	p *Provider
}

func newIAMRoleHandler(p *Provider) provider.ResourceHandler {
	return &iamRoleHandler{p: p}
}

func (h *iamRoleHandler) Type() string { return "aws_iam_role" }

func (h *iamRoleHandler) ComparableAttributes() []string {
	return []string{"name", "assume_role_policy"}
}

func (h *iamRoleHandler) IgnoreAttributes() []string { return []string{"arn", "unique_id"} }

func (h *iamRoleHandler) Fetch(ctx context.Context, id, region string) (provider.CloudResource, error) {
	clients, err := h.p.clients(ctx, region)
	if err != nil {
		return provider.CloudResource{}, err
	}
	name := id
	if len(name) > 0 && name[:4] == "arn:" {
		parts := splitARN(name)
		if len(parts) > 0 {
			name = parts[len(parts)-1]
		}
	}
	out, err := clients.IAM.GetRole(ctx, &iam.GetRoleInput{RoleName: aws.String(name)})
	if err != nil {
		return provider.CloudResource{}, fmt.Errorf("iam role %s not found: %w", name, err)
	}
	role := out.Role
	tags := make(map[string]string)
	tagOut, err := clients.IAM.ListRoleTags(ctx, &iam.ListRoleTagsInput{RoleName: aws.String(name)})
	if err == nil {
		for _, t := range tagOut.Tags {
			tags[aws.ToString(t.Key)] = aws.ToString(t.Value)
		}
	}
	return provider.CloudResource{
		Type:   h.Type(),
		ID:     name,
		Region: region,
		Attributes: map[string]any{
			"id":                 name,
			"name":               aws.ToString(role.RoleName),
			"assume_role_policy": aws.ToString(role.AssumeRolePolicyDocument),
			"arn":                aws.ToString(role.Arn),
		},
		Tags: tags,
	}, nil
}

func (h *iamRoleHandler) Normalize(raw provider.CloudResource) model.NormalizedResource {
	return normalizeBase(raw)
}

func splitARN(arn string) []string {
	var parts []string
	current := ""
	for _, c := range arn {
		if c == '/' || c == ':' {
			if current != "" {
				parts = append(parts, current)
				current = ""
			}
		} else {
			current += string(c)
		}
	}
	if current != "" {
		parts = append(parts, current)
	}
	return parts
}
