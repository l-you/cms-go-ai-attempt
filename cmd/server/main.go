package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/RevoTale/go-cms-rewrite/internal/bootstrap"
	apphttp "github.com/RevoTale/go-cms-rewrite/internal/http"
)

func main() {
	registry, err := bootstrap.BuildRegistry()
	if err != nil {
		log.Fatal(err)
	}

	handler := apphttp.NewRouter(registry)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	address := fmt.Sprintf(":%s", port)
	log.Printf("go-cms-rewrite listening on %s", address)
	if err := http.ListenAndServe(address, handler); err != nil {
		log.Fatal(err)
	}
}
