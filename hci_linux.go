package main

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

type socket int

func openRadio(index uint16) (socket, error) {
	fd, err := unix.Socket(unix.AF_BLUETOOTH, unix.SOCK_RAW|unix.SOCK_CLOEXEC|unix.SOCK_NONBLOCK, unix.BTPROTO_HCI)
	if err != nil {
		return -1, err
	}
	// Linux struct hci_filter: event packets, command complete/status, LE meta.
	var filter [16]byte
	binary.NativeEndian.PutUint32(filter[:], 1<<4)
	binary.NativeEndian.PutUint32(filter[4:], 1<<14|1<<15)
	binary.NativeEndian.PutUint32(filter[8:], 1<<30)
	const solHCI, hciFilter = 0, 2
	err = unix.SetsockoptString(fd, solHCI, hciFilter, string(filter[:]))
	if err == nil {
		err = unix.Bind(fd, &unix.SockaddrHCI{Dev: index})
	}
	if err != nil {
		closeRadio(fd)
		return -1, err
	}
	return socket(fd), nil
}

func closeRadio(fd int) {
	if err := unix.Close(fd); err != nil {
		log.Printf("close Bluetooth socket: %v", err)
	}
}

func (s socket) event(ctx context.Context) ([]byte, error) {
	poll := []unix.PollFd{{Fd: int32(s), Events: unix.POLLIN}}
	for ctx.Err() == nil {
		n, err := unix.Poll(poll, 50)
		if err == unix.EINTR {
			continue
		}
		if err != nil {
			return nil, err
		}
		if n == 0 {
			continue
		}
		var data [260]byte
		n, err = unix.Read(int(s), data[:])
		if err == unix.EAGAIN || err == unix.EINTR {
			continue
		}
		if err != nil {
			return nil, err
		}
		if n == 0 {
			return nil, unix.EIO
		}
		return data[:n], nil
	}
	return nil, ctx.Err()
}

func (s socket) command(ctx context.Context, op byte, args ...byte) error {
	return s.send(ctx, 0x2000|uint16(op), args)
}

func (s socket) send(ctx context.Context, op uint16, args []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 750*time.Millisecond)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return err
	}
	pkt := append([]byte{1, byte(op), byte(op >> 8), byte(len(args))}, args...)
	if _, err := unix.Write(int(s), pkt); err != nil {
		return fmt.Errorf("HCI %04x (check adapter power): %w", op, err)
	}
	for {
		p, err := s.event(ctx)
		if err != nil {
			return fmt.Errorf("HCI %04x: %w", op, err)
		}
		if matched, err := commandResult(p, op, args); matched {
			return err
		}
	}
}

func withRadio(name string, run func(radio) error) error {
	index, err := adapterIndex(name)
	if err != nil {
		return err
	}
	lock, err := os.OpenFile("/run/switch2-wake.lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer func() {
		if err := lock.Close(); err != nil {
			log.Printf("close adapter lock: %v", err)
		}
	}()
	if err = unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		if err == unix.EWOULDBLOCK {
			return errors.New("adapter already in use")
		}
		return fmt.Errorf("lock adapter: %w", err)
	}
	r, err := openRadio(index)
	if err != nil {
		return err
	}
	defer closeRadio(int(r))
	// HCIDEVUP is _IOW('H', 201, int) on Raspberry Pi Linux.
	const deviceUp = 0x400448c9
	if err := unix.IoctlSetInt(int(r), deviceUp, int(index)); err != nil && err != unix.EALREADY {
		return fmt.Errorf("power on %s: %w", name, err)
	}
	return run(r)
}
