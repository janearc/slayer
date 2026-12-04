//go:build !unix

package main

import "os/exec"

// ownProcessGroup leaves the default cancellation where groups are unavailable.
func ownProcessGroup(process *exec.Cmd) {}
