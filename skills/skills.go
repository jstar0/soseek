// Package skills ships the instructions that tell an agent how to use soseek, so
// that they always match the program.
package skills

import _ "embed"

// Soseek is the content of SKILL.md.
//
//go:embed soseek/SKILL.md
var Soseek []byte

// More is what agents need now and then; the skill names the command that prints it.
//
//go:embed soseek/more.md
var More []byte
