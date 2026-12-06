package main

import (
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type Server struct {
	port int
}

func sendHttpRequest(destination string, destinationPort int, requestURL string) error {
	reqURL, err := url.ParseRequestURI(requestURL)
	if err != nil {
		fmt.Print(reqURL)
		return err
	}

	destURL, err := url.Parse("http://" + destination + ":" + fmt.Sprintf("%d", destinationPort))
	if err != nil {
		return err
	}

	client := &http.Client{}

	req, err := http.NewRequest("GET", destURL.String(), nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("request failed with status code %d", resp.StatusCode)
	}

	body, err := resp.Body.Read(nil)
	if err != nil {
		fmt.Print(body)
		return err
	}

	return nil
}

func (s *Server) start() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Hello from the server (load balancer)")
	})

	fmt.Printf("Server running on port %d...\n", s.port)
	time.Sleep(100 * time.Millisecond)
	http.ListenAndServe(fmt.Sprintf(":%d", s.port), nil)
}

func main() {
	s := &Server{port: 8000}
	s.start()
}
