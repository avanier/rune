package collector

import (
	"fmt"

	vmmetrics "github.com/VictoriaMetrics/metrics"
	"github.com/rs/zerolog"

	"github.com/avanier/rune/internal/unleashed"
)

func collectRadios(set *vmmetrics.Set, aps []unleashed.AP, logger zerolog.Logger) {
	for _, ap := range aps {
		warnDuplicates(logger, "radio", ap.Radios, func(r unleashed.Radio) string {
			return radioLabels(ap, r)
		})
		for _, radio := range ap.Radios {
			labels := radioLabels(ap, radio)

			setFloat(set, fmt.Sprintf(`ruckus_ap_radio_channel{%s}`, labels), radio.Channel)
			setFloat(set, fmt.Sprintf(`ruckus_ap_radio_channel_width_mhz{%s}`, labels), radio.Channelization)
			setFloat(set, fmt.Sprintf(`ruckus_ap_radio_tx_power{%s}`, labels), radio.TxPower)
			setBool(set, fmt.Sprintf(`ruckus_ap_radio_enabled{%s}`, labels), radio.Enabled)
			setFloat(set, fmt.Sprintf(`ruckus_ap_radio_clients{%s}`, labels), radio.NumSta)
			setFloat(set, fmt.Sprintf(`ruckus_ap_radio_noise_floor_dbm{%s}`, labels), radio.NoiseFloor)
			setFloat(set, fmt.Sprintf(`ruckus_ap_radio_airtime_busy{%s}`, labels), radio.AirtimeBusy)
			setFloat(set, fmt.Sprintf(`ruckus_ap_radio_airtime_receive{%s}`, labels), radio.AirtimeRx)
			setFloat(set, fmt.Sprintf(`ruckus_ap_radio_airtime_transmit{%s}`, labels), radio.AirtimeTx)

			rx := firstNonEmpty(radio.TotalRxBytes, radio.RadioTotalRxBytes)
			tx := firstNonEmpty(radio.TotalTxBytes, radio.RadioTotalTxBytes)
			setCounter(set, fmt.Sprintf(`ruckus_ap_radio_receive_bytes_total{%s}`, labels), rx)
			setCounter(set, fmt.Sprintf(`ruckus_ap_radio_transmit_bytes_total{%s}`, labels), tx)
			setCounter(set, fmt.Sprintf(`ruckus_ap_radio_retries_total{%s}`, labels), radio.RadioTotalRetries)
		}
	}
}

func radioLabels(ap unleashed.AP, radio unleashed.Radio) string {
	radioType := firstNonEmpty(radio.RadioType, radio.IEEE80211RadioType)
	return fmt.Sprintf(
		`mac="%s",name="%s",radio="%s",radio_type="%s"`,
		escapeLabel(ap.MAC),
		escapeLabel(ap.DisplayName()),
		escapeLabel(radio.RadioID),
		escapeLabel(radioType),
	)
}
