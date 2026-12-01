package web

import "embed"

//go:embed index.html dialog.html appname.js icon.svg style.css workbench.css dialogs.css desk.css
//go:embed chart.css settings.css messages.css about.css about.js menu.js workbench.js themes.js
//go:embed synapse.css synapse.js keybindings.js popout.html popouts.js
//go:embed desk.js deskviews.js dialogs.js deskdialogs.js chart.js app.js settings.js ping.js
//go:embed messages.js samples.js series.js vendor themes
var Files embed.FS
