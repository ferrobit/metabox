package web

import "embed"

//go:embed index.html icon.svg style.css workbench.css menu.js workbench.js app.js vendor
var Files embed.FS
