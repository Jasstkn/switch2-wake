package main

import (
	"crypto/subtle"
	"flag"
	"log"
	"net/http"
	"os"
	"time"
)

const serverPath = "/usr/local/bin/switch2-wake"

func serve(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	listen := fs.String("listen", "127.0.0.1:8080", "HTTP listen address")
	if err := fs.Parse(args); err != nil {
		log.Fatal(err)
	}
	token := os.Getenv("SWITCH_WAKE_TOKEN")
	if token == "" || fs.NArg() != 0 {
		log.Fatal("set SWITCH_WAKE_TOKEN and use serve [-listen address]")
	}
	wake := func() error {
		return runWake(10*time.Second, "/usr/bin/sudo", "-n", serverPath, "wake", "-watch-stdin")
	}

	server := &http.Server{
		Addr:              *listen,
		Handler:           wakeHandler(token, wake),
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	log.Printf("listening on %s", *listen)
	log.Fatal(server.ListenAndServe())
}

func wakeHandler(token string, wake func() error) http.Handler {
	expected := "Bearer " + token
	running := make(chan struct{}, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /wake", func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte(expected)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		select {
		case running <- struct{}{}:
			defer func() { <-running }()
		default:
			http.Error(w, "wake already in progress", http.StatusConflict)
			return
		}

		if err := wake(); err != nil {
			log.Printf("wake command failed: %v", err)
			http.Error(w, "wake command failed", http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}
