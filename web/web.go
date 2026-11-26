package web

import "embed"

//go:embed index.html icon.svg style.css workbench.css settings.css menu.js workbench.js app.js settings.js ping.js vendor
var Files embed.FS
