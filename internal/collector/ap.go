package collector

import (
	"fmt"
	"strings"

	vmmetrics "github.com/VictoriaMetrics/metrics"
	"github.com/rs/zerolog"

	"github.com/avanier/rune/internal/unleashed"
)

func collectAPs(set *vmmetrics.Set, aps []unleashed.AP, logger zerolog.Logger) {
	warnDuplicates(logger, "ap", aps, apLabels)
	for _, ap := range aps {
		labels := apLabels(ap)

		setBool(set, fmt.Sprintf(`ruckus_ap_up{%s}`, labels), ap.State)
		// Many controllers use state strings; also treat presence as up when state empty.
		if strings.TrimSpace(ap.State) == "" {
			gauge(set, fmt.Sprintf(`ruckus_ap_up{%s}`, labels)).Set(1)
		}

		setFloat(set, fmt.Sprintf(`ruckus_ap_clients{%s}`, labels), ap.NumSta)
		setFloat(set, fmt.Sprintf(`ruckus_ap_rogues{%s}`, labels), ap.NumRogue)
		setFloat(set, fmt.Sprintf(`ruckus_ap_uptime_seconds{%s}`, labels), ap.Uptime)
		setFloat(set, fmt.Sprintf(`ruckus_ap_temperature_celsius{%s}`, labels), ap.CurrentTemperature)
		setKiBAsBytes(set, fmt.Sprintf(`ruckus_ap_memory_available_bytes{%s}`, labels), ap.MemAvail)
		setKiBAsBytes(set, fmt.Sprintf(`ruckus_ap_memory_total_bytes{%s}`, labels), ap.MemTotal)

		if cpu, ok := unleashed.ParseFloat(ap.CPUUtil); ok {
			// Unleashed reports CPU as a percent 0-100.
			gauge(set, fmt.Sprintf(`ruckus_ap_cpu_ratio{%s}`, labels)).Set(cpu / 100)
		}

		setCounter(set, fmt.Sprintf(`ruckus_ap_lan_receive_bytes_total{%s}`, labels), ap.LanStatsRxByte)
		setCounter(set, fmt.Sprintf(`ruckus_ap_lan_transmit_bytes_total{%s}`, labels), ap.LanStatsTxByte)

		setFloat(set, fmt.Sprintf(`ruckus_ap_reboots{reason="application",%s}`, labels), ap.ApplicationRebootCounter)
		setFloat(set, fmt.Sprintf(`ruckus_ap_reboots{reason="user",%s}`, labels), ap.UserRebootCounter)
		setFloat(set, fmt.Sprintf(`ruckus_ap_reboots{reason="kernel_panic",%s}`, labels), ap.KernelPanicRebootCounter)
		setFloat(set, fmt.Sprintf(`ruckus_ap_reboots{reason="watchdog",%s}`, labels), ap.WatchdogRebootCounter)
		setFloat(set, fmt.Sprintf(`ruckus_ap_reboots{reason="powercycle",%s}`, labels), ap.PowercycleRebootCounter)
	}
}

func apLabels(ap unleashed.AP) string {
	return fmt.Sprintf(
		`mac="%s",name="%s",model="%s"`,
		escapeLabel(ap.MAC),
		escapeLabel(ap.DisplayName()),
		escapeLabel(ap.Model),
	)
}
