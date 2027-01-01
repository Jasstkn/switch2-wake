package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const usage = "usage: switch2-wake capture|wake|serve"

func main() {
	if len(os.Args) < 2 {
		log.Fatal(usage)
	}
	args := os.Args[2:]
	var err error
	switch os.Args[1] {
	case "serve":
		serve(args)
	case "wake":
		err = wake(args)
	case "capture":
		err = capture(args)
	default:
		log.Fatal(usage)
	}
	if err != nil {
		log.Fatal(err)
	}
}

func wake(args []string) error {
	fs := flag.NewFlagSet("wake", flag.ExitOnError)
	path := fs.String("config", configPath, "controller file")
	watch := fs.Bool("watch-stdin", false, "stop when stdin closes")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected arguments")
	}
	c, err := load(*path)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *watch {
		go cancelOnEOF(os.Stdin, stop)
	}
	return withRadio(c.Adapter, func(r radio) error { return broadcast(ctx, r, c, 2*time.Second) })
}

func capture(args []string) error {
	fs := flag.NewFlagSet("capture", flag.ExitOnError)
	path := fs.String("config", configPath, "controller file")
	adapter := fs.String("adapter", "hci0", "dedicated Bluetooth adapter")
	timeout := fs.Duration("timeout", 90*time.Second, "capture window")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected arguments")
	}
	if *timeout < time.Second || *timeout > 5*time.Minute {
		return errors.New("timeout must be 1s to 5m")
	}
	if _, err := os.Lstat(*path); err == nil {
		return errors.New("choose a new -config path for capture")
	} else if !os.IsNotExist(err) {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return withRadio(*adapter, func(r radio) error {
		fmt.Println("Put the Switch 2 to sleep and press HOME on the paired right Joy-Con 2.")
		ctx, cancel := context.WithTimeout(ctx, *timeout)
		defer cancel()
		c, err := scan(ctx, r, *adapter)
		if err != nil {
			return err
		}
		if err = save(*path, c); err != nil {
			return err
		}
		fmt.Println("Saved controller data to", *path)
		return nil
	})
}
