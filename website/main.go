package main

import (
	"context"
	"fmt"
	"general/utilities"
	"github.com/a-h/templ"
	"github.com/sl8s/smv/packages/smvgo/v2"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"website/services"
	"website/views"
)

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

func init() {
	errorsq := services.ErrorsIfNotExistsFromEnvs([]string{
		utilities.Port,
		utilities.DBURL,
		utilities.DBPool,
		utilities.AppWriteToken,
		utilities.AppWriteURL,
		utilities.AppWriteProjectID,
		utilities.AppWriteBucketID,
		utilities.CohereAPIKey,
		utilities.JWTSecretKey,
		utilities.GoogleOAuthClientID,
		utilities.GoogleOAuthClientSecret,
		utilities.GoogleOAuthURLCallback,
	})
	if len(errorsq) > 0 {
		log.Println(errorsq)
		return
	}
	errorITS := services.InitToService(
		os.Getenv(utilities.JWTSecretKey),
		"pgx",
		os.Getenv(utilities.DBURL),
		os.Getenv(utilities.DBPool),
	)
	if errorITS != nil {
		log.Println(errorITS)
		return
	}
}

func dispose() {
	errorDTS := services.DisposeToService()
	if errorDTS != nil {
		log.Println(errorDTS)
		return
	}
}

func main() {
	// Version website
	log.Printf("Version website: %s", main.Version)
	// Version website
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
