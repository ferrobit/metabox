package web

import "embed"

//go:embed index.html icon.svg style.css workbench.css dialogs.css desk.css chart.css settings.css
//go:embed messages.css menu.js workbench.js themes.js desk.js deskviews.js dialogs.js
//go:embed deskdialogs.js chart.js app.js settings.js ping.js messages.js samples.js series.js
//go:embed vendor themes
var Files embed.FS
