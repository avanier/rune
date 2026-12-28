package unleashed

import "testing"

func TestNormalizeVersion(t *testing.T) {
	tests := []struct {
		version, num, build, want string
	}{
		{"200.15.6.212.27", "", "", "200.15.6.212.27"},
		{"200.15.6.212 build 27", "", "", "200.15.6.212.27"},
		{"", "200.15.6.212", "27", "200.15.6.212.27"},
		{"", "200.15.6.212", "", "200.15.6.212"},
		{"", "", "", ""},
	}
	for _, tt := range tests {
		got := NormalizeVersion(tt.version, tt.num, tt.build)
		if got != tt.want {
			t.Fatalf("NormalizeVersion(%q,%q,%q)=%q want %q", tt.version, tt.num, tt.build, got, tt.want)
		}
	}
}

func TestParseFloat(t *testing.T) {
	if _, ok := ParseFloat("N/A"); ok {
		t.Fatal("N/A should be missing")
	}
	if _, ok := ParseFloat(""); ok {
		t.Fatal("empty should be missing")
	}
	v, ok := ParseFloat("12.5")
	if !ok || v != 12.5 {
		t.Fatalf("got %v %v", v, ok)
	}
}

func TestParseBoolish(t *testing.T) {
	v, ok := ParseBoolish("Run")
	if !ok || v != 1 {
		t.Fatalf("Run: got %v %v", v, ok)
	}
	v, ok = ParseBoolish("0")
	if !ok || v != 0 {
		t.Fatalf("0: got %v %v", v, ok)
	}
}

func TestParseVAPNumIntervalStats(t *testing.T) {
	const payload = `<ajax-response><apstamgr-stat>` +
		`<vap bssid="8c:7a:15:3e:21:d8" ssid="MyWiFi" num-interval-stats="1"/>` +
		`</apstamgr-stat></ajax-response>`
	vaps, err := parseStamgrVAPs([]byte(payload))
	if err != nil {
		t.Fatal(err)
	}
	if len(vaps) != 1 || vaps[0].NumIntervalStats != "1" {
		t.Fatalf("vaps=%+v", vaps)
	}
}

func TestParseVAPsKeepsUnmappedAttributes(t *testing.T) {
	const payload = `<ajax-response><apstamgr-stat>` +
		`<vap bssid="8c:7a:15:3e:21:d8" ssid="MyWiFi" vap-id="1" state="run"/>` +
		`<vap bssid="8c:7a:15:3e:21:d8" ssid="MyWiFi" vap-id="2"/>` +
		`</apstamgr-stat></ajax-response>`
	vaps, err := parseStamgrVAPs([]byte(payload))
	if err != nil {
		t.Fatal(err)
	}
	if len(vaps) != 2 {
		t.Fatalf("vaps=%+v", vaps)
	}
	if got := vaps[0].Extra; len(got) != 2 || got["vap-id"] != "1" || got["state"] != "run" {
		t.Fatalf("first extra=%v", got)
	}
	if got := vaps[1].Extra; len(got) != 1 || got["vap-id"] != "2" {
		t.Fatalf("second extra=%v", got)
	}
}
