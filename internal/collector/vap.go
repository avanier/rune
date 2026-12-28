package collector

import (
	"fmt"

	vmmetrics "github.com/VictoriaMetrics/metrics"
	"github.com/rs/zerolog"

	"github.com/avanier/rune/internal/unleashed"
)

func collectVAPs(set *vmmetrics.Set, vaps []unleashed.VAP, logger zerolog.Logger) {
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
