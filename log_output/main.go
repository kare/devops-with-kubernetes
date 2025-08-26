package main

import (
	"crypto/rand"
	"fmt"
	"log"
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

	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	r := rand.Text()
	go func() {
		for {
			log.Print(r)
			<-timer.C
			timer.Reset(5 * time.Second)
		}
	}()

	sig := make(chan os.Signal, 10)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	log.Printf("killed by signal %s", <-sig)
}
