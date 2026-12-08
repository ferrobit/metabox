package web

import "embed"

//go:embed index.html dialog.html appname.js defaults.js icon.svg style.css workbench.css
//go:embed dialogs.css desk.css chart.css settings.css messages.css about.css about.js menu.js
//go:embed workbench.js themes.js synapse.css synapse.js keybindings.js popout.html popouts.js
//go:embed desk.js deskviews.js fields.js dialogs.js deskdialogs.js chart.js app.js settings.js
//go:embed ping.js messages.js samples.js series.js vendor themes
var Files embed.FS
