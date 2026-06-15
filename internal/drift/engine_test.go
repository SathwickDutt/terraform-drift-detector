package drift_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sathwick/terraform-drift-detector/internal/drift"
	"github.com/sathwick/terraform-drift-detector/internal/model"
)

func TestEngine_Compare_NoDrift(t *testing.T) {
	engine := drift.NewEngine(drift.DefaultOptions())
	expected := []model.NormalizedResource{
		{
			ID:      "i-123",
			Type:    "aws_instance",
			Address: "aws_instance.web",
			Attributes: map[string]any{
				"instance_type": "t3.micro",
				"ami":           "ami-abc",
			},
			Tags: map[string]string{"Name": "web"},
		},
	}
	actual := []model.NormalizedResource{
		{
			ID:      "i-123",
			Type:    "aws_instance",
			Address: "aws_instance.web",
			Attributes: map[string]any{
				"instance_type": "t3.micro",
				"ami":           "ami-abc",
			},
			Tags: map[string]string{"Name": "web"},
		},
	}
	report := engine.Compare("scan-1", "mock", "state.tfstate", expected, actual, time.Now())
	assert.Equal(t, 0, report.Summary.TotalDrifts)
}

func TestEngine_Compare_Missing(t *testing.T) {
	engine := drift.NewEngine(drift.DefaultOptions())
	expected := []model.NormalizedResource{{ID: "i-123", Type: "aws_instance", Address: "aws_instance.web"}}
	actual := []model.NormalizedResource{}
	report := engine.Compare("scan-1", "mock", "state.tfstate", expected, actual, time.Now())
	require.Len(t, report.Items, 1)
	assert.Equal(t, model.DriftMissing, report.Items[0].Kind)
	assert.Equal(t, 1, report.Summary.Missing)
}

func TestEngine_Compare_Modified(t *testing.T) {
	engine := drift.NewEngine(drift.DefaultOptions())
	expected := []model.NormalizedResource{{
		ID: "i-123", Type: "aws_instance", Address: "aws_instance.web",
		Attributes: map[string]any{"instance_type": "t3.micro"},
	}}
	actual := []model.NormalizedResource{{
		ID: "i-123", Type: "aws_instance", Address: "aws_instance.web",
		Attributes: map[string]any{"instance_type": "t3.small"},
	}}
	report := engine.Compare("scan-1", "mock", "state.tfstate", expected, actual, time.Now())
	require.Len(t, report.Items, 1)
	assert.Equal(t, model.DriftModified, report.Items[0].Kind)
	assert.Equal(t, model.SeverityCritical, report.Items[0].Severity)
}

func TestEngine_Compare_TagChange(t *testing.T) {
	engine := drift.NewEngine(drift.DefaultOptions())
	expected := []model.NormalizedResource{{
		ID: "i-123", Type: "aws_instance", Address: "aws_instance.web",
		Attributes: map[string]any{"instance_type": "t3.micro"},
		Tags:       map[string]string{"Environment": "staging"},
	}}
	actual := []model.NormalizedResource{{
		ID: "i-123", Type: "aws_instance", Address: "aws_instance.web",
		Attributes: map[string]any{"instance_type": "t3.micro"},
		Tags:       map[string]string{"Environment": "prod"},
	}}
	report := engine.Compare("scan-1", "mock", "state.tfstate", expected, actual, time.Now())
	require.Len(t, report.Items, 1)
	assert.Equal(t, model.DriftTagChange, report.Items[0].Kind)
}

func TestEngine_Compare_Extra(t *testing.T) {
	opts := drift.DefaultOptions()
	opts.DetectExtra = true
	engine := drift.NewEngine(opts)
	expected := []model.NormalizedResource{{ID: "i-123", Type: "aws_instance", Address: "aws_instance.web"}}
	actual := []model.NormalizedResource{
		{ID: "i-123", Type: "aws_instance", Address: "aws_instance.web"},
		{ID: "i-999", Type: "aws_instance", Address: ""},
	}
	report := engine.Compare("scan-1", "mock", "state.tfstate", expected, actual, time.Now())
	require.Len(t, report.Items, 1)
	assert.Equal(t, model.DriftExtra, report.Items[0].Kind)
}
