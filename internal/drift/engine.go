package drift

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/sathwick/terraform-drift-detector/internal/model"
	"github.com/sathwick/terraform-drift-detector/internal/provider"
)

// Options configures drift detection behavior.
type Options struct {
	DetectExtra        bool
	IgnoreAttributes   map[string][]string
	SeverityRules      map[string]string
	DefaultSeverity    string
}

// DefaultOptions returns sensible defaults.
func DefaultOptions() Options {
	return Options{
		DetectExtra:     false,
		DefaultSeverity: model.SeverityWarning,
		SeverityRules: map[string]string{
			"instance_type": model.SeverityCritical,
			"cidr_block":    model.SeverityCritical,
		},
	}
}

// Engine compares expected (state) vs actual (cloud) resources.
type Engine struct {
	opts Options
}

// NewEngine creates a drift engine.
func NewEngine(opts Options) *Engine {
	return &Engine{opts: opts}
}

// Compare produces a drift report from expected and actual normalized resources.
func (e *Engine) Compare(scanID, providerName, stateSource string, expected, actual []model.NormalizedResource, started time.Time) model.DriftReport {
	actualByKey := indexByKey(actual)
	seenActual := make(map[string]struct{})

	var items []model.DriftItem

	for _, exp := range expected {
		key := resourceKey(exp.Type, exp.ID)
		act, found := actualByKey[key]
		if !found {
			items = append(items, model.DriftItem{
				Kind:         model.DriftMissing,
				ResourceType: exp.Type,
				ResourceID:   exp.ID,
				Address:      exp.Address,
				Severity:     model.SeverityCritical,
			})
			continue
		}
		seenActual[key] = struct{}{}
		items = append(items, e.compareResource(exp, act)...)
	}

	if e.opts.DetectExtra {
		for _, act := range actual {
			key := resourceKey(act.Type, act.ID)
			if _, ok := seenActual[key]; ok {
				continue
			}
			items = append(items, model.DriftItem{
				Kind:         model.DriftExtra,
				ResourceType: act.Type,
				ResourceID:   act.ID,
				Address:      act.Address,
				Severity:     model.SeverityWarning,
			})
		}
	}

	summary := summarize(items)
	return model.DriftReport{
		ReportVersion:    model.ReportVersion,
		ScanID:           scanID,
		Timestamp:        started,
		Provider:         providerName,
		StateSource:      stateSource,
		Summary:          summary,
		Items:            items,
		ResourcesScanned: len(expected),
		Duration:         time.Since(started).String(),
	}
}

func (e *Engine) compareResource(exp, act model.NormalizedResource) []model.DriftItem {
	var items []model.DriftItem
	handler := typeConfig(exp.Type)

	compareKeys := handler.ComparableAttributes
	if len(compareKeys) == 0 {
		compareKeys = keysExcept(exp.Attributes, handler.IgnoreAttributes)
	}

	for _, field := range compareKeys {
		expVal, expOk := exp.Attributes[field]
		actVal, actOk := act.Attributes[field]
		if !expOk && !actOk {
			continue
		}
		if !valuesEqual(expVal, actVal) {
			items = append(items, model.DriftItem{
				Kind:         model.DriftModified,
				ResourceType: exp.Type,
				ResourceID:   exp.ID,
				Address:      exp.Address,
				Field:        field,
				Expected:     expVal,
				Actual:       actVal,
				Severity:     e.severity(exp.Type, field),
			})
		}
	}

	tagDrifts := compareTags(exp, act)
	items = append(items, tagDrifts...)
	return items
}

func compareTags(exp, act model.NormalizedResource) []model.DriftItem {
	var items []model.DriftItem
	allKeys := make(map[string]struct{})
	for k := range exp.Tags {
		allKeys[k] = struct{}{}
	}
	for k := range act.Tags {
		allKeys[k] = struct{}{}
	}

	for k := range allKeys {
		ev, eok := exp.Tags[k]
		av, aok := act.Tags[k]
		if eok && aok && ev == av {
			continue
		}
		if !eok && aok {
			items = append(items, model.DriftItem{
				Kind:         model.DriftTagChange,
				ResourceType: exp.Type,
				ResourceID:   exp.ID,
				Address:      exp.Address,
				Field:        "tag:" + k,
				Expected:     nil,
				Actual:       av,
				Severity:     model.SeverityWarning,
			})
			continue
		}
		if eok && !aok {
			items = append(items, model.DriftItem{
				Kind:         model.DriftTagChange,
				ResourceType: exp.Type,
				ResourceID:   exp.ID,
				Address:      exp.Address,
				Field:        "tag:" + k,
				Expected:     ev,
				Actual:       nil,
				Severity:     model.SeverityWarning,
			})
			continue
		}
		if ev != av {
			items = append(items, model.DriftItem{
				Kind:         model.DriftTagChange,
				ResourceType: exp.Type,
				ResourceID:   exp.ID,
				Address:      exp.Address,
				Field:        "tag:" + k,
				Expected:     ev,
				Actual:       av,
				Severity:     model.SeverityWarning,
			})
		}
	}
	return items
}

func (e *Engine) severity(resourceType, field string) string {
	if s, ok := e.opts.SeverityRules[resourceType+"."+field]; ok {
		return s
	}
	if s, ok := e.opts.SeverityRules[field]; ok {
		return s
	}
	if custom, ok := e.opts.IgnoreAttributes[resourceType]; ok {
		for _, ig := range custom {
			if ig == field {
				return model.SeverityInfo
			}
		}
	}
	return e.opts.DefaultSeverity
}

func indexByKey(resources []model.NormalizedResource) map[string]model.NormalizedResource {
	m := make(map[string]model.NormalizedResource, len(resources))
	for _, r := range resources {
		m[resourceKey(r.Type, r.ID)] = r
	}
	return m
}

func resourceKey(typ, id string) string {
	return typ + ":" + id
}

func summarize(items []model.DriftItem) model.DriftSummary {
	s := model.DriftSummary{TotalDrifts: len(items)}
	for _, it := range items {
		switch it.Kind {
		case model.DriftMissing:
			s.Missing++
		case model.DriftExtra:
			s.Extra++
		case model.DriftModified:
			s.Modified++
		case model.DriftTagChange:
			s.TagChanges++
		}
	}
	return s
}

func keysExcept(attrs map[string]any, ignore []string) []string {
	igSet := make(map[string]struct{}, len(ignore))
	for _, k := range ignore {
		igSet[k] = struct{}{}
	}
	defaultIgnore := map[string]struct{}{
		"id": {}, "arn": {}, "tags": {}, "tags_all": {},
		"owner_id": {}, "requester_id": {},
	}
	var keys []string
	for k := range attrs {
		if _, ok := igSet[k]; ok {
			continue
		}
		if _, ok := defaultIgnore[k]; ok {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func valuesEqual(a, b any) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}

	aNorm := normalizeValue(a)
	bNorm := normalizeValue(b)

	if reflect.DeepEqual(aNorm, bNorm) {
		return true
	}

	aJSON, errA := json.Marshal(aNorm)
	bJSON, errB := json.Marshal(bNorm)
	if errA == nil && errB == nil {
		return string(aJSON) == string(bJSON)
	}
	return false
}

func normalizeValue(v any) any {
	switch val := v.(type) {
	case []any:
		strs := make([]string, 0, len(val))
		for _, item := range val {
			strs = append(strs, fmt.Sprint(item))
		}
		sort.Strings(strs)
		return strs
	case []string:
		cp := append([]string(nil), val...)
		sort.Strings(cp)
		return cp
	case map[string]any:
		return val
	case string:
		return strings.TrimSpace(val)
	default:
		return v
	}
}

// typeConfig holds per-type comparison defaults when no handler is available.
type typeDefaults struct {
	ComparableAttributes []string
	IgnoreAttributes   []string
}

var builtinTypeDefaults = map[string]typeDefaults{
	"aws_instance": {
		ComparableAttributes: []string{"instance_type", "ami", "subnet_id", "vpc_security_group_ids"},
		IgnoreAttributes:     []string{"arn", "cpu_core_count", "primary_network_interface_id"},
	},
	"aws_s3_bucket": {
		ComparableAttributes: []string{"bucket", "region"},
	},
	"aws_vpc": {
		ComparableAttributes: []string{"cidr_block", "enable_dns_hostnames", "enable_dns_support"},
	},
	"aws_subnet": {
		ComparableAttributes: []string{"cidr_block", "availability_zone", "vpc_id"},
	},
	"aws_security_group": {
		ComparableAttributes: []string{"name", "description", "vpc_id", "ingress", "egress"},
	},
	"aws_iam_role": {
		ComparableAttributes: []string{"name", "assume_role_policy"},
	},
	"aws_db_instance": {
		ComparableAttributes: []string{"instance_class", "engine", "allocated_storage", "db_name"},
	},
}

func typeConfig(typ string) typeDefaults {
	if cfg, ok := builtinTypeDefaults[typ]; ok {
		return cfg
	}
	return typeDefaults{}
}

// BuildRefs converts state resources to provider fetch refs.
func BuildRefs(resources []model.NormalizedResource) []provider.ResourceRef {
	refs := make([]provider.ResourceRef, 0, len(resources))
	for _, r := range resources {
		refs = append(refs, provider.ResourceRef{
			Type:    r.Type,
			ID:      r.ID,
			Region:  r.Region,
			Address: r.Address,
			Name:    r.Name,
		})
	}
	return refs
}
