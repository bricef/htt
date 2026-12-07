// Package docs holds the documents htt prints itself, embedded from
// this directory so each lives in one file: agents.md, the guide for
// LLM agents and scripts, which htt help agents prints.
package docs

import _ "embed"

// Agents is agents.md, the guide htt help agents prints.
//
//go:embed agents.md
var Agents string
