package web

import "embed"

//go:embed index.html icon.svg style.css workbench.css desk.css chart.css settings.css messages.css
//go:embed menu.js workbench.js desk.js deskviews.js deskdialogs.js chart.js app.js settings.js
//go:embed ping.js messages.js vendor
var Files embed.FS
