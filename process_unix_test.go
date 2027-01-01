//go:build unix

package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestHelperEnvironment(t *testing.T) {
	t.Setenv("SWITCH_WAKE_TOKEN", "secret")
	t.Setenv("HELPER_SETTING", "ok")
	if err := runWake(time.Second, "/bin/sh", "-c", `test -z "${SWITCH_WAKE_TOKEN+x}" && test "$HELPER_SETTING" = ok`); err != nil {
		t.Fatal(err)
	}
}

func TestWakeTimeout(t *testing.T) {
	dir := t.TempDir()
	h := wakeHandler("secret", func() error {
		return runWake(500*time.Millisecond, "/bin/sh", "-c", `
( touch "$1/started" && sleep 2 && touch "$1/survived" ) &
wait`, "wrapper", dir)
	})
	checkStatus(t, h, "/wake", http.StatusBadGateway)
	if _, err := os.Stat(filepath.Join(dir, "started")); err != nil {
		t.Fatal(err)
	}
	// Give an orphaned child enough time to write the second marker.
	time.Sleep(1100 * time.Millisecond)
	if _, err := os.Stat(filepath.Join(dir, "survived")); !os.IsNotExist(err) {
		t.Fatalf("expected no child completion marker, stat error = %v", err)
	}
}

func TestHelperStdin(t *testing.T) {
	if os.Getenv("TEST_WATCH_STDIN") == "1" {
		done := make(chan error, 1)
		go func() { _, err := os.Stdin.Read(make([]byte, 1)); done <- err }()
		select {
		case err := <-done:
			t.Fatalf("unexpected stdin read: %v", err)
		case <-time.After(100 * time.Millisecond):
		}
		return
	}
	t.Setenv("TEST_WATCH_STDIN", "1")
	if err := runWake(5*time.Second, os.Args[0], "-test.run=^TestHelperStdin$"); err != nil {
		t.Fatal(err)
	}
}

func TestGracefulTimeout(t *testing.T) {
	marker := t.TempDir() + "/cleanup"
	err := runWake(300*time.Millisecond, "/bin/sh", "-c", `cat >/dev/null; touch "$1"`, "helper", marker)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timeout: %v", err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal(err)
	}
}

func TestCancelOnEOF(t *testing.T) {
	reader, writer := io.Pipe()
	t.Cleanup(func() {
		if err := reader.Close(); err != nil {
			t.Error(err)
		}
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go cancelOnEOF(reader, cancel)
	if _, err := writer.Write([]byte("input")); err != nil {
		t.Fatal(err)
	}
	if ctx.Err() != nil {
		t.Fatal("cancelled on input")
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("missed EOF")
	}
}
