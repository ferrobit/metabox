//go:build !(linux && amd64) && !(windows && amd64)

package gui

import "embed"

var electronRuntime embed.FS
