package collector

import (
	"fmt"

	vmmetrics "github.com/VictoriaMetrics/metrics"
	"github.com/rs/zerolog"

	"github.com/avanier/rune/internal/unleashed"
)

func collectClients(set *vmmetrics.Set, clients []unleashed.Station, logger zerolog.Logger) {
	warnDuplicates(logger, "client", clients, clientLabels)
	for _, c := range clients {
		labels := clientLabels(c)

		rssi := firstNonEmpty(c.ReceivedSignalStrength, c.RSSI)
		setFloat(set, fmt.Sprintf(`ruckus_client_rssi_dbm{%s}`, labels), rssi)
		setFloat(set, fmt.Sprintf(`ruckus_client_noise_floor_dbm{%s}`, labels), c.NoiseFloor)
		setFloat(set, fmt.Sprintf(`ruckus_client_channel{%s}`, labels), c.Channel)

		rx := firstNonEmpty(c.TotalRxBytes, c.RxDataBytes)
		tx := firstNonEmpty(c.TotalTxBytes, c.TxDataBytes)
		setFloat(set, fmt.Sprintf(`ruckus_client_receive_bytes{%s}`, labels), rx)
		setFloat(set, fmt.Sprintf(`ruckus_client_transmit_bytes{%s}`, labels), tx)
		setFloat(set, fmt.Sprintf(`ruckus_client_receive_packets{%s}`, labels), c.TotalRxPkts)
		setFloat(set, fmt.Sprintf(`ruckus_client_transmit_packets{%s}`, labels), c.TotalTxPkts)
		setFloat(set, fmt.Sprintf(`ruckus_client_retries{%s}`, labels), c.TotalRetries)
		setFloat(set, fmt.Sprintf(`ruckus_client_transmit_drops{%s}`, labels), c.TxDropData)
	}
}

func clientLabels(c unleashed.Station) string {
	radio := firstNonEmpty(c.RadioType, c.IEEE80211RadioType)
	ssid := firstNonEmpty(c.SSID, c.WLAN)
	return fmt.Sprintf(
		`mac="%s",ap="%s",ssid="%s",vlan="%s",radio="%s"`,
		escapeLabel(c.MAC),
		escapeLabel(c.AP),
		escapeLabel(ssid),
		escapeLabel(c.VLAN),
		escapeLabel(radio),
	)
}
