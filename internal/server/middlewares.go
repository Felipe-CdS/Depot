package server

import (
	"net/http"
	"path/filepath"
	"strings"
)

type MiddlewareErr struct {
	msg    string
	status int
}

func (s *Server) basicMiddleware(r *http.Request) (string, *MiddlewareErr) {
	if r.Method != "GET" {
		return "", &MiddlewareErr{
			msg:    "Wrong method or unauthorized",
			status: http.StatusNotFound,
		}
	}

	filename := r.URL.Query().Get("fn")
	authToken := r.Header.Get("x-api-key")

	if filename == "" || filename == ".DS_Store" {
		return "", &MiddlewareErr{
			msg:    "File not found",
			status: http.StatusNotFound,
		}
	}

	// We need some kind of check here to block any kind of path injection
	if strings.Contains(filename, "..") {
		return "", &MiddlewareErr{
			msg:    "",
			status: http.StatusForbidden,
		}
	}

	callerDir := getCallerDir(authToken, s.signatures)
	fullpath := filepath.Join(s.lockersPath, callerDir, filename)

	return fullpath, nil
}

func getCallerDir(auth string, signatures CallerSignatures) string {
	switch auth {
	case signatures.Basement:
		return "basement"
	default:
		return "public"
	}
}
