package app

import (
	"github.com/superkeyor/mcpkit/guide"

	"mcptemplate/docs"
)

// agentGuide is docs/guide.md, shared by "mcptemplate help guide" and the MCP help tool; its first
// paragraph is the MCP server's instructions. A malformed guide is a packaging error.
var agentGuide = guide.MustParse(docs.Guide)
