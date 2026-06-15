package report_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sathwick/terraform-drift-detector/internal/model"
	"github.com/sathwick/terraform-drift-detector/internal/report"
)

func TestWriteJSON(t *testing.T) {
	rep := model.DriftReport{
		ReportVersion: model.ReportVersion,
		ScanID:        "scan-1",
		Timestamp:     time.Now().UTC(),
		Provider:      "mock",
		StateSource:   "test.tfstate",
		Summary:       model.DriftSummary{TotalDrifts: 1, Modified: 1},
		Items: []model.DriftItem{{
			Kind:         model.DriftModified,
			ResourceType: "aws_instance",
			ResourceID:   "i-123",
			Field:        "instance_type",
			Expected:     "t3.micro",
			Actual:       "t3.small",
			Severity:     model.SeverityCritical,
		}},
	}
	var buf bytes.Buffer
	require.NoError(t, report.WriteJSON(&buf, rep))
	var decoded model.DriftReport
	require.NoError(t, json.Unmarshal(buf.Bytes(), &decoded))
	assert.Equal(t, 1, decoded.Summary.Modified)
}

func TestWriteCLI(t *testing.T) {
	rep := model.DriftReport{
		ScanID:      "scan-1",
		Provider:    "mock",
		StateSource: "test.tfstate",
		Summary:     model.DriftSummary{TotalDrifts: 0},
	}
	var buf bytes.Buffer
	require.NoError(t, report.WriteCLI(&buf, rep, false))
	assert.True(t, strings.Contains(buf.String(), "No drift detected"))
}
