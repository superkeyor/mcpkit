// Package docs carries the documents that the program shows.
package docs

import _ "embed"

// Guide is the agent guide, shared by "mcptemplate help guide" and the MCP server.
//
//go:embed guide.md
var Guide string
