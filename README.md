# Load Balancer

I'm going to build a layer 7 load balancer in Go(My first time using the language).
The goal is to make a load balancer that can do the following things:

- Build a load balancer that can send traffic to two or more servers.
- Health check the servers.
- Handle a server going offline (failing a health check).
- Handle a server coming back online (passing a health check).

To run this (for now), you will have to install Go locally, and run it via the command:
```bash
go run internal/load_balancer/load_balancer.go
```