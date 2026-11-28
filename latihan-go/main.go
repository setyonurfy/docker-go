package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "halo dari container Go")
	})
	log.Println("server berjalan di :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}