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

func initToPostgreSQLDatabaseService() {
	error := services.InitToPostgreSQLDatabaseServiceFromUrlAndStrPool(
		os.Getenv(utilities.DBURL),
		os.Getenv(utilities.DBPool),
	)
	if error != nil {
		log.Println(error)
		return
	}
}

func initToJWTService() {
	error := services.InitToJWTServiceFromSecretKey(
		os.Getenv(utilities.JWTSecretKey),
	)
	if error != nil {
		log.Println(error)
		return
	}
}

func disposeToPostgreSQLDatabaseService() {
	error := services.DisposeToPostgreSQLDatabaseService()
	if error != nil {
		log.Println(error)
		return
	}
}

func disposeToJWTService() {
	error := services.DisposeToJWTService()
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

func notHasLeastOneEnvsFromNamesEnvs(namesEnvs []string) bool {
	notHasLeastOneEnvs := false
	if len(namesEnvs) <= 0 {
		return notHasLeastOneEnvs
	}
	for _, nameEnv := range namesEnvs {
		_, existsEnv := os.LookupEnv(nameEnv)
		if existsEnv {
			continue
		}
		log.Println(smvgo.NewLocalError("notHasLeastOneEnvsFromNamesEnvs", smvgo.DeveloperByEnumGuilty(), fmt.Sprintf("not exists env: %s", nameEnv)))
		if notHasLeastOneEnvs {
			continue
		}
		notHasLeastOneEnvs = true
	}
	return notHasLeastOneEnvs
}

func init() {
	namesEnvs := []string{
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
	}
	if notHasLeastOneEnvsFromNamesEnvs(namesEnvs) {
		return
	}
	initToPostgreSQLDatabaseService()
	initToJWTService()
}

func dispose() {
	services.DisposeToReqRESTAPIService()
	disposeToPostgreSQLDatabaseService()
	disposeToJWTService()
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
