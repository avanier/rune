package unleashed

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestLoginAndCmdStat(t *testing.T) {
	var cmdstatHits atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/":
			http.Redirect(w, r, "/admin/login.jsp", http.StatusFound)
		case r.Method == http.MethodGet && r.URL.Path == "/admin/login.jsp":
			if r.URL.Query().Get("username") == "" {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("login form"))
				return
			}
			if r.URL.Query().Get("username") != "admin" || r.URL.Query().Get("password") != "secret" {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("bad login"))
				return
			}
			w.Header().Set("HTTP_X_CSRF_TOKEN", "csrf-token-1")
			http.Redirect(w, r, "/admin/", http.StatusFound)
		case r.Method == http.MethodPost && r.URL.Path == "/admin/_cmdstat.jsp":
			cmdstatHits.Add(1)
			if r.Header.Get("X-CSRF-Token") != "csrf-token-1" {
				t.Errorf("missing CSRF token, got %q", r.Header.Get("X-CSRF-Token"))
			}
			body, _ := io.ReadAll(r.Body)
			if strings.Contains(string(body), "comp='system'") {
				_, _ = w.Write([]byte(`<ajax-response><response type="object">` +
					`<identity name="Lab-Unleashed"/><sysinfo version="200.15.6.212.27" serial="1" ` +
					`model="Unleashed" mem_total="100" mem_free="40" cpu_busy="2" cpu_total="10" ` +
					`uptime="1000" maxap="25" max_connect_ap="3"/></response></ajax-response>`))
				return
			}
			if strings.Contains(string(body), "<ap LEVEL='2'") {
				_, _ = w.Write([]byte(`<ajax-response><apstamgr-stat>` +
					`<ap mac="8c:7a:15:3e:21:d0" devname="AnR650" model="r650" state="1" num-sta="2" ` +
					`cpu_util="15" mem_avail="50" mem_total="100" uptime="500" current-temperature="42" ` +
					`lan_stats_rx_byte="1000" lan_stats_tx_byte="2000">` +
					`<radio radio-id="0" radio-type="ng" channel="6" channelization="20" tx-power="10" ` +
					`enabled="1" num-sta="1" noisefloor="-95" airtime-busy="0.1" total-rx-bytes="10" ` +
					`total-tx-bytes="20" radio-total-retries="1"/></ap>` +
					`</apstamgr-stat></ajax-response>`))
				return
			}
			if strings.Contains(string(body), "<vap ") {
				_, _ = w.Write([]byte(`<ajax-response><apstamgr-stat>` +
					`<vap bssid="8c:7a:15:3e:21:d8" ssid="MyWiFi" ap="8c:7a:15:3e:21:d0" ` +
					`radio-type="ng" vap-up="1" num-sta="2" tx-bytes="100" rx-bytes="200"/>` +
					`</apstamgr-stat></ajax-response>`))
				return
			}
			if strings.Contains(string(body), "<client ") {
				_, _ = w.Write([]byte(`<ajax-response><apstamgr-stat>` +
					`<client mac="f0:1d:ab:ad:d0:0d" ap="8c:7a:15:3e:21:d0" ssid="MyWiFi" vlan="6" ` +
					`radio-type="ng" channel="6" avg-rssi="-50" received-signal-strength="-50" ` +
					`noise-floor="-95" total-rx-bytes="1234" total-tx-bytes="567"/>` +
					`</apstamgr-stat></ajax-response>`))
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client, err := NewClient(Options{
		URL:         srv.URL,
		Username:    "admin",
		Password:    "secret",
		TLSInsecure: true,
		Timeout:     5 * time.Second,
		HTTPClient:  noRedirectClient(srv),
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	if err := client.Login(ctx); err != nil {
		t.Fatalf("login: %v", err)
	}

	sys, err := client.GetSystem(ctx)
	if err != nil {
		t.Fatalf("system: %v", err)
	}
	if sys.Identity.Name != "Lab-Unleashed" {
		t.Fatalf("identity=%q", sys.Identity.Name)
	}
	got := NormalizeVersion(sys.Sysinfo.Version, sys.Sysinfo.VersionNum, sys.Sysinfo.BuildNum)
	if got != "200.15.6.212.27" {
		t.Fatalf("version=%q", got)
	}

	aps, err := client.GetAPStats(ctx)
	if err != nil {
		t.Fatalf("aps: %v", err)
	}
	if len(aps) != 1 || aps[0].MAC != "8c:7a:15:3e:21:d0" || len(aps[0].Radios) != 1 {
		t.Fatalf("aps=%+v", aps)
	}

	vaps, err := client.GetVAPStats(ctx)
	if err != nil {
		t.Fatalf("vaps: %v", err)
	}
	if len(vaps) != 1 || vaps[0].SSID != "MyWiFi" {
		t.Fatalf("vaps=%+v", vaps)
	}

	clients, err := client.GetClientStats(ctx)
	if err != nil {
		t.Fatalf("clients: %v", err)
	}
	if len(clients) != 1 || clients[0].MAC != "f0:1d:ab:ad:d0:0d" {
		t.Fatalf("clients=%+v", clients)
	}

	if cmdstatHits.Load() < 4 {
		t.Fatalf("expected cmdstat calls, got %d", cmdstatHits.Load())
	}
}

func TestLoginIncorrect(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/admin/login.jsp", http.StatusFound)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("nope"))
	}))
	defer srv.Close()

	client, err := NewClient(Options{
		URL: srv.URL, Username: "admin", Password: "bad", TLSInsecure: true,
		HTTPClient: noRedirectClient(srv),
	})
	if err != nil {
		t.Fatal(err)
	}
	err = client.Login(context.Background())
	if err == nil || !strings.Contains(err.Error(), "login incorrect") {
		t.Fatalf("got %v", err)
	}
}

func TestCmdStatReloginOn302(t *testing.T) {
	var posts atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			http.Redirect(w, r, "/admin/login.jsp", http.StatusFound)
		case "/admin/login.jsp":
			if r.URL.Query().Get("username") == "" {
				w.WriteHeader(http.StatusOK)
				return
			}
			w.Header().Set("HTTP_X_CSRF_TOKEN", "tok")
			http.Redirect(w, r, "/admin/", http.StatusFound)
		case "/admin/_cmdstat.jsp":
			n := posts.Add(1)
			if n == 1 {
				http.Redirect(w, r, "/admin/login.jsp", http.StatusFound)
				return
			}
			_, _ = w.Write([]byte(`<ajax-response><response><identity name="X"/>` +
				`<sysinfo version="200.15.6.212.27"/></response></ajax-response>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client, err := NewClient(Options{
		URL: srv.URL, Username: "admin", Password: "secret", TLSInsecure: true,
		HTTPClient: noRedirectClient(srv),
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := client.Login(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.GetSystem(ctx); err != nil {
		t.Fatal(err)
	}
	if posts.Load() < 2 {
		t.Fatalf("expected re-login cmdstat, got %d", posts.Load())
	}
}

func noRedirectClient(srv *httptest.Server) *http.Client {
	return &http.Client{
		Timeout:   5 * time.Second,
		Jar:       srv.Client().Jar,
		Transport: srv.Client().Transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}
