package local

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/jstar0/soseek/internal/core"
	"github.com/jstar0/soseek/internal/provider"
)

//go:embed presets/*.json
var presetFiles embed.FS

// Preset describes one service. Adding a service with a JSON API takes one such
// file and no Go code; "soseek local add --from FILE" reads the same format.
type Preset struct {
	Name    string       `json:"name,omitempty"`
	Title   string       `json:"title"`
	Key     string       `json:"key,omitempty"` // required (default), optional, or none
	KeyEnv  string       `json:"key_env,omitempty"`
	KeyURL  string       `json:"key_url,omitempty"`
	Note    string       `json:"note,omitempty"`
	Channel core.Channel `json:"channel"`
}

func (p Preset) IsModel() bool { return provider.CanPlan(p.Name) }

// Presets lists the names that need no file.
func Presets() []string {
	entries, _ := presetFiles.ReadDir("presets")
	names := []string{}
	for _, entry := range entries {
		names = append(names, strings.TrimSuffix(entry.Name(), ".json"))
	}
	sort.Strings(names)
	return names
}

func LoadPreset(name string) (Preset, error) {
	data, err := presetFiles.ReadFile("presets/" + name + ".json")
	if err != nil || !provider.ValidName(name) {
		return Preset{}, fmt.Errorf("unknown service %q; choose one of %s, or describe another with --from FILE", name, strings.Join(Presets(), ", "))
	}
	return parsePreset(name, data)
}

func ReadPreset(path string) (Preset, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Preset{}, err
	}
	p, err := parsePreset("", data)
	if err != nil {
		return p, fmt.Errorf("%s: %w", path, err)
	}
	return p, nil
}

func parsePreset(name string, data []byte) (Preset, error) {
	var p Preset
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&p); err != nil {
		return p, fmt.Errorf("invalid service description: %w", err)
	}
	if d.Decode(new(any)) != io.EOF {
		return p, fmt.Errorf("a service description contains one JSON object")
	}
	if name != "" {
		p.Name = name
	}
	if !provider.ValidName(p.Name) {
		return p, fmt.Errorf("a service description needs a short lowercase name")
	}
	// A description may come from someone else. It names a host, but it must not
	// be able to choose which local secret is sent there.
	if p.Channel.KeyFile != "" || p.Channel.KeyEnv != "" {
		return p, fmt.Errorf("a service description cannot reference a key; pass the key separately")
	}
	if name == "" && p.KeyEnv != "" {
		return p, fmt.Errorf("key_env is reserved for built-in services; use --key-env")
	}
	switch p.Key {
	case "":
		p.Key = "required"
	case "required", "optional", "none":
	default:
		return p, fmt.Errorf("key must be required, optional, or none")
	}
	p.Channel.ID, p.Channel.Provider = p.Name, p.Name
	if p.Channel.CostBounds == nil {
		p.Channel.CostBounds = map[string]int64{}
	}
	return p, nil
}
