package samples

import "embed"

// NOTE: The scheme files of this folder are the test schemes of the program (pkg/synapse/standard):
// a file put here is shown in the group Test of the side view Schemes after the next build.
//
//go:embed *.msh
var Files embed.FS
