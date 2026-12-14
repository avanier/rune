package unleashed

import (
	"context"
	"crypto/tls"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Options configures an Unleashed AJAX client.
type Options struct {
	URL         string
	Username    string
	Password    string
	TLSInsecure bool
	Timeout     time.Duration
	HTTPClient  *http.Client
}

// Client talks to a Ruckus Unleashed controller AJAX API.
type Client struct {
	baseURL  *url.URL
	username string
	password string
	http     *http.Client
	mu       sync.Mutex
}

// NewClient builds a client. Login must be called before AJAX requests.
func NewClient(opts Options) (*Client, error) {
	if opts.URL == "" {
		return nil, fmt.Errorf("url is required")
	}
	u, err := url.Parse(opts.URL)
	if err != nil {
		return nil, fmt.Errorf("parse url: %w", err)
	}
	if u.Scheme == "" {
		u.Scheme = "https"
	}
	if u.Host == "" {
		return nil, fmt.Errorf("url host is required")
	}

	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 2 * time.Minute
	}

	httpClient := opts.HTTPClient
	if httpClient == nil {
		jar, err := cookiejar.New(nil)
		if err != nil {
			return nil, fmt.Errorf("cookie jar: %w", err)
		}
		transport := http.DefaultTransport.(*http.Transport).Clone()
		if opts.TLSInsecure {
			transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // intentional for lab controllers
		}
		httpClient = &http.Client{
			Timeout:   timeout,
			Jar:       jar,
			Transport: transport,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
	}

	return &Client{
		baseURL:  u,
		username: opts.Username,
		password: opts.Password,
		http:     httpClient,
	}, nil
}

// Close releases idle HTTP connections.
func (c *Client) Close() {
	c.http.CloseIdleConnections()
}

// Login authenticates and stores the CSRF token on the client.
func (c *Client) Login(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.loginLocked(ctx)
}

func (c *Client) loginLocked(ctx context.Context) error {
	root := c.baseURL.ResolveReference(&url.URL{Path: "/"})
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, root.String(), nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("locate admin: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	loc := resp.Header.Get("Location")
	if loc == "" {
		return fmt.Errorf("locate admin: missing Location header (status %d)", resp.StatusCode)
	}
	loginURL, err := resp.Request.URL.Parse(loc)
	if err != nil {
		return fmt.Errorf("parse login location: %w", err)
	}

	// Unleashed member -> master redirect lands on "/".
	if loginURL.Path == "/" || loginURL.Path == "" {
		req, err = http.NewRequestWithContext(ctx, http.MethodGet, loginURL.String(), nil)
		if err != nil {
			return err
		}
		resp, err = c.http.Do(req)
		if err != nil {
			return fmt.Errorf("follow master redirect: %w", err)
		}
		defer resp.Body.Close()
		_, _ = io.Copy(io.Discard, resp.Body)
		loc = resp.Header.Get("Location")
		if loc == "" {
			return fmt.Errorf("follow master redirect: missing Location header")
		}
		loginURL, err = resp.Request.URL.Parse(loc)
		if err != nil {
			return fmt.Errorf("parse master login location: %w", err)
		}
	}

	name := loginURL.Path
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	if name == "index.html" || name == "wizard.jsp" {
		return fmt.Errorf("controller is rebuilding or in setup wizard")
	}

	adminBase := loginURL.ResolveReference(&url.URL{Path: "./"})
	c.baseURL = adminBase

	q := loginURL.Query()
	q.Set("username", c.username)
	q.Set("password", c.password)
	q.Set("ok", "Log In")
	loginURL.RawQuery = q.Encode()

	req, err = http.NewRequestWithContext(ctx, http.MethodGet, loginURL.String(), nil)
	if err != nil {
		return err
	}
	resp, err = c.http.Do(req)
	if err != nil {
		return fmt.Errorf("login: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode == http.StatusOK {
		return fmt.Errorf("login incorrect")
	}

	csrf := resp.Header.Get("HTTP_X_CSRF_TOKEN")
	if csrf == "" {
		csrf = resp.Header.Get("X-CSRF-Token")
	}
	if csrf != "" {
		c.setCSRF(csrf)
	}
	return nil
}

func (c *Client) setCSRF(token string) {
	base := c.http.Transport
	if rt, ok := base.(*csrfRoundTripper); ok {
		base = rt.base
	}
	c.http.Transport = &csrfRoundTripper{base: base, token: token}
}

type csrfRoundTripper struct {
	base  http.RoundTripper
	token string
}

func (r *csrfRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("X-CSRF-Token", r.token)
	base := r.base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(req)
}

// CmdStat posts an AJAX getstat/docmd payload to _cmdstat.jsp.
func (c *Client) CmdStat(ctx context.Context, body string) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cmdStatLocked(ctx, body, false)
}

func (c *Client) cmdStatLocked(ctx context.Context, body string, retrying bool) ([]byte, error) {
	endpoint := c.baseURL.ResolveReference(&url.URL{Path: "_cmdstat.jsp"})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "text/xml")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode == http.StatusFound || resp.StatusCode == http.StatusMovedPermanently || resp.StatusCode == http.StatusSeeOther {
		if retrying {
			return nil, fmt.Errorf("session redirected after re-login")
		}
		if err := c.loginLocked(ctx); err != nil {
			return nil, fmt.Errorf("re-login: %w", err)
		}
		return c.cmdStatLocked(ctx, body, true)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("cmdstat status %d", resp.StatusCode)
	}
	if len(bytesTrimSpace(data)) == 0 {
		return nil, fmt.Errorf("cmdstat empty response")
	}
	return data, nil
}

func bytesTrimSpace(b []byte) []byte {
	return []byte(strings.TrimSpace(string(b)))
}

// GetSystem fetches identity and sysinfo.
func (c *Client) GetSystem(ctx context.Context) (System, error) {
	const req = `<ajax-request action='getstat' comp='system'><identity/><sysinfo/></ajax-request>`
	data, err := c.CmdStat(ctx, req)
	if err != nil {
		return System{}, err
	}
	var parsed SystemResponse
	if err := xml.Unmarshal(data, &parsed); err != nil {
		if sys, err2 := parseSystemLoose(data); err2 == nil {
			return sys, nil
		}
		return System{}, fmt.Errorf("parse system: %w", err)
	}
	sys := System{Identity: parsed.Response.Identity, Sysinfo: parsed.Response.Sysinfo}
	if sys.Sysinfo.Version == "" && sys.Sysinfo.VersionNum == "" && sys.Identity.Name == "" {
		if loose, err := parseSystemLoose(data); err == nil {
			return loose, nil
		}
	}
	return sys, nil
}

func parseSystemLoose(data []byte) (System, error) {
	// Fall back to finding elements anywhere in the document.
	decoder := xml.NewDecoder(strings.NewReader(string(data)))
	var out System
	for {
		tok, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return System{}, err
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch se.Name.Local {
		case "identity":
			var id Identity
			if err := decoder.DecodeElement(&id, &se); err != nil {
				return System{}, err
			}
			out.Identity = id
		case "sysinfo":
			var si Sysinfo
			if err := decoder.DecodeElement(&si, &se); err != nil {
				return System{}, err
			}
			out.Sysinfo = si
		}
	}
	if out.Sysinfo.Version == "" && out.Sysinfo.VersionNum == "" && out.Identity.Name == "" {
		return System{}, fmt.Errorf("system payload missing identity/sysinfo")
	}
	return out, nil
}

// GetAPStats fetches LEVEL=2 AP statistics (includes radios).
func (c *Client) GetAPStats(ctx context.Context) ([]AP, error) {
	const req = `<ajax-request action='getstat' comp='stamgr' enable-gzip='0'><ap LEVEL='2' /></ajax-request>`
	data, err := c.CmdStat(ctx, req)
	if err != nil {
		return nil, err
	}
	return parseStamgrAPs(data)
}

// GetVAPStats fetches LEVEL=1 VAP statistics.
func (c *Client) GetVAPStats(ctx context.Context) ([]VAP, error) {
	const req = `<ajax-request action='getstat' comp='stamgr' enable-gzip='0' caller='SCI'><vap INTERVAL-STATS='no' LEVEL='1' /></ajax-request>`
	data, err := c.CmdStat(ctx, req)
	if err != nil {
		return nil, err
	}
	return parseStamgrVAPs(data)
}

// GetClientStats fetches LEVEL=2 client statistics.
func (c *Client) GetClientStats(ctx context.Context) ([]Station, error) {
	const req = `<ajax-request action='getstat' comp='stamgr' enable-gzip='0'><client LEVEL='2' /></ajax-request>`
	data, err := c.CmdStat(ctx, req)
	if err != nil {
		return nil, err
	}
	return parseStamgrClients(data)
}

func parseStamgrAPs(data []byte) ([]AP, error) {
	var parsed StamgrResponse
	if err := xml.Unmarshal(data, &parsed); err == nil && len(parsed.Stat.APs) > 0 {
		return parsed.Stat.APs, nil
	}
	aps, err := collectElements[AP](data, "ap")
	if err != nil {
		return nil, fmt.Errorf("parse ap stats: %w", err)
	}
	return aps, nil
}

func parseStamgrVAPs(data []byte) ([]VAP, error) {
	var parsed StamgrResponse
	if err := xml.Unmarshal(data, &parsed); err == nil && len(parsed.Stat.VAPs) > 0 {
		return parsed.Stat.VAPs, nil
	}
	vaps, err := collectElements[VAP](data, "vap")
	if err != nil {
		return nil, fmt.Errorf("parse vap stats: %w", err)
	}
	return vaps, nil
}

func parseStamgrClients(data []byte) ([]Station, error) {
	var parsed StamgrResponse
	if err := xml.Unmarshal(data, &parsed); err == nil && len(parsed.Stat.Clients) > 0 {
		return parsed.Stat.Clients, nil
	}
	clients, err := collectElements[Station](data, "client")
	if err != nil {
		return nil, fmt.Errorf("parse client stats: %w", err)
	}
	return clients, nil
}

func collectElements[T any](data []byte, local string) ([]T, error) {
	decoder := xml.NewDecoder(strings.NewReader(string(data)))
	var out []T
	for {
		tok, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != local {
			continue
		}
		var item T
		if err := decoder.DecodeElement(&item, &se); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
}
