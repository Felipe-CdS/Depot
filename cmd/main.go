package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

var LOCKERS_PATH string

func getCallerDir(signature string) string {

	// These should be a real hash or auth in the future
	switch signature {
	case "1":
		return "basement"
	default:
		return "public"
	}
}

// Here we should have somekind of requester signature
// We should save all the signatures as env vars and
// only allow requests to the files that signature has access

// https://depot.com/file?signature=12345&fn=gallery/haerin_2.gif
// So with this signature 12345 we know the request is from basement
// from this fact the initial path should be Depot/basement

func GetFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Wrong method or unauthorized", http.StatusNotFound)
		return
	}

	filename := r.URL.Query().Get("fn")
	signature := r.URL.Query().Get("sig")

	if filename == "" || filename == ".DS_Store" {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	if strings.Contains(filename, "..") {
		http.Error(w, "", http.StatusForbidden)
		return
	}

	// We need some kind of check here to block any kind of path injection
	fullpath := filepath.Join(LOCKERS_PATH, getCallerDir(signature), filename)

	f, err := os.ReadFile(fullpath)

	if err != nil {
		log.Println(err.Error())

		if strings.Contains(err.Error(), "no such file or directory") {
			http.Error(w, "File not found", http.StatusNotFound)
			return
		}

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write(f)
	return
}

func GetFolderFilenames(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Wrong method or unauthorized", http.StatusNotFound)
		return
	}

	filename := r.URL.Query().Get("fn")
	signature := r.URL.Query().Get("sig")

	if filename == "" || filename == ".DS_Store" {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	if strings.Contains(filename, "..") {
		http.Error(w, "", http.StatusForbidden)
		return
	}

	// We need some kind of check here to block any kind of path injection
	fullpath := filepath.Join(LOCKERS_PATH, getCallerDir(signature), filename)

	dir, err := os.ReadDir(fullpath)

	if err != nil {
		log.Println(err)
		http.Error(w, "Error reading folder", http.StatusInternalServerError)
		return
	}

	var files []string

	for _, e := range dir {
		files = append(files, e.Name())
	}

	jsonResp, err := json.Marshal(files)

	if err != nil {
		log.Println(err)
		http.Error(w, "Error creating response", http.StatusInternalServerError)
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
