package ui

import (
	"embed"
	"io/fs"
)

//go:generate pnpm --reporter=silent gen:openapi

//go:embed all:dist
var distFiles embed.FS

var Files, _ = fs.Sub(distFiles, "dist")
