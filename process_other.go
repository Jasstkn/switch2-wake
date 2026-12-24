//go:build !unix

package main

import "os/exec"

// Keep CommandContext's direct process cancellation on non-Unix systems.
func configureCancellation(cmd *exec.Cmd) {}
