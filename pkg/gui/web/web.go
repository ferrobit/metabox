package web

import "embed"

//go:embed index.html appname.js icon.svg style.css workbench.css dialogs.css desk.css chart.css
//go:embed settings.css messages.css about.css about.js menu.js workbench.js themes.js desk.js
//go:embed deskviews.js dialogs.js deskdialogs.js chart.js app.js settings.js ping.js messages.js
//go:embed samples.js series.js vendor themes
var Files embed.FS
