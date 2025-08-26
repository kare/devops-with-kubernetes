package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path"
	"syscall"
	"time"
)

func main() {
	name := path.Base(os.Args[0])
	prefix := fmt.Sprintf("%s: ", name)
	log.SetPrefix(prefix)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := fmt.Sprintf(":%s", port)
	server := &http.Server{
		Addr: addr,
	}
	go func() {
		log.Printf("Server started in port %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	sig := make(chan os.Signal, 10)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	log.Printf("killed by signal %s", <-sig)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil && err != context.DeadlineExceeded {
		fmt.Printf("HTTP server shutdown error: %v\n", err)
	} else if err == context.DeadlineExceeded {
		log.Print("HTTP server shutdown timeout exceeded, closing all connections")
		if err := server.Close(); err != nil {
			log.Printf("HTTP server close error: %v", err)
		}
	} else {
		log.Print("HTTP server shutdown complete")
	}
}
