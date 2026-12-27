package engine

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"github.com/jstar0/soseek/internal/core"
)

type resolver func(context.Context, string) ([]net.IPAddr, error)

// WithResolver replaces name lookups, for the development server and tests.
func (e *Engine) WithResolver(r func(context.Context, string) ([]net.IPAddr, error)) *Engine {
	if r != nil {
		e.resolve = r
	}
	return e
}

func defaultResolve(ctx context.Context, host string) ([]net.IPAddr, error) {
	return net.DefaultResolver.LookupIPAddr(ctx, host)
}

// validateURL validates all DNS answers. The remote extraction provider must
// independently enforce redirect/DNS policy; local validation cannot pin its DNS.
//
// Proxy software on a personal computer often answers every lookup with a
// placeholder from the benchmarking range. That says nothing about the real
// address, so it is accepted for a named host when a public reading service
// fetches the page and resolves the name itself. It stays blocked for literal
// addresses and for any other reader, which may sit inside a private network.
func (e *Engine) validateURL(ctx context.Context, raw string, remote bool) error {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return core.E("unsafe_url", "only absolute HTTP(S) URLs are permitted")
	}
	if u.User != nil {
		return core.E("unsafe_url", "URLs with embedded credentials are not permitted")
	}
	if u.Port() != "" && u.Port() != "80" && u.Port() != "443" {
		return core.E("unsafe_url", "only public HTTP(S) ports 80 and 443 are permitted")
	}
	h := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if h == "localhost" || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".internal") {
		return core.E("unsafe_url", "local network names are not permitted")
	}
	ips, err := e.resolve(ctx, h)
	if err != nil || len(ips) == 0 {
		return core.E("unsafe_url", "URL hostname could not be resolved")
	}
	_, literal := netip.ParseAddr(h)
	placeholder := remote && literal != nil
	for _, ip := range ips {
		a, ok := netip.AddrFromSlice(ip.IP)
		if !ok || !(publicIP(a) || (placeholder && benchmarkNetwork.Contains(a.Unmap()))) {
			if literal != nil && benchmarkNetwork.Contains(a.Unmap()) {
				return core.E("unsafe_url", "proxy software answered with a placeholder address, so this reader's target cannot be checked")
			}
			return core.E("unsafe_url", "URL resolves to a non-public address")
		}
	}
	return nil
}

var benchmarkNetwork = netip.MustParsePrefix("198.18.0.0/15")

// publicReader recognizes services that fetch pages from the public internet. A
// self-hosted or proxied reader cannot be told apart from an internal one here.
func publicReader(c core.Channel) bool {
	u, err := url.Parse(c.BaseURL)
	if err != nil || u.Scheme != "https" {
		return false
	}
	switch u.Hostname() {
	case "api.exa.ai", "mcp.exa.ai", "api.tavily.com", "api.firecrawl.dev", "r.jina.ai":
		return true
	}
	return false
}

var blockedNetworks = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"), netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"), netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24"), netip.MustParsePrefix("240.0.0.0/4"), netip.MustParsePrefix("2001:db8::/32"), netip.MustParsePrefix("64:ff9b::/96"), netip.MustParsePrefix("64:ff9b:1::/48"), netip.MustParsePrefix("2002::/16"),
}

func publicIP(a netip.Addr) bool {
	a = a.Unmap()
	if !a.IsGlobalUnicast() || a.IsPrivate() || a.IsLoopback() || a.IsLinkLocalUnicast() || a.IsLinkLocalMulticast() || a.IsUnspecified() {
		return false
	}
	for _, p := range blockedNetworks {
		if p.Contains(a) {
			return false
		}
	}
	return true
}
func (e *Engine) validateTargets(ctx context.Context, call core.Call, remote bool) error {
	if call.URL != "" {
		if err := e.validateURL(ctx, call.URL, remote); err != nil {
			return err
		}
	}
	var walk func(map[string]any) error
	checkValues := func(value any, keywordsAllowed bool) error {
		var values []string
		switch x := value.(type) {
		case string:
			values = []string{x}
		case []string:
			values = x
		case []any:
			for _, item := range x {
				str, ok := item.(string)
				if !ok {
					return core.E("invalid_parameter", "URL list must contain strings")
				}
				values = append(values, str)
			}
		default:
			return core.E("invalid_parameter", "URL target must be a string or list of strings")
		}
		for _, raw := range values {
			if keywordsAllowed {
				u, err := url.Parse(strings.TrimSpace(raw))
				looksURL := strings.Contains(raw, "://") || strings.HasPrefix(strings.TrimSpace(raw), "//") || (err == nil && u.Scheme != "")
				if !looksURL {
					continue
				}
			}
			if err := e.validateURL(ctx, raw, remote); err != nil {
				return err
			}
		}
		return nil
	}
	walk = func(m map[string]any) error {
		for k, v := range m {
			l := strings.ToLower(k)
			if _, name, namespaced := strings.Cut(l, "."); namespaced {
				l = name
			}
			if l == "url" || l == "urls" || l == "start_url" || l == "ids" {
				if err := checkValues(v, false); err != nil {
					return err
				}
			}
			if l == "subpagetarget" {
				if err := checkValues(v, true); err != nil {
					return err
				}
			}
			if (l == "allow_external" || l == "allowexternallinks") && v == true {
				return core.E("unsafe_crawl_scope", "following external crawl links is disabled because newly discovered targets cannot be validated before the upstream fetch")
			}
			if l == "schema" {
				continue
			}
			if m2, ok := v.(map[string]any); ok {
				if err := walk(m2); err != nil {
					return err
				}
			}
			if list, ok := v.([]any); ok {
				for _, item := range list {
					if nested, ok := item.(map[string]any); ok {
						if err := walk(nested); err != nil {
							return err
						}
					}
				}
			}
		}
		return nil
	}
	if err := walk(call.Input); err != nil {
		return err
	}
	return walk(call.Options)
}

type quota struct {
	rpm, concurrency, inflight int
	timestamps                 []time.Time
	coolUntil                  time.Time
	authBlocked                bool
}

// briefWait is how long a request waits for a service that asked for a pause,
// instead of counting it as unavailable.
const briefWait = 2 * time.Second

func (e *Engine) acquire(ctx context.Context, c core.Channel) (func(), error) {
	g := c.QuotaGroup
	if g == "" {
		g = c.ID
	}
	for {
		e.mu.Lock()
		q := e.groups[g]
		if q == nil {
			q = &quota{rpm: c.RPM, concurrency: c.Concurrency}
			e.groups[g] = q
		}
		now := time.Now()
		if q.authBlocked {
			e.mu.Unlock()
			return nil, core.E("credential_quarantined", "shared credential group is disabled after an authentication failure")
		}
		pause := q.coolUntil.Sub(now)
		if deadline, ok := ctx.Deadline(); pause > briefWait || pause > 0 && ok && pause >= time.Until(deadline) {
			seconds := int(pause.Seconds()) + 1
			e.mu.Unlock()
			return nil, &core.Error{Code: "quota_cooling_down", Message: "shared quota group is cooling down after rate limiting", RetryAfterSeconds: seconds}
		}
		for len(q.timestamps) > 0 && now.Sub(q.timestamps[0]) >= time.Minute {
			q.timestamps = q.timestamps[1:]
		}
		if pause <= 0 && (q.concurrency <= 0 || q.inflight < q.concurrency) && (q.rpm <= 0 || len(q.timestamps) < q.rpm) {
			q.inflight++
			q.timestamps = append(q.timestamps, now)
			e.mu.Unlock()
			return func() { e.mu.Lock(); q.inflight--; e.mu.Unlock() }, nil
		}
		wait := max(pause, 50*time.Millisecond)
		if q.rpm > 0 && len(q.timestamps) >= q.rpm {
			wait = max(wait, time.Until(q.timestamps[0].Add(time.Minute)))
		}
		e.mu.Unlock()
		if deadline, ok := ctx.Deadline(); ok && wait >= time.Until(deadline) {
			return nil, serviceBusy(c, wait) // it could only wait and then fail
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}

// queued tells how long the next request to a channel has to wait because its
// requests for this minute are used up.
func (e *Engine) queued(c core.Channel) time.Duration {
	g := c.QuotaGroup
	if g == "" {
		g = c.ID
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	q := e.groups[g]
	if q == nil || q.rpm <= 0 || len(q.timestamps) < q.rpm {
		return 0
	}
	return max(0, time.Until(q.timestamps[len(q.timestamps)-q.rpm].Add(time.Minute)))
}

func serviceBusy(c core.Channel, wait time.Duration) *core.Error {
	seconds := int(wait.Seconds()) + 1
	return &core.Error{Code: "service_busy", Message: fmt.Sprintf("%s takes %d requests a minute here; the next can start in %d seconds", c.Provider, c.RPM, seconds), Retryable: true, RetryAfterSeconds: seconds}
}

func (e *Engine) cool(c core.Channel, err *core.Error) {
	if err != nil && err.Code == "upstream_authentication" {
		g := c.QuotaGroup
		if g == "" {
			g = c.ID
		}
		e.mu.Lock()
		if q := e.groups[g]; q != nil {
			q.authBlocked = true
		}
		e.mu.Unlock()
		return
	}
	if err == nil || !(err.Code == "rate_limited" || err.Code == "upstream_rate_limited" || err.Code == "upstream_quota" || err.Code == "http_429" || err.RetryAfterSeconds > 0) {
		return
	}
	g := c.QuotaGroup
	if g == "" {
		g = c.ID
	}
	wait := err.RetryAfterSeconds
	if wait <= 0 {
		wait = 60
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if q := e.groups[g]; q != nil {
		until := time.Now().Add(time.Duration(wait) * time.Second)
		if until.After(q.coolUntil) {
			q.coolUntil = until
		}
	}
}

// cooling tells how long a channel still has to wait after rate limiting.
func (e *Engine) cooling(c core.Channel) time.Duration {
	g := c.QuotaGroup
	if g == "" {
		g = c.ID
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if q := e.groups[g]; q != nil {
		return max(0, time.Until(q.coolUntil))
	}
	return 0
}

func (e *Engine) groupUnavailable(c core.Channel) string {
	g := c.QuotaGroup
	if g == "" {
		g = c.ID
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if q := e.groups[g]; q != nil {
		if q.authBlocked {
			return "credential_quarantined"
		}
		if time.Until(q.coolUntil) > briefWait {
			return "quota_cooling_down"
		}
	}
	return ""
}
