//go:build windows

package ide

import "github.com/aymanbagabas/go-pty"

/* Reports whether a program other than the shell runs in the foreground
   of the pseudo-terminal. Windows offers no way to tell, so the shell is
   always treated as idle.
   Parameters:
   - ptty: the pseudo-terminal of the shell
   - shellPid: the process id of the shell
   Returns:
   - bool: always false
 */
func shellBusy(ptty pty.Pty, shellPid int) bool {

	return false
}
