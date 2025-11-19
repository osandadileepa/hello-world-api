package main

import (
	"log"
	"net/http"

	"github.com/osandadileepa/hello-world-api/handler"
)

func main() {
	http.HandleFunc("/hello-world", handler.HelloWorldHandler)

	log.Println("Server starting on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
