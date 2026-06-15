package report

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/sathwick/terraform-drift-detector/internal/model"
)

// WriteJSON writes a drift report as JSON.
func WriteJSON(w io.Writer, report model.DriftReport) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(report)
}

// WriteJSONFile writes a drift report to a file.
func WriteJSONFile(path string, report model.DriftReport) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return WriteJSON(f, report)
}

// WriteCLI renders a human-readable report.
func WriteCLI(w io.Writer, report model.DriftReport, color bool) error {
	b := &cliBuilder{w: w, color: color}
	b.line("")
	b.title("Terraform Drift Report")
	b.line(strings.Repeat("─", 40))
	b.kv("Scan ID", report.ScanID)
	b.kv("Provider", report.Provider)
	b.kv("State", report.StateSource)
	b.kv("Duration", report.Duration)
	b.line("")
	b.title("Summary")
	b.kv("Missing", fmt.Sprintf("%d", report.Summary.Missing))
	b.kv("Modified", fmt.Sprintf("%d", report.Summary.Modified))
	b.kv("Tag changes", fmt.Sprintf("%d", report.Summary.TagChanges))
	b.kv("Extra", fmt.Sprintf("%d", report.Summary.Extra))
	b.kv("Total", fmt.Sprintf("%d", report.Summary.TotalDrifts))
	b.line("")

	if len(report.Items) == 0 {
		b.success("No drift detected.")
		return nil
	}

	b.title("Drifts")
	b.line(strings.Repeat("─", 40))
	for _, item := range report.Items {
		b.driftItem(item)
	}
	return nil
}

type cliBuilder struct {
	w     io.Writer
	color bool
}

func (b *cliBuilder) line(s string) {
	fmt.Fprintln(b.w, s)
}

func (b *cliBuilder) title(s string) {
	if b.color {
		fmt.Fprintf(b.w, "\033[1m%s\033[0m\n", s)
		return
	}
	fmt.Fprintln(b.w, s)
}

func (b *cliBuilder) kv(key, val string) {
	fmt.Fprintf(b.w, "  %s: %s\n", key, val)
}

func (b *cliBuilder) success(s string) {
	if b.color {
		fmt.Fprintf(b.w, "\033[32m%s\033[0m\n", s)
		return
	}
	fmt.Fprintln(b.w, s)
}

func (b *cliBuilder) driftItem(item model.DriftItem) {
	label := fmt.Sprintf("[%s] %s (%s)", strings.ToUpper(string(item.Kind)), item.Address, item.ResourceID)
	if item.Address == "" {
		label = fmt.Sprintf("[%s] %s (%s)", strings.ToUpper(string(item.Kind)), item.ResourceType, item.ResourceID)
	}
	if b.color {
		colorCode := "\033[33m"
		switch item.Kind {
		case model.DriftMissing:
			colorCode = "\033[31m"
		case model.DriftExtra:
			colorCode = "\033[35m"
		case model.DriftModified:
			colorCode = "\033[33m"
		case model.DriftTagChange:
			colorCode = "\033[36m"
		}
		fmt.Fprintf(b.w, "%s%s\033[0m\n", colorCode, label)
	} else {
		fmt.Fprintln(b.w, label)
	}

	switch item.Kind {
	case model.DriftModified, model.DriftTagChange:
		fmt.Fprintf(b.w, "  - %s: %v → %v\n", item.Field, item.Expected, item.Actual)
	}
	b.line("")
}
