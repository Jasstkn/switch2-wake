package main

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

const sample = "0201061BFF53050100037E056620000181AB669B55E2980F00000000000000"

var fixture = func() controller {
	data, _ := hex.DecodeString(sample)
	return controller{"hci0", [6]byte{0x5b, 0x28, 0xb1, 0x55, 0xe2, 0x98}, [31]byte(data)}
}()

type fake struct {
	strings.Builder
	packet        []byte
	failAt, calls int
	cancel        context.CancelFunc
}

func (f *fake) command(ctx context.Context, op byte, args ...byte) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if _, err := fmt.Fprintf(f, "/usr/bin/hcitool -i hci0 cmd 0x08 0x%04x % x\n", op, args); err != nil {
		return err
	}
	f.calls++
	if f.calls == f.failAt {
		return errors.New("command failed")
	}
	if f.cancel != nil && op == advertising && args[0] == 1 {
		f.cancel()
	}
	return nil
}

func (f *fake) event(context.Context) ([]byte, error) {
	if f.packet == nil {
		return nil, context.DeadlineExceeded
	}
	p := f.packet
	f.packet = nil
	return p, nil
}

func (f *fake) check(t *testing.T, name string) {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	_, expected, _ := strings.Cut(string(b), "\n")
	if f.String() != expected {
		t.Fatalf("command mismatch: %s", f.String())
	}
}

func TestReplay(t *testing.T) {
	f := new(fake)
	if err := broadcast(context.Background(), f, fixture, 0); err != nil {
		t.Fatal(err)
	}
	f.check(t, "wake")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	f = &fake{cancel: cancel}
	if broadcast(ctx, f, fixture, time.Minute) == nil {
		t.Fatal("missing cancellation")
	}
	f.check(t, "wake")
}

func TestScan(t *testing.T) {
	p, err := hex.DecodeString("043e2b020103015b28b155e2981f" + sample + "c0")
	if err != nil {
		t.Fatal(err)
	}
	for i := range p {
		if _, ok := report(p[:i], "hci0"); ok {
			t.Fatal("truncated packet accepted")
		}
	}
	f := &fake{packet: p}
	got, err := scan(context.Background(), f, "hci0")
	if err != nil || got != fixture {
		t.Fatalf("capture mismatch: %v", err)
	}
	f.check(t, "capture")
	p[19] = 0
	if _, ok := report(p, "hci0"); ok {
		t.Fatal("foreign packet accepted")
	}
	f = new(fake)
	if _, err = scan(context.Background(), f, "hci0"); err == nil {
		t.Fatal("missing timeout")
	}
	f.check(t, "capture")
}

func TestCommandResult(t *testing.T) {
	for _, tt := range []struct {
		p             []byte
		match, failed bool
	}{
		{[]byte{4, 14, 4, 1, 10, 32, 0}, true, false},
		{[]byte{4, 15, 4, 12, 1, 10, 32}, true, true},
		{[]byte{4, 14, 4, 1, 10, 32, 12}, true, true},
		{[]byte{4, 14, 4, 1, 11, 32, 0}, false, false},
		{[]byte{4, 14, 4, 1, 10}, false, false},
		{[]byte{4, 14, 5, 1, 10, 32, 0}, false, false},
	} {
		match, err := commandResult(tt.p, 0x200a, []byte{1})
		if match != tt.match || (err != nil) != tt.failed {
			t.Fatalf("packet %x: %v %v", tt.p, match, err)
		}
	}
}

func TestCommandFailures(t *testing.T) {
	for i := 1; i <= 8; i++ {
		f := &fake{failAt: i}
		if err := broadcast(context.Background(), f, fixture, 0); err == nil {
			t.Fatalf("ignored failure %d", i)
		}
		if i >= 7 {
			f.check(t, "wake")
		} else if f.calls != i {
			t.Fatal("continued after failure")
		}
	}
	f := &fake{failAt: 3}
	if _, err := scan(context.Background(), f, "hci0"); err == nil {
		t.Fatal("ignored scan failure")
	}
	f.check(t, "capture")
}

func TestIdleStops(t *testing.T) {
	for _, tc := range []struct {
		op      byte
		args    []byte
		status  byte
		wantErr bool
	}{
		{advertising, []byte{0}, 0x0c, false},
		{scanning, []byte{0, 0}, 0x0c, false},
		{advertising, []byte{1}, 0x0c, true},
		{scanning, []byte{1, 0}, 0x0c, true},
		{scanning, []byte{0, 1}, 0x0c, true},
		{advertising, []byte{0}, 0x12, true},
		{randomAddress, []byte{0}, 0x0c, true},
	} {
		for _, p := range [][]byte{
			{4, 14, 4, 1, tc.op, 32, tc.status},
			{4, 15, 4, tc.status, 1, tc.op, 32},
		} {
			matched, err := commandResult(p, 0x2000|uint16(tc.op), tc.args)
			if !matched || (err != nil) != tc.wantErr {
				t.Errorf("packet %x args %x: matched=%v err=%v", p, tc.args, matched, err)
			}
		}
	}
}
