package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jstar0/soseek/skills"
)

const skillUsage = `Usage: soseek skill [more | install [--dir DIRECTORY]] [--json]

Alone, prints the instructions that tell an agent how to use soseek. more prints
what they leave out: set-up, services and their options, long tasks, and costs.

install saves them where Claude Code (~/.claude/skills) and Codex and other
agents (~/.agents/skills) look for skills, for each of these that is used here.
Run it again after updating soseek.

Options for install:
  --dir DIRECTORY   The skills directory of another agent
  --json            Output one JSON object
`

// agents are the places where agents look for the skills of a user. A place is
// used when one of the directories next to it shows that the agent is there.
var agents = []struct {
	name, skills string
	signs        []string
}{
	{"Claude Code", ".claude/skills", []string{".claude"}},
	{"Codex and other agents", ".agents/skills", []string{".agents", ".codex"}},
}

func (a *app) skill(args []string) (int, error) {
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h" || args[0] == "help") {
		fmt.Fprint(a.out, skillUsage)
		return 0, nil
	}
	if len(args) == 0 {
		_, err := a.out.Write(skills.Soseek)
		return 0, err
	}
	if len(args) == 1 && args[0] == "more" {
		_, err := a.out.Write(skills.More)
		return 0, err
	}
	if args[0] != "install" {
		return 2, inputError("run soseek skill --help for usage")
	}
	fs := a.flagset("skill install")
	fs.BoolVar(&a.json, "json", a.json, "output one JSON object")
	dir := fs.String("dir", "", "skills directory of another agent")
	if err := parseFlags(fs, args[1:]); err != nil {
		return 2, err
	}
	if fs.NArg() != 0 {
		return 2, inputError("run soseek skill --help for usage")
	}
	places := []string{*dir}
	if *dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return 4, err
		}
		places = nil
		for _, agent := range agents {
			for _, sign := range agent.signs {
				if info, err := os.Stat(filepath.Join(home, sign)); err == nil && info.IsDir() {
					places = append(places, filepath.Join(home, agent.skills))
					break
				}
			}
		}
		if len(places) == 0 {
			return 4, errors.New("no known agent was found here; name its skills directory with --dir")
		}
	}
	type entry struct {
		Path   string `json:"path"`
		Status string `json:"status"`
	}
	installed, lines, usable := []entry{}, []string{}, false
	for _, place := range places {
		path := filepath.Join(place, "soseek", "SKILL.md")
		status, err := saveSkill(path, *dir != "")
		if err != nil {
			return 4, err
		}
		installed = append(installed, entry{path, status})
		lines = append(lines, map[string]string{
			"installed":         "Installed " + path,
			"updated":           "Updated " + path + "; the previous version is next to it as SKILL.md.old",
			"unchanged":         path + " is up to date",
			"managed_elsewhere": "Skipped " + path + " because the file or one of its directories is a link.\nTo install the skill elsewhere, run:\n  soseek skill install --dir PATH_TO_SKILLS",
		}[status])
		usable = usable || status != "managed_elsewhere"
	}
	next := "Start a new session of your agent to use it."
	if !usable {
		next = "No skill files were changed."
	}
	return 0, a.print(map[string]any{"skills": installed}, strings.Join(lines, "\n")+"\n"+next)
}

// saveSkill never writes through a link: whoever made it manages the file. Only a
// skills directory that the user named may be one.
func saveSkill(path string, named bool) (string, error) {
	dir := filepath.Dir(path)
	parts := []string{dir, path}
	if !named {
		parts = append(parts, filepath.Dir(dir))
	}
	for _, p := range parts {
		// A Windows junction counts as irregular.
		if info, err := os.Lstat(p); err == nil && info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			return "managed_elsewhere", nil
		}
	}
	status := "installed"
	before, err := os.ReadFile(path)
	switch {
	case err == nil && bytes.Equal(before, skills.Soseek):
		return "unchanged", nil
	case err == nil:
		if err = os.Remove(path + ".old"); err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		if err = os.WriteFile(path+".old", before, 0644); err != nil {
			return "", err
		}
		status = "updated"
	case !errors.Is(err, os.ErrNotExist):
		return "", err
	}
	if err = os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return status, os.WriteFile(path, skills.Soseek, 0644)
}
