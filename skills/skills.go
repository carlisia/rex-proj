// Package skills has the skills of this repository as text, so that the program carries them.
package skills

import _ "embed"

// Proj is the /rex-proj-checkpoint skill for Claude Code, frontmatter and all.
//
//go:embed rex-proj-checkpoint/SKILL.md
var Proj string

// Vantage is the /rex-proj-vantage skill for Claude Code, frontmatter and all.
//
//go:embed rex-proj-vantage/SKILL.md
var Vantage string

// VantageDay has the steps of the /rex-proj-vantage skill for the log and the standup.
//
//go:embed rex-proj-vantage/day.md
var VantageDay string
