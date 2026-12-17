package main

import (
	"encoding/json"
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

	if filename == ".DS_Store" {
		http.Error(w, fmt.Errorf("fuck DS_Store").Error(), http.StatusTeapot)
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

func GetFolderFilenames(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, fmt.Errorf("Wrong method or unauthorized").Error(), http.StatusNotFound)
		return
	}

	filename := r.URL.Query().Get("fn")

	if filename == "" {
		http.Error(w, fmt.Errorf("File not found").Error(), http.StatusNotFound)
		return
	}

	dir, err := os.ReadDir(
		filepath.Join(LOCKERS_PATH, getCallerDir(), filename),
	)

	if err != nil {
		log.Println(err)
		http.Error(w, fmt.Errorf("Error reading folder").Error(), http.StatusInternalServerError)
		return
	}

	var files []string

	for _, e := range dir {
		files = append(files, e.Name())
	}

	jsonResp, err := json.Marshal(files)

	if err != nil {
		log.Println(err)
		http.Error(w, fmt.Errorf("Error creating response").Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("content-type", "application/json")
	w.Write(jsonResp)
	return
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Fail .env")
	}

	LOCKERS_PATH = os.Getenv("LOCKERS_PATH")

	mux := http.NewServeMux()
	mux.HandleFunc("/file", GetFile)
	mux.HandleFunc("/folder", GetFolderFilenames)

	srv := &http.Server{
		Addr:    "0.0.0.0:3000",
		Handler: mux,
	}

	fmt.Printf("> Starting server... | LOCKERS_PATH: %s \n", LOCKERS_PATH)

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalln(err)
	}
}
