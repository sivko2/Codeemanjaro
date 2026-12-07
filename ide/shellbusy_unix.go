//go:build !windows

package ide

import (
	"github.com/aymanbagabas/go-pty"
	"golang.org/x/sys/unix"
)

/* Reports whether a program other than the shell runs in the foreground
   of the pseudo-terminal, for example a build or an editor started from
   the shell.
   Parameters:
   - ptty: the pseudo-terminal of the shell
   - shellPid: the process id of the shell
   Returns:
   - bool: true if another program owns the terminal
 */
func shellBusy(ptty pty.Pty, shellPid int) bool {
	unixPty, ok := ptty.(pty.UnixPty)

	if !ok {

		return false
	}

	pgrp, err := unix.IoctlGetInt(int(unixPty.Master().Fd()), unix.TIOCGPGRP)

	if err != nil {

		return false
	}

	return pgrp != shellPid
}
