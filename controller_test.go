package main

import (
	"encoding/json"
	"os"
	"testing"
)

func TestControllerFile(t *testing.T) {
	path := t.TempDir() + "/controller.json"
	if err := save(path, fixture); err != nil {
		t.Fatal(err)
	}
	if save(path, controller{}) == nil {
		t.Fatal("overwrote capture")
	}
	got, err := load(path)
	if err != nil || got != fixture {
		t.Fatal("wrong capture")
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("wrong permissions")
	}
}

func TestInvalidConfig(t *testing.T) {
	path := t.TempDir() + "/controller.json"
	for _, f := range []controllerFile{
		{"bad", "98:e2:55:b1:28:5b", sample},
		{"hci0", "bad", sample},
		{"hci0", "98:e2:55:b1:28:5b", "zz"},
		{"hci0", "98:e2:55:b1:28:5b", "01"},
	} {
		b, _ := json.Marshal(f)
		if err := os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := load(path); err == nil {
			t.Fatal("accepted invalid config")
		}
	}
}
