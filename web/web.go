package web

import "embed"

//go:embed index.html style.css menu.js app.js vendor
var Files embed.FS
