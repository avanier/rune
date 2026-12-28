package collector

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/rs/zerolog"

	"github.com/avanier/rune/internal/config"
	"github.com/avanier/rune/internal/unleashed"
)

type fakeAPI struct {
	sys     unleashed.System
	aps     []unleashed.AP
	vaps    []unleashed.VAP
	clients []unleashed.Station
}

func (f fakeAPI) GetSystem(context.Context) (unleashed.System, error) {
	return f.sys, nil
}
func (f fakeAPI) GetAPStats(context.Context) ([]unleashed.AP, error) { return f.aps, nil }
func (f fakeAPI) GetVAPStats(context.Context) ([]unleashed.VAP, error) {
	return f.vaps, nil
}

func (f fakeAPI) GetClientStats(context.Context) ([]unleashed.Station, error) {
	return f.clients, nil
}

func sampleAPI() fakeAPI {
	return fakeAPI{
		sys: unleashed.System{
			Identity: unleashed.Identity{Name: "Lab"},
			Sysinfo: unleashed.Sysinfo{
				Version: "200.15.6.212.27", Model: "Unleashed", Serial: "S1",
				Uptime: "100", MemTotal: "1000", MemFree: "400",
				CPUBusy: "2", CPUTotal: "10", MaxAP: "25", MaxConnectAP: "3",
			},
		},
		aps: []unleashed.AP{
			{
				MAC: "8c:7a:15:3e:21:d0", DevName: "AnR650", Model: "r650", State: "1",
				NumSta: "2", CPUUtil: "15", MemAvail: "50", MemTotal: "100",
				LanStatsRxByte: "1000", Radios: []unleashed.Radio{{
					RadioID: "0", RadioType: "ng", Channel: "6", Enabled: "1",
					TotalRxBytes: "10",
				}},
			},
			{
				MAC: "8c:7a:15:3e:21:d1", DevName: "DownAP", Model: "r650", State: "0",
			},
		},
		vaps: []unleashed.VAP{{
			BSSID: "8c:7a:15:3e:21:d8", SSID: "MyWiFi", AP: "8c:7a:15:3e:21:d0",
			VapUp: "1", NumSta: "2", RxBytes: "200",
		}},
		clients: []unleashed.Station{{
			MAC: "f0:1d:ab:ad:d0:0d", AP: "8c:7a:15:3e:21:d0", SSID: "MyWiFi",
			VLAN: "6", ReceivedSignalStrength: "-50", TotalRxBytes: "1234",
		}},
	}
}

func render(t *testing.T, cfg config.Config, api API) string {
	t.Helper()
	set, err := Collect(context.Background(), cfg, api, zerolog.Nop())
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	set.WritePrometheus(&b)
	return b.String()
}

func TestCollectAll(t *testing.T) {
	cfg := config.Config{Collectors: config.DefaultCollectors}
	out := render(t, cfg, sampleAPI())
	for _, want := range []string{
		"ruckus_system_info{",
		"ruckus_system_cpu_ratio",
		"ruckus_ap_up{",
		"ruckus_ap_radio_channel{",
		"ruckus_vap_up{",
		"ruckus_client_rssi_dbm{",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
}

func TestCollectorsSelective(t *testing.T) {
	cfg := config.Config{Collectors: []string{"system"}}
	out := render(t, cfg, sampleAPI())
	if !strings.Contains(out, "ruckus_system_info{") {
		t.Fatal("expected system metrics")
	}
	for _, ban := range []string{"ruckus_ap_up{", "ruckus_ap_radio_", "ruckus_vap_", "ruckus_client_"} {
		if strings.Contains(out, ban) {
			t.Fatalf("did not expect %q", ban)
		}
	}
}

func TestRadioWithoutAPCollector(t *testing.T) {
	cfg := config.Config{Collectors: []string{"radio"}}
	out := render(t, cfg, sampleAPI())
	if !strings.Contains(out, "ruckus_ap_radio_channel{") {
		t.Fatal("expected radio metrics")
	}
	if strings.Contains(out, "ruckus_ap_up{") {
		t.Fatal("did not expect ap collector metrics")
	}
}

func TestSkipsNA(t *testing.T) {
	api := sampleAPI()
	api.aps[0].CPUUtil = "N/A"
	cfg := config.Config{Collectors: []string{"ap"}}
	out := render(t, cfg, api)
	if strings.Contains(out, "ruckus_ap_cpu_ratio") {
		t.Fatalf("N/A cpu should be skipped:\n%s", out)
	}
}

func TestSystemAPsConnectedVsLicense(t *testing.T) {
	cfg := config.Config{Collectors: []string{"system"}}
	out := render(t, cfg, sampleAPI())
	for _, want := range []string{
		"ruckus_system_aps_connected 1",
		"ruckus_system_aps_connect_max 3",
		"ruckus_system_aps_max 25",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "ruckus_ap_up{") {
		t.Fatal("system-only scrape must not emit per-AP metrics")
	}
}

func TestAPCPURatioPercent(t *testing.T) {
	api := sampleAPI()
	api.aps[0].CPUUtil = "1"
	cfg := config.Config{Collectors: []string{"ap"}}
	out := render(t, cfg, api)
	if !strings.Contains(out, `ruckus_ap_cpu_ratio{mac="8c:7a:15:3e:21:d0",name="AnR650",model="r650"} 0.01`) {
		t.Fatalf("cpu_util=1 should be ratio 0.01:\n%s", out)
	}
}

func TestMemoryKiBAsBytes(t *testing.T) {
	cfg := config.Config{Collectors: []string{"system", "ap"}}
	out := render(t, cfg, sampleAPI())
	for _, want := range []string{
		"ruckus_system_memory_total_bytes 1024000",
		"ruckus_system_memory_free_bytes 409600",
		`ruckus_ap_memory_total_bytes{mac="8c:7a:15:3e:21:d0",name="AnR650",model="r650"} 102400`,
		`ruckus_ap_memory_available_bytes{mac="8c:7a:15:3e:21:d0",name="AnR650",model="r650"} 51200`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
}

func TestDuplicateRecordsDoNotPanic(t *testing.T) {
	api := sampleAPI()
	api.aps[0].Radios = append(api.aps[0].Radios, api.aps[0].Radios[0])
	api.aps = append(api.aps, api.aps[0])
	api.clients = append(api.clients, api.clients[0])
	dup := api.vaps[0]
	api.vaps[0].Extra = unleashed.ExtraAttrs{"vap-id": "1"}
	dup.NumSta = "5"
	dup.RxBytes = "900"
	dup.Extra = unleashed.ExtraAttrs{"vap-id": "2"}
	api.vaps = append(api.vaps, dup)

	var logs bytes.Buffer
	cfg := config.Config{Collectors: config.DefaultCollectors}
	set, err := Collect(context.Background(), cfg, api, zerolog.New(&logs))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	set.WritePrometheus(&out)

	const labels = `bssid="8c:7a:15:3e:21:d8",ap="8c:7a:15:3e:21:d0",ssid="MyWiFi",radio=""`
	for _, want := range []string{
		"ruckus_vap_clients{" + labels + "} 5",
		"ruckus_vap_receive_bytes_total{" + labels + "} 900",
	} {
		if strings.Count(out.String(), want) != 1 {
			t.Fatalf("want exactly one %q in:\n%s", want, out.String())
		}
	}

	warned := map[string]bool{}
	dec := json.NewDecoder(&logs)
	for dec.More() {
		var entry struct {
			Level     string
			Collector string
			Labels    string
			Count     int
			Records   []map[string]any
		}
		if err := dec.Decode(&entry); err != nil {
			t.Fatal(err)
		}
		if entry.Level != "warn" || entry.Count != 2 || len(entry.Records) != 2 {
			t.Fatalf("unexpected log entry: %+v", entry)
		}
		warned[entry.Collector] = true
		if entry.Collector != "vap" {
			continue
		}
		if entry.Labels != labels {
			t.Fatalf("labels=%q", entry.Labels)
		}
		for i, id := range []string{"1", "2"} {
			extra, ok := entry.Records[i]["Extra"].(map[string]any)
			if !ok || extra["vap-id"] != id {
				t.Fatalf("record %d missing vap-id %s: %+v", i, id, entry.Records[i])
			}
		}
	}
	for _, name := range []string{"ap", "radio", "vap", "client"} {
		if !warned[name] {
			t.Fatalf("no duplicate warning for %s", name)
		}
	}
}

func TestStaleVAPRecords(t *testing.T) {
	live := sampleAPI().vaps[0]
	live.NumIntervalStats = "0"
	live.NumSta = "3"
	live.RxBytes = "2000"
	stale := live
	stale.NumIntervalStats = "1"
	stale.NumSta = "0"
	stale.RxBytes = "100"

	for _, tc := range []struct {
		name    string
		vaps    []unleashed.VAP
		clients string
		rxBytes string
		warns   bool
	}{
		{"stale last", []unleashed.VAP{live, stale}, "3", "2000", false},
		{"stale first", []unleashed.VAP{stale, live}, "3", "2000", false},
		{"stale only", []unleashed.VAP{stale}, "0", "100", false},
		{"several live", []unleashed.VAP{live, live, stale}, "3", "2000", true},
		{"several stale", []unleashed.VAP{stale, stale}, "0", "100", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := sampleAPI()
			api.vaps = tc.vaps

			var logs bytes.Buffer
			logger := zerolog.New(&logs).Level(zerolog.InfoLevel)
			cfg := config.Config{Collectors: []string{"vap"}}
			set, err := Collect(context.Background(), cfg, api, logger)
			if err != nil {
				t.Fatal(err)
			}
			var out strings.Builder
			set.WritePrometheus(&out)

			labels := vapLabels(live)
			for _, want := range []string{
				"ruckus_vap_clients{" + labels + "} " + tc.clients + "\n",
				"ruckus_vap_receive_bytes_total{" + labels + "} " + tc.rxBytes + "\n",
			} {
				if strings.Count(out.String(), want) != 1 {
					t.Fatalf("want exactly one %q in:\n%s", want, out.String())
				}
			}
			if warned := logs.Len() != 0; warned != tc.warns {
				t.Fatalf("warned=%v, want %v: %s", warned, tc.warns, logs.String())
			}
		})
	}
}

func TestNoDuplicateWarningForUniqueRecords(t *testing.T) {
	var logs bytes.Buffer
	cfg := config.Config{Collectors: config.DefaultCollectors}
	if _, err := Collect(context.Background(), cfg, sampleAPI(), zerolog.New(&logs)); err != nil {
		t.Fatal(err)
	}
	if logs.Len() != 0 {
		t.Fatalf("unexpected logs: %s", logs.String())
	}
}
