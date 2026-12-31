package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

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
	app, generatedPassword, err := server.New(dataDir, os.Getenv("FRAGPANEL_PASSWORD"))
	if err != nil {
		log.Fatalf("initialize FragPanel: %v", err)
	}
	if generatedPassword != "" {
		fmt.Printf("Generated administrator password: %s\n", generatedPassword)
	}
	log.Printf("FragPanel listening on %s", addr)
	if err := http.ListenAndServe(addr, app.Handler()); err != nil {
		log.Fatal(err)
	}
}
