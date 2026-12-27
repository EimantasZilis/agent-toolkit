// Package content bundles the toolkit's contributor-authored display content.
package content

import "embed"

// Files contains the workflow definitions and skill group descriptions.
//
//go:embed workflows.json groups.json
var Files embed.FS
