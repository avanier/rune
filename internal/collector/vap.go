package collector

import (
	"fmt"

	vmmetrics "github.com/VictoriaMetrics/metrics"
	"github.com/rs/zerolog"

	"github.com/avanier/rune/internal/unleashed"
)

func collectVAPs(set *vmmetrics.Set, vaps []unleashed.VAP, logger zerolog.Logger) {
	vaps = dropStaleVAPs(vaps, logger)
	warnDuplicates(logger, "vap", vaps, vapLabels)
	for _, vap := range vaps {
		labels := vapLabels(vap)
		setBool(set, fmt.Sprintf(`ruckus_vap_up{%s}`, labels), vap.VapUp)
		setFloat(set, fmt.Sprintf(`ruckus_vap_clients{%s}`, labels), vap.NumSta)
		setCounter(set, fmt.Sprintf(`ruckus_vap_receive_bytes_total{%s}`, labels), vap.RxBytes)
		setCounter(set, fmt.Sprintf(`ruckus_vap_transmit_bytes_total{%s}`, labels), vap.TxBytes)
		setFloat(set, fmt.Sprintf(`ruckus_vap_receive_errors{%s}`, labels), vap.RxErrors)
		setFloat(set, fmt.Sprintf(`ruckus_vap_transmit_errors{%s}`, labels), vap.TxErrors)
		setFloat(set, fmt.Sprintf(`ruckus_vap_receive_drops{%s}`, labels), vap.RxDropPkt)
		setFloat(set, fmt.Sprintf(`ruckus_vap_transmit_drops{%s}`, labels), vap.TxDropPkt)
	}
}

// dropStaleVAPs removes stale records that share a label set with a live one.
// A stale record without a live counterpart is kept, so its VAP stays visible.
func dropStaleVAPs(vaps []unleashed.VAP, logger zerolog.Logger) []unleashed.VAP {
	live := make(map[string]bool, len(vaps))
	for _, vap := range vaps {
		if !isStaleVAP(vap) {
			live[vapLabels(vap)] = true
		}
	}
	kept := make([]unleashed.VAP, 0, len(vaps))
	for _, vap := range vaps {
		labels := vapLabels(vap)
		if isStaleVAP(vap) && live[labels] {
			logger.Debug().
				Str("collector", "vap").
				Str("labels", labels).
				Str("num_interval_stats", vap.NumIntervalStats).
				Msg("dropped stale record in favor of live one")
			continue
		}
		kept = append(kept, vap)
	}
	return kept
}

func isStaleVAP(vap unleashed.VAP) bool {
	return vap.NumIntervalStats != "" && vap.NumIntervalStats != "0"
}

func vapLabels(vap unleashed.VAP) string {
	radio := firstNonEmpty(vap.RadioType, vap.IEEE80211RadioType)
	ssid := firstNonEmpty(vap.SSID, vap.WLAN)
	return fmt.Sprintf(
		`bssid="%s",ap="%s",ssid="%s",radio="%s"`,
		escapeLabel(vap.BSSID),
		escapeLabel(vap.AP),
		escapeLabel(ssid),
		escapeLabel(radio),
	)
}
