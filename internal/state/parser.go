package state

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// Resource represents a resource extracted from Terraform state.
type Resource struct {
	Module   string
	Type     string
	Name     string
	Address  string
	Provider string
	Region   string
	ID       string
	Attributes map[string]any
	Tags       map[string]string
}

// StateFile is the top-level Terraform state JSON structure (v4).
type StateFile struct {
	Version          int              `json:"version"`
	TerraformVersion string           `json:"terraform_version"`
	Resources        []StateResource  `json:"resources"`
}

// StateResource is a resource block in state.
type StateResource struct {
	Module    string         `json:"module"`
	Mode      string         `json:"mode"`
	Type      string         `json:"type"`
	Name      string         `json:"name"`
	Provider  string         `json:"provider"`
	Instances []StateInstance `json:"instances"`
}

// StateInstance holds attribute values for one resource instance.
type StateInstance struct {
	Attributes map[string]any `json:"attributes"`
}

// Parser reads Terraform state files.
type Parser struct{}

// NewParser returns a state parser.
func NewParser() *Parser {
	return &Parser{}
}

// ParseFile reads and parses a Terraform state file from disk.
func (p *Parser) ParseFile(path string) ([]Resource, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open state file: %w", err)
	}
	defer f.Close()
	return p.Parse(f, path)
}

// Parse reads Terraform state JSON from a reader.
func (p *Parser) Parse(r io.Reader, source string) ([]Resource, error) {
	var sf StateFile
	if err := json.NewDecoder(r).Decode(&sf); err != nil {
		return nil, fmt.Errorf("decode state JSON: %w", err)
	}
	return p.extractResources(&sf)
}

func (p *Parser) extractResources(sf *StateFile) ([]Resource, error) {
	var out []Resource
	for _, sr := range sf.Resources {
		if sr.Mode != "managed" {
			continue
		}
		for _, inst := range sr.Instances {
			if inst.Attributes == nil {
				continue
			}
			addr := buildAddress(sr.Module, sr.Type, sr.Name)
			id := extractID(inst.Attributes)
			region := extractRegion(inst.Attributes)
			tags := extractTags(inst.Attributes)
			out = append(out, Resource{
				Module:     sr.Module,
				Type:       sr.Type,
				Name:       sr.Name,
				Address:    addr,
				Provider:   sr.Provider,
				Region:     region,
				ID:         id,
				Attributes: inst.Attributes,
				Tags:       tags,
			})
		}
	}
	return out, nil
}

func buildAddress(module, typ, name string) string {
	if module == "" {
		return fmt.Sprintf("%s.%s", typ, name)
	}
	return fmt.Sprintf("%s.%s.%s", module, typ, name)
}

func extractID(attrs map[string]any) string {
	for _, key := range []string{"id", "arn", "bucket", "name"} {
		if v, ok := attrs[key]; ok {
			if s, ok := v.(string); ok && s != "" {
				return s
			}
		}
	}
	return ""
}

func extractRegion(attrs map[string]any) string {
	if v, ok := attrs["region"].(string); ok {
		return v
	}
	if v, ok := attrs["availability_zone"].(string); ok && len(v) > 1 {
		return v[:len(v)-1]
	}
	return ""
}

func extractTags(attrs map[string]any) map[string]string {
	tags := make(map[string]string)
	if raw, ok := attrs["tags"].(map[string]any); ok {
		for k, v := range raw {
			if s, ok := v.(string); ok {
				tags[k] = s
			}
		}
	}
	if raw, ok := attrs["tags_all"].(map[string]any); ok && len(tags) == 0 {
		for k, v := range raw {
			if s, ok := v.(string); ok {
				tags[k] = s
			}
		}
	}
	return tags
}
