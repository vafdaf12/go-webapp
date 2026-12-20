package main

import (
	"fmt"
	"go-webapp/api"
	"io/fs"
	"log"
	"net/http"
)

const addr = ":8080"

var frontendFS fs.FS

func main() {
	apiServer := api.New()
	apiHandler := api.Handler(apiServer)

	router := http.NewServeMux()
	router.Handle("/api/", http.StripPrefix("/api", apiHandler))
	if frontendFS != nil {
		router.Handle("/", http.FileServerFS(frontendFS))
	}

	server := &http.Server{
		Handler: router,
		Addr:    addr,
	}

	fmt.Printf("Listening on %s\n", addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
