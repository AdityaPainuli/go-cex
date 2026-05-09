package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	store := NewStore()
	engine := NewEngine()
	handler := NewHandler(store, engine)

	router := NewRouter(handler)

	addr := os.Getenv("CEX_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	log.Printf("cex backend listening on %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
