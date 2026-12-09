// Package skills embeds the agent skills shipped with the CLI.
package skills

import "embed"

// FS holds one directory per bundled skill.
//
//go:embed all:wink-cli
var FS embed.FS
