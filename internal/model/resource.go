package model

import "time"

// NormalizedResource is the cloud-agnostic representation of infrastructure.
type NormalizedResource struct {
	ID           string            `json:"id"`
	Type         string            `json:"type"`
	Name         string            `json:"name"`
	Address      string            `json:"address"`
	Region       string            `json:"region,omitempty"`
	Attributes   map[string]any    `json:"attributes,omitempty"`
	Tags         map[string]string `json:"tags,omitempty"`
	ProviderMeta map[string]any    `json:"provider_meta,omitempty"`
}

// DriftKind categorizes a drift finding.
type DriftKind string

const (
	DriftMissing   DriftKind = "missing"
	DriftExtra     DriftKind = "extra"
	DriftModified  DriftKind = "modified"
	DriftTagChange DriftKind = "tag_change"
)

// Severity levels for drift items.
const (
	SeverityCritical = "critical"
	SeverityWarning  = "warning"
	SeverityInfo     = "info"
)

// DriftItem is a single drift finding.
type DriftItem struct {
	Kind         DriftKind `json:"kind"`
	ResourceType string    `json:"resource_type"`
	ResourceID   string    `json:"resource_id"`
	Address      string    `json:"address,omitempty"`
	Field        string    `json:"field,omitempty"`
	Expected     any       `json:"expected,omitempty"`
	Actual       any       `json:"actual,omitempty"`
	Severity     string    `json:"severity"`
}

// DriftSummary aggregates drift counts.
type DriftSummary struct {
	TotalDrifts int `json:"total_drifts"`
	Missing     int `json:"missing"`
	Extra       int `json:"extra"`
	Modified    int `json:"modified"`
	TagChanges  int `json:"tag_changes"`
}

// DriftReport is the full output of a drift scan.
type DriftReport struct {
	ReportVersion    string       `json:"report_version"`
	ScanID           string       `json:"scan_id"`
	Timestamp        time.Time    `json:"timestamp"`
	Provider         string       `json:"provider"`
	StateSource      string       `json:"state_source"`
	Summary          DriftSummary `json:"summary"`
	Items            []DriftItem  `json:"items"`
	ResourcesScanned int          `json:"resources_scanned"`
	Duration         string       `json:"duration"`
}

const ReportVersion = "1.0"
