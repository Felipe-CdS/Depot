package server

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
)

func (s *Server) getFile(w http.ResponseWriter, fullpath string) {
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

func (s *Server) getFolderFilenames(w http.ResponseWriter, fullpath string) {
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
