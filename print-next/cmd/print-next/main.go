package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"printnext"
	"syscall"
	"time"
)

func main() {
	config := printnext.Config{Password: os.Getenv("HOUSEHOLD_PASSWORD"), SigningKey: os.Getenv("SESSION_KEY"), Database: os.Getenv("DATABASE_PATH"), ThingiverseToken: os.Getenv("THINGIVERSE_TOKEN")}
	if config.Database == "" {
		config.Database = "print-next.db"
	}
	app, err := printnext.New(config)
	if err != nil {
		log.Fatal("Startup failed: ", err)
	}
	defer func() { _ = app.Close() }()
	address := os.Getenv("LISTEN_ADDRESS")
	if address == "" {
		address = ":8080"
	}
	server := &http.Server{Addr: address, Handler: app, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16384}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdown)
	}()
	log.Print("Print Next is ready")
	if err = server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal("Server stopped: ", err)
	}
}
