package main

import (
	"context"
	"fmt"
	"github.com/a-h/templ"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"website/services"
	"website/views"
)

func init() {
	err := services.InitToPostgreSQLDatabaseService()
	if err != nil {
		log.Printf("InitToPostgreSQLDatabaseService: %v", err)
		return
	}
}

func dispose() {
	services.CloseToReqRESTAPIService()
	err := services.CloseToPostgreSQLDatabaseService()
	if err != nil {
		log.Printf("CloseToPostgreSQLDatabaseService: %v", err)
		return
	}
}

// Official code (https://pkg.go.dev/net/http#example-Server.Shutdown)
func callShutdownIfErrorFromOfficialCode(srv *http.Server) {
	idleConnsClosed := make(chan struct{})
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt, syscall.SIGTERM)
		<-sigint
		if err := srv.Shutdown(context.Background()); err != nil {
			log.Printf("HTTP server Shutdown: %v", err)
			close(idleConnsClosed)
			return
		}
		close(idleConnsClosed)
	}()

	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		log.Printf("HTTP server ListenAndServe: %v", err)
		<-idleConnsClosed
		return
	}
	<-idleConnsClosed
}

func main() {
	addr := fmt.Sprintf("%s:%s", os.Getenv("HOST"), os.Getenv("PORT"))
	log.Printf("Listen: %s", addr)
	log.Printf("Version: %s", Version)
	log.Printf("Version templ: %s", templ.Version())
	mux := http.NewServeMux()
	mux.HandleFunc("/", views.HomeView)
	srv := &http.Server{
		Addr:    addr,
		Handler: mux,
	}
	srv.RegisterOnShutdown(func() {
		dispose()
	})
	callShutdownIfErrorFromOfficialCode(srv)
}
