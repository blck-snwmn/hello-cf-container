package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/google/uuid"
)

var id = uuid.NewString()

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hi, I'm a container. id is: %s", id)
}

func errorHandler(w http.ResponseWriter, r *http.Request) {
	panic("This is a panic")
}

func main() {
	http.HandleFunc("/", handler)
	http.HandleFunc("/container", handler)
	http.HandleFunc("/error", errorHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
