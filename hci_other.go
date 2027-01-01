//go:build !linux

package main

import "errors"

func withRadio(string, func(radio) error) error { return errors.New("live Bluetooth requires Linux") }
