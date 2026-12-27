// Package skills ships the instructions that tell an agent how to use soseek, so
// that they always match the program.
package skills

import _ "embed"

// Soseek is the content of SKILL.md.
//
//go:embed soseek/SKILL.md
var Soseek []byte
