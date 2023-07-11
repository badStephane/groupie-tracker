package main

import (
	"fmt"
	"groupie-tracker/handlers"
	"log"
	"net/http"
)

func main() {
	// Register asciiArt Handler here
	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.HomeHandler)
	fileserver := http.FileServer(http.Dir("./static/"))
	mux.Handle("/static/", http.StripPrefix("/static", fileserver))
	// listen Server here
	fmt.Printf("starting server on http://localhost:8080\n")
	err := http.ListenAndServe(":8080", mux)
	log.Fatal(err)
}
