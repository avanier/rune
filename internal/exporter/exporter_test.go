package exporter

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/avanier/rune/internal/config"
	"github.com/avanier/rune/internal/unleashed"
)

type fakeAPI struct{}

func (fakeAPI) GetSystem(context.Context) (unleashed.System, error) {
	return unleashed.System{
		Identity: unleashed.Identity{Name: "Lab"},
		Sysinfo:  unleashed.Sysinfo{Version: "200.15.6.212.27", Uptime: "1", CPUBusy: "1", CPUTotal: "2"},
	}, nil
}
func (fakeAPI) GetAPStats(context.Context) ([]unleashed.AP, error) { return nil, nil }
func (fakeAPI) GetVAPStats(context.Context) ([]unleashed.VAP, error) {
	return nil, nil
}

func (fakeAPI) GetClientStats(context.Context) ([]unleashed.Station, error) {
	return nil, nil
}

func TestReadyAndMetrics(t *testing.T) {
	cfg := config.Config{
		Collectors:     []string{"system"},
		ScrapeInterval: time.Hour,
		ScrapeTimeout:  5 * time.Second,
	}
	exp := New(cfg, fakeAPI{}, zerolog.Nop(), BuildInfo{
		Version:  "1.2.3",
		Revision: "abc",
	})
	if exp.Ready() {
		t.Fatal("ready before poll")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = exp.Run(ctx) }()

	deadline := time.Now().Add(2 * time.Second)
	for !exp.Ready() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if !exp.Ready() {
		t.Fatal("exporter never became ready")
	}

	var b strings.Builder
	exp.WriteMetrics(&b)
	out := b.String()
	for _, want := range []string{
		"rune_up",
		"rune_scrape_duration_seconds",
		"rune_scrape_errors_total",
		"rune_last_success_timestamp_seconds",
		`rune_build_info{version="1.2.3",revision="abc",goversion="`,
		"ruckus_system_info{",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in metrics:\n%s", want, out)
		}
	}
}
