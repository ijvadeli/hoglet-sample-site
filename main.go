package main

import (
	"embed"
	"log"
	"net/http"

	"github.com/ijvadeli/hoglet"
)

// Use go:embed to bake files for compiling
//
//go:embed assets/* layouts/* pages/*
var files embed.FS

func main() {
	// Setup new mini router
	site := hoglet.New()

	// Handle assets and layout here
	site.Assets(files)
	site.Layout("layouts/base.html")

	// Handle routes here
	site.HandlePage("/", "Home")
	site.HandlePage("/about", "About")

	// Set a port here for the localhost to run on
	port := ":8080"

	log.Println("Server running at http://localhost" + port)
	log.Fatal(http.ListenAndServe(port, site))
}
