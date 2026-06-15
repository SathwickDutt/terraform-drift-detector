package scheduler

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/robfig/cron/v3"

	"github.com/sathwick/terraform-drift-detector/internal/config"
	"github.com/sathwick/terraform-drift-detector/pkg/scanner"
)

// Runner executes scheduled drift scans.
type Runner struct {
	cfg     config.Config
	scanner *scanner.Scanner
	logger  *log.Logger
}

// NewRunner creates a scheduled scan runner.
func NewRunner(cfg config.Config, s *scanner.Scanner, logger *log.Logger) *Runner {
	if logger == nil {
		logger = log.Default()
	}
	return &Runner{cfg: cfg, scanner: s, logger: logger}
}

// Run starts the cron scheduler until interrupted.
func (r *Runner) Run(ctx context.Context) error {
	if r.cfg.Schedule == "" {
		return fmt.Errorf("schedule is required for serve mode")
	}
	c := cron.New(cron.WithChain(cron.SkipIfStillRunning(cron.DefaultLogger)))
	var running bool

	_, err := c.AddFunc(r.cfg.Schedule, func() {
		if running {
			r.logger.Printf("previous scan still running, skipping")
			return
		}
		running = true
		defer func() { running = false }()
		r.executeScan(ctx)
	})
	if err != nil {
		return fmt.Errorf("parse schedule: %w", err)
	}

	r.logger.Printf("scheduler started schedule=%s", r.cfg.Schedule)
	c.Start()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	select {
	case <-ctx.Done():
	case sig := <-sigCh:
		r.logger.Printf("shutting down signal=%s", sig.String())
	}
	c.Stop()
	return nil
}

func (r *Runner) executeScan(ctx context.Context) {
	r.logger.Printf("starting scheduled scan state=%s", r.cfg.StatePath)
	report, err := r.scanner.Scan(ctx, scanner.ScanRequest{
		StatePath:   r.cfg.StatePath,
		Provider:    r.cfg.Provider,
		DetectExtra: r.cfg.DetectExtra,
		AWSRegion:   r.cfg.AWSRegion,
		AWSProfile:  r.cfg.AWSProfile,
	})
	if err != nil {
		r.logger.Printf("scan failed error=%v", err)
		return
	}
	if r.cfg.ReportDir != "" {
		name := fmt.Sprintf("drift-report-%s.json", time.Now().UTC().Format("20060102T150405Z"))
		path := r.cfg.ReportDir + "/" + name
		if err := os.MkdirAll(r.cfg.ReportDir, 0o755); err != nil {
			r.logger.Printf("create report dir error=%v", err)
			return
		}
		if err := r.scanner.WriteReport(path, report, r.cfg.ReportFormats); err != nil {
			r.logger.Printf("write report error=%v", err)
			return
		}
		r.logger.Printf("report written path=%s drifts=%d", path, report.Summary.TotalDrifts)
	}
}
