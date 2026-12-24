package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCLIRejectsInvalidInput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "existing.json")
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := wake([]string{"-config", path}); err == nil {
		t.Fatal("invalid JSON accepted")
	}
	if err := capture([]string{"-config", path}); err == nil {
		t.Fatal("existing file accepted")
	}
	if err := capture([]string{"-timeout", "0s"}); err == nil {
		t.Fatal("zero timeout accepted")
	}
	if err := wake([]string{"unexpected"}); err == nil {
		t.Fatal("unexpected argument accepted")
	}
}
