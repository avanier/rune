package collector

import (
	"context"
	"fmt"
	"strings"

	vmmetrics "github.com/VictoriaMetrics/metrics"
	"github.com/rs/zerolog"

	"github.com/avanier/rune/internal/config"
	"github.com/avanier/rune/internal/unleashed"
)

// API is the Unleashed data source used by collectors.
type API interface {
	GetSystem(ctx context.Context) (unleashed.System, error)
	GetAPStats(ctx context.Context) ([]unleashed.AP, error)
	GetVAPStats(ctx context.Context) ([]unleashed.VAP, error)
	GetClientStats(ctx context.Context) ([]unleashed.Station, error)
}

// Collect builds a fresh metrics set for the enabled collectors.
func Collect(ctx context.Context, cfg config.Config, api API, logger zerolog.Logger) (*vmmetrics.Set, error) {
	set := vmmetrics.NewSet()
	needAP := cfg.HasCollector("system") || cfg.HasCollector("ap") || cfg.HasCollector("radio")

	var (
		sys     unleashed.System
		aps     []unleashed.AP
		vaps    []unleashed.VAP
		clients []unleashed.Station
		err     error
	)

	if needAP {
		aps, err = api.GetAPStats(ctx)
		if err != nil {
			return nil, fmt.Errorf("ap: %w", err)
		}
	}

	if cfg.HasCollector("system") {
		sys, err = api.GetSystem(ctx)
		if err != nil {
			return nil, fmt.Errorf("system: %w", err)
		}
		collectSystem(set, sys, aps)
	}

	if cfg.HasCollector("ap") {
		collectAPs(set, aps, logger)
	}
	if cfg.HasCollector("radio") {
		collectRadios(set, aps, logger)
	}

	if cfg.HasCollector("vap") {
		vaps, err = api.GetVAPStats(ctx)
		if err != nil {
			return nil, fmt.Errorf("vap: %w", err)
		}
		collectVAPs(set, vaps, logger)
	}

	if cfg.HasCollector("client") {
		clients, err = api.GetClientStats(ctx)
		if err != nil {
			return nil, fmt.Errorf("client: %w", err)
		}
		collectClients(set, clients, logger)
	}

	return set, nil
}

func escapeLabel(v string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`)
	return r.Replace(v)
}

// gauge and counter tolerate repeated names: the controller can return several
// records for one label set, and NewGauge/NewCounter panic on duplicates.
func gauge(set *vmmetrics.Set, name string) *vmmetrics.Gauge {
	return set.GetOrCreateGauge(name, nil)
}

func counter(set *vmmetrics.Set, name string) *vmmetrics.Counter {
	return set.GetOrCreateCounter(name)
}

func setFloat(set *vmmetrics.Set, name string, raw string) {
	if v, ok := unleashed.ParseFloat(raw); ok {
		gauge(set, name).Set(v)
	}
}

// setKiBAsBytes parses a KiB value from Unleashed and emits it as bytes.
func setKiBAsBytes(set *vmmetrics.Set, name string, raw string) {
	if v, ok := unleashed.ParseFloat(raw); ok {
		gauge(set, name).Set(v * 1024)
	}
}

func setBool(set *vmmetrics.Set, name string, raw string) {
	if v, ok := unleashed.ParseBoolish(raw); ok {
		gauge(set, name).Set(v)
	}
}

func setCounter(set *vmmetrics.Set, name string, raw string) {
	if v, ok := unleashed.ParseFloat(raw); ok {
		counter(set, name).Set(uint64(v))
	}
}
