package main

import (
	"context"
	"log"
	"time"

	"github.com/ghost-gopher/hunter-kit/pkg/daemon"
)

func main() {
	settings := &daemon.Settings{
		ProcessFilePath: "./hunter-example.pid",
		RunnerFunction:  run,
	}

	daemon.Start(settings)
}

func run(ctx context.Context) error {
	log.Println("hunter-kit: service started")
	defer log.Println("hunter-kit: service stopped")

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case t := <-ticker.C:
			log.Printf("hunter-kit: heartbeat at %s", t.Format(time.RFC3339))
		}
	}
}
