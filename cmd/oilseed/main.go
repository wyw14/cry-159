package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"oilseed/internal/api"
	"oilseed/internal/service"
)

func main() {
	address := os.Getenv("OILSEED_ADDR")
	if address == "" {
		address = "127.0.0.1:21259"
	}
	dataRoot := os.Getenv("OILSEED_DATA")
	if dataRoot == "" {
		dataRoot = "data"
	}
	app, err := service.NewApp(dataRoot)
	if err != nil {
		log.Fatal(err)
	}
	apiServer, err := api.NewServer(app)
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr: address,
		Handler: apiServer.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout: 30 * time.Second,
	}
	stopped := make(chan os.Signal, 1)
	signal.Notify(stopped, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-stopped
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(ctx)
	}()
	log.Printf("oilseed listening on %s", address)
	err = server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
