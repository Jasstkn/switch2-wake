package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"time"
)

type step struct {
	op   byte
	args []byte
}

func sequence(ctx context.Context, r radio, steps ...step) error {
	for _, s := range steps {
		if err := r.command(ctx, s.op, s.args...); err != nil {
			return err
		}
	}
	return nil
}

func commandResult(p []byte, op uint16, args []byte) (bool, error) {
	if len(p) < 7 || p[0] != 4 || int(p[2]) != len(p)-3 {
		return false, nil
	}
	var status byte
	switch {
	case p[1] == 14 && binary.LittleEndian.Uint16(p[4:]) == op:
		status = p[6]
	case p[1] == 15 && binary.LittleEndian.Uint16(p[5:]) == op:
		status = p[3]
	default:
		return false, nil
	}
	// Pi firmware rejects requests to stop an already idle activity.
	if status == 0x0c && ((op == 0x2000|advertising && bytes.Equal(args, []byte{0})) ||
		(op == 0x2000|scanning && bytes.Equal(args, []byte{0, 0}))) {
		return true, nil
	}
	if status != 0 {
		return true, fmt.Errorf("HCI %04x status %02x", op, status)
	}
	return true, nil
}

type radio interface {
	command(context.Context, byte, ...byte) error
	event(context.Context) ([]byte, error)
}

const (
	randomAddress     = 0x05
	advertisingParams = 0x06
	advertisingData   = 0x08
	scanResponse      = 0x09
	advertising       = 0x0a
	scanParams        = 0x0b
	scanning          = 0x0c
)

func broadcast(ctx context.Context, r radio, c controller, d time.Duration) (err error) {
	const interval100ms = 160 // 0.625 ms units
	if err = sequence(ctx, r,
		step{advertising, []byte{0}},
		step{scanning, []byte{0, 0}},
		step{randomAddress, c.address[:]},
		// Non-connectable, random address, all three channels.
		step{advertisingParams, []byte{interval100ms, 0, interval100ms, 0, 3, 1, 0, 0, 0, 0, 0, 0, 0, 7, 0}},
		step{advertisingData, append([]byte{byte(len(c.data))}, c.data[:]...)},
		step{scanResponse, make([]byte, 32)},
	); err != nil {
		return err
	}
	defer func() { err = errors.Join(err, r.command(context.Background(), advertising, 0)) }()
	if err = r.command(ctx, advertising, 1); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

func scan(ctx context.Context, r radio, name string) (c controller, err error) {
	const scan10ms = 16
	if err = sequence(ctx, r,
		step{scanning, []byte{0, 0}},
		step{scanParams, []byte{1, scan10ms, 0, scan10ms, 0, 0, 0}},
	); err != nil {
		return c, err
	}
	defer func() { err = errors.Join(err, r.command(context.Background(), scanning, 0, 0)) }()
	if err = r.command(ctx, scanning, 1, 0); err != nil {
		return
	}
	for {
		packet, e := r.event(ctx)
		if e != nil {
			return c, e
		}
		if found, ok := report(packet, name); ok {
			return found, nil
		}
	}
}

// LE Meta Event, Advertising Report. Each record ends with one RSSI byte.
func report(p []byte, name string) (controller, bool) {
	if len(p) >= 5 && p[0] == 4 && p[1] == 0x3e && int(p[2]) == len(p)-3 && p[3] == 2 {
		n := int(p[4])
		p = p[5:]
		for ; n > 0 && len(p) >= 10; n-- {
			size := int(p[8])
			if len(p) < 10+size {
				break
			}
			if c, err := parseController(name, p[2:8], p[9:9+size]); err == nil {
				return c, true
			}
			p = p[10+size:]
		}
	}
	return controller{}, false
}
