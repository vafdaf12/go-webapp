package api

import "net/http"

//go:generate go tool oapi-codegen --config=config.yaml ../openapi.yaml

var _ ServerInterface = (*server)(nil)

type server struct {
}

func New() ServerInterface {
	return &server{}
}

// Get implements [ServerInterface].
func (s *server) Get(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(200)
	w.Write([]byte("Hello from the server!"))
}
