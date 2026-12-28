package web

import "embed"

//go:embed index.html styles.css app.js lab.html lab.js terminal.js vendor
var Assets embed.FS
