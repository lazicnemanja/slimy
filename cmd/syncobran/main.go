package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: syncobran <build|serve>")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "build":
		if err := build(); err != nil {
			log.Fatal(err)
		}
		fmt.Println("site built -> public/")
	case "serve":
		if err := build(); err != nil {
			log.Fatal(err)
		}
		fmt.Println("serving on http://localhost:8080")
		log.Fatal(http.ListenAndServe(":8080", http.FileServer(http.Dir("public"))))
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}
