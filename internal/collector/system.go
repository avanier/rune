package collector

import (
	"fmt"
	"strings"

	vmmetrics "github.com/VictoriaMetrics/metrics"

	"github.com/avanier/rune/internal/unleashed"
)

func collectSystem(set *vmmetrics.Set, sys unleashed.System, aps []unleashed.AP) {
	infoName := fmt.Sprintf(
		`ruckus_system_info{name="%s",version="%s",model="%s",serial="%s"}`,
		escapeLabel(sys.Identity.Name),
		escapeLabel(sys.Sysinfo.Version),
		escapeLabel(firstNonEmpty(sys.Sysinfo.DisplayModel, sys.Sysinfo.Model)),
		escapeLabel(sys.Sysinfo.Serial),
	)
	gauge(set, infoName).Set(1)

	setFloat(set, `ruckus_system_uptime_seconds`, sys.Sysinfo.Uptime)
	setKiBAsBytes(set, `ruckus_system_memory_total_bytes`, sys.Sysinfo.MemTotal)
	setKiBAsBytes(set, `ruckus_system_memory_free_bytes`, sys.Sysinfo.MemFree)
	gauge(set, `ruckus_system_aps_connected`).Set(float64(countConnectedAPs(aps)))
	setFloat(set, `ruckus_system_aps_connect_max`, sys.Sysinfo.MaxConnectAP)
	setFloat(set, `ruckus_system_aps_max`, sys.Sysinfo.MaxAP)

	busy, busyOK := unleashed.ParseFloat(sys.Sysinfo.CPUBusy)
	total, totalOK := unleashed.ParseFloat(sys.Sysinfo.CPUTotal)
	if busyOK && totalOK && total > 0 {
		gauge(set, `ruckus_system_cpu_ratio`).Set(busy / total)
	} else if busyOK {
		gauge(set, `ruckus_system_cpu_ratio`).Set(busy)
	}
}

func countConnectedAPs(aps []unleashed.AP) int {
	n := 0
	for _, ap := range aps {
		if strings.TrimSpace(ap.State) == "" {
			n++
			continue
		}
		if v, ok := unleashed.ParseBoolish(ap.State); ok && v == 1 {
			n++
		}
	}
	return n
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
