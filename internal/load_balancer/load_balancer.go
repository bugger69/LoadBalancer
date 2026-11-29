package main

import (
	"fmt"
	"net/http"
)

type Server struct {
	port int
}

func (s *Server) start() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Hello from the server (load balancer)")
	})

	http.ListenAndServe(fmt.Sprintf(":%d", s.port), nil)
}

func main() {
	s := &Server{port: 8000}
	s.start()
}
