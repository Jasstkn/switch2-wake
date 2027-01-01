package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const configPath = "/etc/switch2-wake/controller.json"

type controllerFile struct {
	Adapter       string `json:"adapter"`
	MAC           string `json:"mac"`
	Advertisement string `json:"advertisement"`
}

func adapterIndex(name string) (uint16, error) {
	n, err := strconv.ParseUint(strings.TrimPrefix(name, "hci"), 10, 16)
	if err != nil || name != fmt.Sprintf("hci%d", n) || n == 65535 {
		return 0, errors.New("invalid adapter")
	}
	return uint16(n), nil
}

// Address is in Bluetooth wire order. Convert to text only at the JSON boundary.
type controller struct {
	Adapter string
	address [6]byte
	data    [31]byte
}

func parseController(adapter string, address, data []byte) (controller, error) {
	if _, err := adapterIndex(adapter); err != nil {
		return controller{}, err
	}
	if len(address) != 6 {
		return controller{}, errors.New("invalid controller address")
	}
	if len(data) != 31 || !bytes.HasPrefix(data, []byte{2, 1, 6, 27, 255, 0x53, 5, 1, 0, 3}) {
		return controller{}, errors.New("unexpected Joy-Con 2 advertisement")
	}
	return controller{adapter, [6]byte(address), [31]byte(data)}, nil
}

func load(path string) (controller, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return controller{}, err
	}
	var f controllerFile
	if err = json.Unmarshal(b, &f); err != nil {
		return controller{}, fmt.Errorf("invalid controller JSON: %w", err)
	}
	mac, err := net.ParseMAC(f.MAC)
	if err != nil {
		return controller{}, errors.New("invalid controller address")
	}
	slices.Reverse(mac)
	data, err := hex.DecodeString(f.Advertisement)
	if err != nil {
		return controller{}, errors.New("invalid advertisement encoding")
	}
	return parseController(f.Adapter, mac, data)
}

func save(path string, c controller) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".capture-")
	if err != nil {
		return err
	}
	defer func() {
		if err := os.Remove(f.Name()); err != nil {
			log.Printf("remove temporary controller capture: %v", err)
		}
	}()
	slices.Reverse(c.address[:])
	err = json.NewEncoder(f).Encode(controllerFile{c.Adapter, net.HardwareAddr(c.address[:]).String(), hex.EncodeToString(c.data[:])})
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Link(f.Name(), path) // Publish atomically without replacing a previous capture.
}
