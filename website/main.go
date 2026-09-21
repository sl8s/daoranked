package main

import (
	"fmt"
	"github.com/a-h/templ"
	"log"
	"net/http"
	"os"
	"website/views"
)

func main() {
	address := fmt.Sprintf("%s:%s", os.Getenv("HOST"), os.Getenv("PORT"))
	log.Printf("Listen: %s", address)
	log.Printf("Version: %s", Version)
	log.Printf("Version templ: %s", templ.Version())
	// HomeView
	http.HandleFunc("/", views.HomeView)
	err := http.ListenAndServe(address, nil)
	if err != nil {
		log.Fatal(err)
		return
	}
}
