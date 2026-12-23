package docs

import "embed"

// FS is the published documentation tree (Markdown). Served by the gateway at /docs/.
//
//go:embed *.md
var FS embed.FS
