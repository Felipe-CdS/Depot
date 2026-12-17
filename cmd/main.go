package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

var LOCKERS_PATH string

func getCallerDir() string {
	// Swith case with signatures
	return "basement"
}

// Here we should have somekind of requester signature
// We should save all the signatures as env vars and
// only allow requests to the files that signature has access

// https://depot.com/file?signature=12345&fn=gallery/haerin_2.gif
// So with this signature 12345 we know the request is from basement
// from this fact the initial path should be Depot/basement

func GetFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, fmt.Errorf("Wrong method or unauthorized").Error(), http.StatusNotFound)
		return
	}

	filename := r.URL.Query().Get("fn")

	if filename == "" {
		http.Error(w, fmt.Errorf("File not found").Error(), http.StatusNotFound)
		return
	}

	f, err := os.ReadFile(
		filepath.Join(LOCKERS_PATH, getCallerDir(), filename),
	)

	if err != nil {
		http.Error(w, fmt.Errorf("Error reading file").Error(), http.StatusInternalServerError)
		return
	}

	w.Write(f)
	return
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Fail .env")
	}

	LOCKERS_PATH = os.Getenv("LOCKERS_PATH")

	mux := http.NewServeMux()
	mux.HandleFunc("/file", GetFile)

	srv := &http.Server{
		Addr:    "0.0.0.0:3000",
		Handler: mux,
	}

	fmt.Printf("> Starting server...\n")

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalln(err)
	}
}
