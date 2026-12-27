package api

import (
	"context"
	"net/http"

	"github.com/jstar0/soseek/internal/core"
)

// Setup changes which services soseek uses. Only the service on the user's own
// computer has one; a deployment is configured by the person who runs it.
type Setup interface {
	Services() ([]SetupService, error)
	// AddKey stores a key after the service has accepted it.
	AddKey(ctx context.Context, name, key string) (SetupResult, error)
	UseWithoutKey(name string) error
	// StopKeyless turns off every service that is used without a key.
	StopKeyless() error
	Remove(name string) error
}

// SetupService is one service on the setup page. It never carries a key.
type SetupService struct {
	Name       string   `json:"name"`
	Title      string   `json:"title"`
	State      string   `json:"state"`        // key, keyless, or off
	NeedsNoKey bool     `json:"needs_no_key"` // it can be used without a key
	Operations []string `json:"operations"`
	KeyURL     string   `json:"key_url"`
	FreeEN     string   `json:"free_en"`
	FreeZH     string   `json:"free_zh"`
	Card       string   `json:"card"` // whether signing up asks for a card: yes, no, maybe, or unknown
	BuyURL     string   `json:"buy_url"`
}

// SetupResult tells whether a key that was accepted can be used right now.
type SetupResult struct {
	UsedUp bool `json:"used_up"`
}

// WithSetup adds the setup page to the console.
func (s *Server) WithSetup(setup Setup, checked string) *Server {
	s.setup, s.offersChecked = setup, checked
	return s
}

func (s *Server) registerSetup(mux *http.ServeMux) {
	handle := func(pattern string, next func(http.ResponseWriter, *http.Request) error) {
		mux.Handle(pattern, s.admin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if s.setup == nil {
				fail(w, core.E("not_found", "services are configured on the server"))
				return
			}
			if err := next(w, r); err != nil {
				fail(w, err)
			}
		})))
	}
	list := func(w http.ResponseWriter, _ *http.Request) error {
		items, err := s.setup.Services()
		if err == nil {
			reply(w, 200, map[string]any{"items": items, "checked": s.offersChecked})
		}
		return err
	}
	handle("GET /admin/api/setup", list)
	handle("PUT /admin/api/setup/{name}", func(w http.ResponseWriter, r *http.Request) error {
		var input struct {
			Key string `json:"key"`
		}
		if err := decode(w, r, &input); err != nil {
			return err
		}
		result, err := s.setup.AddKey(r.Context(), r.PathValue("name"), input.Key)
		if err == nil {
			reply(w, 200, result)
		}
		return err
	})
	handle("POST /admin/api/setup/{name}/keyless", func(w http.ResponseWriter, r *http.Request) error {
		err := s.setup.UseWithoutKey(r.PathValue("name"))
		if err == nil {
			reply(w, 200, map[string]bool{"ok": true})
		}
		return err
	})
	handle("DELETE /admin/api/setup/keyless", func(w http.ResponseWriter, _ *http.Request) error {
		err := s.setup.StopKeyless()
		if err == nil {
			reply(w, 200, map[string]bool{"ok": true})
		}
		return err
	})
	handle("DELETE /admin/api/setup/{name}", func(w http.ResponseWriter, r *http.Request) error {
		err := s.setup.Remove(r.PathValue("name"))
		if err == nil {
			reply(w, 200, map[string]bool{"ok": true})
		}
		return err
	})
}
