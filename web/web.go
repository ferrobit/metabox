package web

import "embed"

//go:embed index.html icon.svg style.css workbench.css dialogs.css desk.css chart.css settings.css
//go:embed messages.css about.css about.js menu.js workbench.js themes.js desk.js deskviews.js
//go:embed dialogs.js deskdialogs.js chart.js app.js settings.js ping.js messages.js samples.js
//go:embed series.js vendor themes
var Files embed.FS
