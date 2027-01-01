package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jstar0/soseek/skills"
)

func TestSkillGoesWhereAgentsLook(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if code, _, stderr := invoke(t, "skill", "install"); code != 4 || !strings.Contains(stderr, "--dir") {
		t.Fatalf("without an agent: %d %s", code, stderr)
	}
	for _, dir := range []string{".claude", ".codex"} {
		if err := os.Mkdir(filepath.Join(home, dir), 0755); err != nil {
			t.Fatal(err)
		}
	}
	claude, codex := filepath.Join(home, ".claude/skills/soseek/SKILL.md"), filepath.Join(home, ".agents/skills/soseek/SKILL.md")
	code, out, stderr := invoke(t, "skill", "install")
	if code != 0 {
		t.Fatal(stderr)
	}
	for _, path := range []string{claude, codex} {
		if b, err := os.ReadFile(path); err != nil || string(b) != string(skills.Soseek) || !strings.Contains(out, path) {
			t.Fatalf("%s: %v %s", path, err, out)
		}
	}
	// What the user wrote into an earlier version is not lost.
	if err := os.WriteFile(claude, []byte("mine"), 0644); err != nil {
		t.Fatal(err)
	}
	if code, out, _ = invoke(t, "skill", "install"); code != 0 || !strings.Contains(out, "Updated") || !strings.Contains(out, "up to date") {
		t.Fatalf("%d %s", code, out)
	}
	if b, _ := os.ReadFile(claude + ".old"); string(b) != "mine" {
		t.Fatalf("%q", b)
	}
}

func TestSkillLeavesLinksAlone(t *testing.T) {
	dir, elsewhere := t.TempDir(), t.TempDir()
	managed := filepath.Join(elsewhere, "SKILL.md")
	if err := os.WriteFile(managed, []byte("managed"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, filepath.Join(dir, "soseek")); err != nil {
		t.Skip(err)
	}
	code, out, _ := invoke(t, "skill", "install", "--dir", dir)
	if b, _ := os.ReadFile(managed); code != 0 || string(b) != "managed" || !strings.Contains(out, "Skipped "+dir) || !strings.Contains(out, "No skill files were changed.") {
		t.Fatalf("%d %s %s", code, out, b)
	}
}

func TestSkillLeavesALinkedDirectoryAlone(t *testing.T) {
	home, elsewhere := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if err := os.Mkdir(filepath.Join(home, ".claude"), 0755); err != nil {
		t.Fatal(err)
	}
	linked := filepath.Join(home, ".claude", "skills")
	if err := os.Symlink(elsewhere, linked); err != nil {
		t.Skip(err)
	}
	written := func() bool { _, err := os.Stat(filepath.Join(elsewhere, "soseek", "SKILL.md")); return err == nil }
	if code, out, _ := invoke(t, "skill", "install"); code != 0 || written() || !strings.Contains(out, "--dir") {
		t.Fatalf("%d %s", code, out)
	}
	// The user can still say that this is the place.
	if code, out, _ := invoke(t, "skill", "install", "--dir", linked); code != 0 || !written() {
		t.Fatalf("%d %s", code, out)
	}
	// The previous version is never saved through a link either.
	mine := filepath.Join(home, "mine")
	path := filepath.Join(elsewhere, "soseek", "SKILL.md")
	if os.WriteFile(mine, []byte("mine"), 0644) != nil || os.WriteFile(path, []byte("older"), 0644) != nil || os.Symlink(mine, path+".old") != nil {
		t.Fatal("set-up")
	}
	invoke(t, "skill", "install", "--dir", linked)
	if b, _ := os.ReadFile(mine); string(b) != "mine" {
		t.Fatalf("overwrote %q", b)
	}
	if b, _ := os.ReadFile(path + ".old"); string(b) != "older" {
		t.Fatalf("kept %q", b)
	}
}

func TestSkillPrintsItself(t *testing.T) {
	if code, out, _ := invoke(t, "skill"); code != 0 || out != string(skills.Soseek) {
		t.Fatalf("%d %.80s", code, out)
	}
}

func TestSkillMore(t *testing.T) {
	if code, out, _ := invoke(t, "skill", "more"); code != 0 || out != string(skills.More) || !strings.Contains(string(skills.Soseek), "soseek skill more") {
		t.Fatal(code, out)
	}
}
