package main

import (
	"context"
	"os"
	"testing"

	"golang.org/x/sys/unix"
)

func TestReadOnlyAdapter(t *testing.T) {
	if os.Getenv("CHECK_PI") != "yes" {
		t.Skip()
	}
	c, err := load(configPath)
	if err != nil {
		t.Fatal(err)
	}
	index, err := adapterIndex(c.Adapter)
	if err != nil {
		t.Fatal(err)
	}
	s, err := openRadio(index)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := unix.Close(int(s)); err != nil {
			t.Error(err)
		}
	})
	// Read Local Version Information.
	if err = s.send(context.Background(), 0x1001, nil); err != nil {
		t.Fatal(err)
	}
}
