package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	fmt.Println("LOM-BOX AGENT STARTED...")
	// Logika untuk fetch data dari server utama bisa diletakkan di sini
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Connected to Lombok26 Engine")
	})
	http.ListenAndServe(":8080", nil)
}
