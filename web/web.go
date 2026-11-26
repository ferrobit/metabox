package web

import "embed"

//go:embed index.html icon.svg style.css workbench.css dialogs.css desk.css chart.css settings.css
//go:embed messages.css menu.js workbench.js desk.js deskviews.js dialogs.js deskdialogs.js chart.js
//go:embed app.js settings.js ping.js messages.js vendor
var Files embed.FS
