package web

import "embed"

//go:embed index.html icon.svg style.css workbench.css settings.css messages.css
//go:embed menu.js workbench.js app.js settings.js ping.js messages.js vendor
var Files embed.FS
