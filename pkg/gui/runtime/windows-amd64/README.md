# Electron runtime (windows-amd64)

`make electron` downloads the Electron archive of this platform into
`../metabox-build/electron/windows-amd64`, next to the project folder. `make metabox` and
`make metabox.exe` show it to `go:embed` as a file of this folder through `go build -overlay`,
so the archive is embedded into the binary without lying here. A plain `go build` embeds no
archive.
