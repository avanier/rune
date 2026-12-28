package unleashed

import "encoding/xml"

// SystemResponse wraps getstat system payload.
type SystemResponse struct {
	XMLName  xml.Name `xml:"ajax-response"`
	Response struct {
		Identity Identity `xml:"identity"`
		Sysinfo  Sysinfo  `xml:"sysinfo"`
	} `xml:"response"`
}

// Identity is the controller system identity.
type Identity struct {
	Name   string `xml:"name,attr"`
	Domain string `xml:"domain,attr"`
}

// Sysinfo is controller system information.
type Sysinfo struct {
	Uptime              string `xml:"uptime,attr"`
	Version             string `xml:"version,attr"`
	VersionNum          string `xml:"version-num,attr"`
	BuildNum            string `xml:"build-num,attr"`
	Model               string `xml:"model,attr"`
	DisplayModel        string `xml:"display-model,attr"`
	Serial              string `xml:"serial,attr"`
	MaxAP               string `xml:"maxap,attr"`
	MaxConnectAP        string `xml:"max_connect_ap,attr"`
	MAC                 string `xml:"mac,attr"`
	MemTotal            string `xml:"mem_total,attr"`
	MemFree             string `xml:"mem_free,attr"`
	CPUBusy             string `xml:"cpu_busy,attr"`
	CPUTotal            string `xml:"cpu_total,attr"`
	CPUCore             string `xml:"cpu_core,attr"`
	CurrentVersionNum   string `xml:"current-version-num,attr"`
	AvailableVersionNum string `xml:"available-version-num,attr"`
}

// System holds parsed system sections.
type System struct {
	Identity Identity
	Sysinfo  Sysinfo
}

// StamgrResponse wraps stamgr apstamgr-stat payloads.
type StamgrResponse struct {
	XMLName xml.Name `xml:"ajax-response"`
	Stat    struct {
		APs     []AP      `xml:"ap"`
		VAPs    []VAP     `xml:"vap"`
		Clients []Station `xml:"client"`
	} `xml:"apstamgr-stat"`
}

// AP is an access point statistics record.
type AP struct {
	MAC                      string  `xml:"mac,attr"`
	DevName                  string  `xml:"devname,attr"`
	APName                   string  `xml:"ap-name,attr"`
	Name                     string  `xml:"name,attr"`
	Model                    string  `xml:"model,attr"`
	Serial                   string  `xml:"serial-number,attr"`
	Firmware                 string  `xml:"firmware-version,attr"`
	State                    string  `xml:"state,attr"`
	IP                       string  `xml:"ip,attr"`
	NumSta                   string  `xml:"num-sta,attr"`
	NumRogue                 string  `xml:"num-rogue,attr"`
	CPUUtil                  string  `xml:"cpu_util,attr"`
	MemAvail                 string  `xml:"mem_avail,attr"`
	MemTotal                 string  `xml:"mem_total,attr"`
	Uptime                   string  `xml:"uptime,attr"`
	CurrentTemperature       string  `xml:"current-temperature,attr"`
	LanStatsRxByte           string  `xml:"lan_stats_rx_byte,attr"`
	LanStatsTxByte           string  `xml:"lan_stats_tx_byte,attr"`
	ApplicationRebootCounter string  `xml:"application-reboot-counter,attr"`
	UserRebootCounter        string  `xml:"user-reboot-counter,attr"`
	KernelPanicRebootCounter string  `xml:"kernel-panic-reboot-counter,attr"`
	WatchdogRebootCounter    string  `xml:"watchdog-reboot-counter,attr"`
	PowercycleRebootCounter  string  `xml:"powercycle-reboot-counter,attr"`
	Radios                   []Radio `xml:"radio"`
}

// DisplayName returns the best available AP name.
func (a AP) DisplayName() string {
	for _, n := range []string{a.APName, a.DevName, a.Name} {
		if n != "" {
			return n
		}
	}
	return a.MAC
}

// Radio is a per-radio statistics record nested under an AP.
type Radio struct {
	RadioID            string `xml:"radio-id,attr"`
	RadioType          string `xml:"radio-type,attr"`
	IEEE80211RadioType string `xml:"ieee80211-radio-type,attr"`
	Channel            string `xml:"channel,attr"`
	Channelization     string `xml:"channelization,attr"`
	TxPower            string `xml:"tx-power,attr"`
	Enabled            string `xml:"enabled,attr"`
	NumSta             string `xml:"num-sta,attr"`
	NoiseFloor         string `xml:"noisefloor,attr"`
	AirtimeBusy        string `xml:"airtime-busy,attr"`
	AirtimeRx          string `xml:"airtime-rx,attr"`
	AirtimeTx          string `xml:"airtime-tx,attr"`
	TotalRxBytes       string `xml:"total-rx-bytes,attr"`
	TotalTxBytes       string `xml:"total-tx-bytes,attr"`
	RadioTotalRxBytes  string `xml:"radio-total-rx-bytes,attr"`
	RadioTotalTxBytes  string `xml:"radio-total-tx-bytes,attr"`
	RadioTotalRetries  string `xml:"radio-total-retries,attr"`
}

// VAP is a virtual AP (BSSID) statistics record.
type VAP struct {
	BSSID              string `xml:"bssid,attr"`
	WLAN               string `xml:"wlan,attr"`
	SSID               string `xml:"ssid,attr"`
	AP                 string `xml:"ap,attr"`
	RadioType          string `xml:"radio-type,attr"`
	IEEE80211RadioType string `xml:"ieee80211-radio-type,attr"`
	VapUp              string `xml:"vap-up,attr"`
	Channel            string `xml:"channel,attr"`
	NumSta             string `xml:"num-sta,attr"`
	TxBytes            string `xml:"tx-bytes,attr"`
	RxBytes            string `xml:"rx-bytes,attr"`
	TxErrors           string `xml:"tx-errors,attr"`
	RxErrors           string `xml:"rx-errors,attr"`
	TxDropPkt          string `xml:"tx-drop-pkt,attr"`
	RxDropPkt          string `xml:"rx-drop-pkt,attr"`
	// NumIntervalStats is "0" on live records. The controller can also return a
	// stale record with frozen counters for the same VAP, marked non-zero.
	NumIntervalStats string `xml:"num-interval-stats,attr"`
	// Extra holds attributes not mapped above, for diagnostics.
	Extra ExtraAttrs `xml:",any,attr"`
}

// ExtraAttrs collects XML attributes that have no dedicated struct field.
type ExtraAttrs map[string]string

// UnmarshalXMLAttr implements xml.UnmarshalerAttr; it is called once per attribute.
func (e *ExtraAttrs) UnmarshalXMLAttr(attr xml.Attr) error {
	if *e == nil {
		*e = make(ExtraAttrs)
	}
	(*e)[attr.Name.Local] = attr.Value
	return nil
}

// Station is an associated client statistics record.
type Station struct {
	MAC                    string `xml:"mac,attr"`
	AP                     string `xml:"ap,attr"`
	APName                 string `xml:"ap-name,attr"`
	SSID                   string `xml:"ssid,attr"`
	WLAN                   string `xml:"wlan,attr"`
	VLAN                   string `xml:"vlan,attr"`
	RadioType              string `xml:"radio-type,attr"`
	IEEE80211RadioType     string `xml:"ieee80211-radio-type,attr"`
	Channel                string `xml:"channel,attr"`
	RSSI                   string `xml:"rssi,attr"`
	ReceivedSignalStrength string `xml:"received-signal-strength,attr"`
	NoiseFloor             string `xml:"noise-floor,attr"`
	RxDataBytes            string `xml:"rx-data-bytes,attr"`
	TxDataBytes            string `xml:"tx-data-bytes,attr"`
	TotalRxBytes           string `xml:"total-rx-bytes,attr"`
	TotalTxBytes           string `xml:"total-tx-bytes,attr"`
	TotalRxPkts            string `xml:"total-rx-pkts,attr"`
	TotalTxPkts            string `xml:"total-tx-pkts,attr"`
	TotalRetries           string `xml:"total-retries,attr"`
	TxDropData             string `xml:"tx-drop-data,attr"`
}
