package api

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jstar0/soseek/internal/core"
	"github.com/jstar0/soseek/internal/credentials"
	"github.com/jstar0/soseek/internal/store"
)

// Console holds the tickets that let "soseek open" sign a browser in without
// showing the token. A ticket works once, for one minute, and lives only in
// memory. Other users of a computer can see the link while the browser starts, so
// a ticket that comes back also ends the session it opened.
type Console struct {
	mu     sync.Mutex
	issued map[string]ticket
	used   time.Time
}
type ticket struct {
	token   string
	expires time.Time
	session string // what it opened
	twice   bool
}

// LastUsed is when a signed-in page last asked for something.
func (t *Console) LastUsed() time.Time {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.used
}

func (t *Console) touch() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.used = time.Now()
}

const ticketLife = time.Minute

func (t *Console) issue(token string) (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	id := base64.RawURLEncoding.EncodeToString(b)
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	for key, old := range t.issued {
		if now.After(old.expires) {
			delete(t.issued, key)
		}
	}
	if len(t.issued) >= 100 {
		return "", core.E("rate_limited", "too many open sign-in links; wait one minute")
	}
	if t.issued == nil {
		t.issued = map[string]ticket{}
	}
	t.issued[id] = ticket{token: token, expires: now.Add(ticketLife)}
	return id, nil
}

// redeem returns the token behind a ticket the first time. After that it returns
// the session that the first use opened.
func (t *Console) redeem(id string) (token, session string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	v, known := t.issued[id]
	if !known || time.Now().After(v.expires) {
		return "", ""
	}
	token, v.token, v.twice = v.token, "", v.token == ""
	t.issued[id] = v
	return token, v.session
}

// opened notes the session of a ticket. It reports false if the ticket came back
// in the meantime.
func (t *Console) opened(id, session string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	v := t.issued[id]
	v.session = session
	t.issued[id] = v
	return !v.twice
}

func (s *Server) issueTicket(w http.ResponseWriter, r *http.Request) {
	admin, err := s.db.IsAdmin(r.Context(), principal(r).ID)
	if err != nil {
		fail(w, err)
		return
	}
	if !admin {
		fail(w, core.E("forbidden", "this access token may not open the console"))
		return
	}
	id, err := s.console.issue(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, http.StatusOK, map[string]any{"ticket": id, "expires_in": int(ticketLife.Seconds())})
}

func (s *Server) spending(w http.ResponseWriter, r *http.Request) {
	days := 30
	if v := r.URL.Query().Get("days"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			fail(w, core.E("invalid_request", "days must be a number"))
			return
		}
		days = n
	}
	data, err := s.db.Spending(r.Context(), principal(r).ID, days)
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, http.StatusOK, data)
}

type service struct {
	ID         string                `json:"id"`
	Provider   string                `json:"provider"`
	Model      string                `json:"model,omitempty"`
	Host       string                `json:"host"`
	Operations []string              `json:"operations"`
	State      string                `json:"state"`
	Role       string                `json:"role,omitempty"`
	Statistics store.ServiceStats    `json:"statistics"`
	Credential *credentials.Metadata `json:"credential,omitempty"`
}

// services joins what the console needs to judge one service: its place in the
// routing, its key, its state, and how its calls of the last day went.
func (s *Server) services(w http.ResponseWriter, r *http.Request) {
	statistics, err := s.db.ServiceStatistics(r.Context(), principal(r).ID, time.Now().Add(-24*time.Hour))
	if err != nil {
		fail(w, err)
		return
	}
	keys := map[string]*credentials.Metadata{}
	if s.credentials != nil {
		list, err := s.credentials.List()
		if err != nil {
			fail(w, err)
			return
		}
		for i := range list {
			for _, channel := range list[i].Channels {
				keys[channel] = &list[i]
			}
		}
	}
	items := []service{}
	for _, c := range s.cfg.Channels {
		role := ""
		if c.ID == s.cfg.PlannerChannel {
			role = "leading"
		}
		for _, id := range s.cfg.PlannerFallbacks {
			if c.ID == id {
				role = "fallback"
			}
		}
		host := c.BaseURL
		if _, rest, ok := strings.Cut(host, "://"); ok {
			host, _, _ = strings.Cut(rest, "/")
		}
		items = append(items, service{ID: c.ID, Provider: c.Provider, Model: c.Model, Host: host, Operations: c.Operations, State: s.engine.ChannelState(c), Role: role, Statistics: statistics[c.ID], Credential: keys[c.ID]})
	}
	reply(w, http.StatusOK, map[string]any{"items": items, "search_order": s.cfg.SearchOrder, "read_order": s.cfg.ReadOrder})
}
