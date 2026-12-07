package proxy

import (
	"strings"
	"sync"
	"time"
)

// Guard implements per-IP rate limiting, brute-force detection and temporary bans.
type Guard struct {
	mu          sync.Mutex
	RPS         float64       // sustained requests per second per IP
	Burst       float64       // bucket size
	FailLimit   int           // failed auth / blocked paths before a ban
	LoginLimit  int           // POSTs to login pages before a ban
	Window      time.Duration // counting window
	BanDuration time.Duration
	buckets     map[string]*bucket
	counters    map[string]*counter
	bans        map[string]time.Time
	now         func() time.Time
}

type bucket struct {
	tokens float64
	last   time.Time
}

type counter struct {
	fails, logins int
	start         time.Time
}

// NewGuard returns a guard with production defaults.
func NewGuard() *Guard {
	return &Guard{RPS: 25, Burst: 100, FailLimit: 20, LoginLimit: 15, Window: 10 * time.Minute, BanDuration: 30 * time.Minute,
		buckets: map[string]*bucket{}, counters: map[string]*counter{}, bans: map[string]time.Time{}, now: time.Now}
}

// Banned reports whether ip is banned.
func (g *Guard) Banned(ip string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	until, ok := g.bans[ip]
	if !ok {
		return false
	}
	if g.now().After(until) {
		delete(g.bans, ip)
		return false
	}
	return true
}

// Allow consumes a token for ip.
func (g *Guard) Allow(ip string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	n := g.now()
	b, ok := g.buckets[ip]
	if !ok {
		b = &bucket{tokens: g.Burst, last: n}
		g.buckets[ip] = b
		if len(g.buckets) > 50000 {
			g.gcLocked(n)
		}
	}
	b.tokens += n.Sub(b.last).Seconds() * g.RPS
	if b.tokens > g.Burst {
		b.tokens = g.Burst
	}
	b.last = n
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func (g *Guard) gcLocked(n time.Time) {
	for k, b := range g.buckets {
		if n.Sub(b.last) > time.Minute {
			delete(g.buckets, k)
		}
	}
}

func (g *Guard) counterLocked(ip string) *counter {
	n := g.now()
	c, ok := g.counters[ip]
	if !ok || n.Sub(c.start) > g.Window {
		c = &counter{start: n}
		g.counters[ip] = c
	}
	return c
}

// RecordFailure counts a failed authentication or forbidden access. Returns true when the IP becomes banned.
func (g *Guard) RecordFailure(ip string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	c := g.counterLocked(ip)
	c.fails++
	if c.fails >= g.FailLimit {
		g.bans[ip] = g.now().Add(g.BanDuration)
		delete(g.counters, ip)
		return true
	}
	return false
}

// RecordLogin counts a POST to a login page. Returns true when the IP becomes banned.
func (g *Guard) RecordLogin(ip string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	c := g.counterLocked(ip)
	c.logins++
	if c.logins >= g.LoginLimit {
		g.bans[ip] = g.now().Add(g.BanDuration)
		delete(g.counters, ip)
		return true
	}
	return false
}

// Ban bans an IP manually.
func (g *Guard) Ban(ip string, d time.Duration) {
	g.mu.Lock()
	g.bans[ip] = g.now().Add(d)
	g.mu.Unlock()
}

// Unban removes a ban.
func (g *Guard) Unban(ip string) {
	g.mu.Lock()
	delete(g.bans, ip)
	g.mu.Unlock()
}

// Bans returns active bans.
func (g *Guard) Bans() map[string]time.Time {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := map[string]time.Time{}
	n := g.now()
	for k, v := range g.bans {
		if v.After(n) {
			out[k] = v
		}
	}
	return out
}

// IsLoginPath reports whether a path looks like an authentication endpoint.
func IsLoginPath(p string) bool {
	p = strings.ToLower(p)
	for _, k := range []string{"login", "signin", "connexion", "auth", "wp-login", "session"} {
		if strings.Contains(p, k) {
			return true
		}
	}
	return false
}

// PathBlocked reports whether p matches one of the blocked patterns
// ("/prefix" or "*.ext"), case-insensitively.
func PathBlocked(p string, patterns []string) bool {
	lp := strings.ToLower(p)
	for _, pat := range patterns {
		pat = strings.ToLower(strings.TrimSpace(pat))
		if pat == "" {
			continue
		}
		if strings.HasPrefix(pat, "*.") {
			if strings.HasSuffix(lp, pat[1:]) {
				return true
			}
			continue
		}
		if strings.HasSuffix(pat, "/") {
			if strings.Contains(lp, pat) {
				return true
			}
			continue
		}
		if lp == pat || strings.HasPrefix(lp, pat+"/") || strings.Contains(lp, pat+"/") || strings.HasSuffix(lp, pat) {
			return true
		}
	}
	return false
}
