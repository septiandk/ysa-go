package web

import "embed"

//go:embed static views
var EmbeddedFiles embed.FS

//go:embed static
var StaticFiles embed.FS

//go:embed views
var ViewFiles embed.FS
