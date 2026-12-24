package main

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"
)

func runWake(timeout time.Duration, path string, args ...string) error {
	// Let the helper finish Bluetooth cleanup even if the client disconnects.
	// Close stdin first so the child can disable advertising before forced termination.
	const cleanupGrace = time.Second
	ctx, cancel := context.WithTimeout(context.Background(), timeout+cleanupGrace)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = slices.DeleteFunc(os.Environ(), func(entry string) bool {
		return strings.HasPrefix(entry, "SWITCH_WAKE_TOKEN=")
	})
	cmd.Stderr = os.Stderr
	configureCancellation(cmd)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	timer := time.AfterFunc(timeout, func() { _ = stdin.Close() })
	err = cmd.Wait()
	if !timer.Stop() {
		return errors.Join(context.DeadlineExceeded, err)
	}
	return err
}

func cancelOnEOF(in io.Reader, cancel context.CancelFunc) {
	// Discard input until EOF or a terminal read error.
	_, _ = io.Copy(io.Discard, in)
	cancel()
}
