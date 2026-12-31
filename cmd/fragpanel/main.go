package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"syscall"

	"github.com/zakonet/FragPanel/internal/server"
)

func main() {
	addr := os.Getenv("FRAGPANEL_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	dataDir := os.Getenv("FRAGPANEL_DATA")
	if dataDir == "" {
		dataDir = "./data"
	}
	listener, err := listenPanel(addr)
	if err != nil {
		log.Fatal(err)
	}
	app, generatedPassword, err := server.New(dataDir, os.Getenv("FRAGPANEL_PASSWORD"))
	if err != nil {
		_ = listener.Close()
		log.Fatalf("initialize FragPanel: %v", err)
	}
	if generatedPassword != "" {
		fmt.Printf("Generated administrator password: %s\n", generatedPassword)
	}
	log.Printf("FragPanel listening on %s", addr)
	if err := http.Serve(listener, app.Handler()); err != nil {
		log.Fatal(err)
	}
}

func listenPanel(addr string) (net.Listener, error) {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		if errors.Is(err, syscall.EADDRINUSE) {
			return nil, fmt.Errorf("listen on %s: address is already in use; stop the process using it or choose another port via FRAGPANEL_ADDR (or FRAGPANEL_PORT when using install.sh): %w", addr, err)
		}
		return nil, fmt.Errorf("listen on %s: %w", addr, err)
	}
	return listener, nil
}
