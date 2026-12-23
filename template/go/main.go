// Command mcptemplate is SUMMARY: a command line and an MCP server (mcptemplate mcp)
// over the same commands. The program is in app.
package main

import (
	"os"

	"mcptemplate/app"
)

// version and releaseSource are set at build time (build.sh: -ldflags "-X main.version=...");
// releaseSource is the GitHub owner/repo whose releases update installs, empty for a local build.
var version, releaseSource = "dev", ""

func main() { os.Exit(app.Main(version, releaseSource)) }
