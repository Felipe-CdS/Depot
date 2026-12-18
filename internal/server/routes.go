package server

import "net/http"

func (s *Server) Routes() *http.ServeMux {

	mux := http.NewServeMux()

	mux.HandleFunc("/file", func(w http.ResponseWriter, r *http.Request) {
		fullpath, err := s.basicMiddleware(r)

		if err != nil {
			http.Error(w, err.msg, err.status)
			return
		}

		s.getFile(w, fullpath)
	})

	mux.HandleFunc("/folder", func(w http.ResponseWriter, r *http.Request) {
		fullpath, err := s.basicMiddleware(r)

		if err != nil {
			http.Error(w, err.msg, err.status)
			return
		}

		s.getFolderFilenames(w, fullpath)
	})

	return mux
}
