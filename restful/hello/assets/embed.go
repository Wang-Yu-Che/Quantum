package assets

import "embed"

//go:embed *.html *.png dist
var Files embed.FS
