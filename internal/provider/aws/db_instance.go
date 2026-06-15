package aws

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rds"

	"github.com/sathwick/terraform-drift-detector/internal/model"
	"github.com/sathwick/terraform-drift-detector/internal/provider"
)

type dbInstanceHandler struct {
	p *Provider
}

func newDBInstanceHandler(p *Provider) provider.ResourceHandler {
	return &dbInstanceHandler{p: p}
}

func (h *dbInstanceHandler) Type() string { return "aws_db_instance" }

func (h *dbInstanceHandler) ComparableAttributes() []string {
	return []string{"instance_class", "engine", "allocated_storage", "db_name"}
}

func (h *dbInstanceHandler) IgnoreAttributes() []string { return []string{"arn", "endpoint"} }

func (h *dbInstanceHandler) Fetch(ctx context.Context, id, region string) (provider.CloudResource, error) {
	clients, err := h.p.clients(ctx, region)
	if err != nil {
		return provider.CloudResource{}, err
	}
	out, err := clients.RDS.DescribeDBInstances(ctx, &rds.DescribeDBInstancesInput{
		DBInstanceIdentifier: aws.String(id),
	})
	if err != nil {
		return provider.CloudResource{}, err
	}
	if len(out.DBInstances) == 0 {
		return provider.CloudResource{}, fmt.Errorf("db instance %s not found", id)
	}
	db := out.DBInstances[0]
	tags := make(map[string]string)
	tagOut, err := clients.RDS.ListTagsForResource(ctx, &rds.ListTagsForResourceInput{
		ResourceName: db.DBInstanceArn,
	})
	if err == nil {
		for _, t := range tagOut.TagList {
			tags[aws.ToString(t.Key)] = aws.ToString(t.Value)
		}
	}
	return provider.CloudResource{
		Type:   h.Type(),
		ID:     id,
		Region: region,
		Attributes: map[string]any{
			"id":                id,
			"instance_class":    aws.ToString(db.DBInstanceClass),
			"engine":            aws.ToString(db.Engine),
			"allocated_storage": aws.ToInt32(db.AllocatedStorage),
			"db_name":           aws.ToString(db.DBName),
		},
		Tags: tags,
	}, nil
}

func (h *dbInstanceHandler) Normalize(raw provider.CloudResource) model.NormalizedResource {
	return normalizeBase(raw)
}

func (h *dbInstanceHandler) List(ctx context.Context, region string) ([]provider.CloudResource, error) {
	clients, err := h.p.clients(ctx, region)
	if err != nil {
		return nil, err
	}
	out, err := clients.RDS.DescribeDBInstances(ctx, &rds.DescribeDBInstancesInput{})
	if err != nil {
		return nil, err
	}
	var resources []provider.CloudResource
	for _, db := range out.DBInstances {
		id := aws.ToString(db.DBInstanceIdentifier)
		raw, err := h.Fetch(ctx, id, region)
		if err != nil {
			continue
		}
		resources = append(resources, raw)
	}
	return resources, nil
}
