//go:build !unix

package launcher

import (
	"os/exec"
)

func killGroup(command *exec.Cmd) {
}
