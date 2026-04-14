package main

import (
	"log"
	"net/http"
	"os"

	"signature-service/internal/crypto"
	httpapi "signature-service/internal/http"
	"signature-service/internal/repository"
	"signature-service/internal/service"
)

func main() {
	repo := repository.NewMemoryDeviceRepository()
	registry := crypto.NewRegistry()
	svc := service.NewSignatureService(repo, registry)
	h := httpapi.NewHandler(svc)
	router := httpapi.NewRouter(h)

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	log.Printf("signature service listening on %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
