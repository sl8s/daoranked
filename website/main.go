package main

import (
	"context"
	"fmt"
	"general/utilities"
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
	error := services.InitToPostgreSQLDatabaseServiceFromUrlAndStrPool(
		os.Getenv(utilities.DBURL),
		os.Getenv(utilities.DBPool),
	)
	if error != nil {
		log.Println(error)
		return
	}
}

func dispose() {
	services.CloseToReqRESTAPIService()
	error := services.CloseToPostgreSQLDatabaseService()
	if error != nil {
		log.Println(error)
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
	// Version TEMPL
	log.Printf("Version templ: %s", templ.Version())
	// Version TEMPL
	mux := http.NewServeMux()
	mux.HandleFunc("/", views.HomeView)
	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", os.Getenv(utilities.Port)),
		Handler: mux,
	}
	server.RegisterOnShutdown(func() {
		dispose()
	})
	callShutdownIfErrorFromOfficialCode(server)
}
