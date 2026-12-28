package exporter

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	vmmetrics "github.com/VictoriaMetrics/metrics"
	"github.com/rs/zerolog"

	"github.com/avanier/rune/internal/collector"
	"github.com/avanier/rune/internal/config"
)

// BuildInfo is binary metadata exposed as rune_build_info.
type BuildInfo struct {
	Version  string
	Revision string
}

// Exporter polls Unleashed and exposes Prometheus metrics.
type Exporter struct {
	cfg    config.Config
	api    collector.API
	logger zerolog.Logger

	mu      sync.RWMutex
	metrics *vmmetrics.Set
	ready   atomic.Bool

	up            *vmmetrics.Gauge
	scrapeSeconds *vmmetrics.Histogram
	scrapeErrors  *vmmetrics.Counter
	lastSuccess   *vmmetrics.Gauge
	buildInfo     *vmmetrics.Gauge
}

// New creates an exporter. Call Run to start polling.
func New(cfg config.Config, api collector.API, logger zerolog.Logger, build BuildInfo) *Exporter {
	if build.Version == "" {
		build.Version = "dev"
	}
	if build.Revision == "" {
		build.Revision = "unknown"
	}
	e := &Exporter{
		cfg:           cfg,
		api:           api,
		logger:        logger,
		metrics:       vmmetrics.NewSet(),
		up:            vmmetrics.NewGauge(`rune_up`, nil),
		scrapeSeconds: vmmetrics.NewHistogram(`rune_scrape_duration_seconds`),
		scrapeErrors:  vmmetrics.NewCounter(`rune_scrape_errors_total`),
		lastSuccess:   vmmetrics.NewGauge(`rune_last_success_timestamp_seconds`, nil),
		buildInfo: vmmetrics.NewGauge(fmt.Sprintf(
			`rune_build_info{version="%s",revision="%s",goversion="%s"}`,
			escapeLabel(build.Version),
			escapeLabel(build.Revision),
			escapeLabel(runtime.Version()),
		), nil),
	}
	e.up.Set(0)
	e.buildInfo.Set(1)
	return e
}

func escapeLabel(v string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`)
	return r.Replace(v)
}

// Ready reports whether at least one successful poll has completed.
func (e *Exporter) Ready() bool {
	return e.ready.Load()
}

// Run polls until ctx is cancelled.
func (e *Exporter) Run(ctx context.Context) error {
	e.poll(ctx)

	ticker := time.NewTicker(e.cfg.ScrapeInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			e.poll(ctx)
		}
	}
}

func (e *Exporter) poll(parent context.Context) {
	start := time.Now()
	ctx, cancel := context.WithTimeout(parent, e.cfg.ScrapeTimeout)
	defer cancel()

	set, err := collector.Collect(ctx, e.cfg, e.api, e.logger)
	elapsed := time.Since(start).Seconds()
	e.scrapeSeconds.Update(elapsed)

	if err != nil {
		e.up.Set(0)
		e.scrapeErrors.Inc()
		e.logger.Error().Err(err).Dur("duration", time.Since(start)).Msg("scrape failed")
		return
	}

	e.mu.Lock()
	e.metrics = set
	e.mu.Unlock()

	e.up.Set(1)
	e.lastSuccess.Set(float64(time.Now().Unix()))
	e.ready.Store(true)
	e.logger.Debug().Dur("duration", time.Since(start)).Msg("scrape ok")
}

// WriteMetrics writes collected and exporter meta metrics plus process metrics.
func (e *Exporter) WriteMetrics(w io.Writer) {
	e.mu.RLock()
	set := e.metrics
	e.mu.RUnlock()
	if set != nil {
		set.WritePrometheus(w)
	}
	vmmetrics.WritePrometheus(w, true)
}

// MetricsHandler serves /metrics.
func (e *Exporter) MetricsHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		e.WriteMetrics(w)
	})
}
