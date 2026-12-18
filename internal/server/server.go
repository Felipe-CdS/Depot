package server

type CallerSignatures struct {
	Basement string
}

type Server struct {
	lockersPath string
	signatures  CallerSignatures
}

func New(l string, c CallerSignatures) *Server {
	return &Server{
		lockersPath: l,
		signatures:  c,
	}
}
