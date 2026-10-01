package main

import (
	"golang.org/x/sys/windows/svc"
	"os"
	"path/filepath"
	"time"
	"windows_service/services"
)

var postgreSQLURL string
var poolDB string
var appWriteToken string
var appWriteURL string
var appWriteProjectId string
var appWriteBucketId string

func init() {
	errorInitDB := services.InitToPostgreSQLDatabaseService()
	if errorInitDB != nil {
		// Write to .log
		os.Exit(1)
		return
	}
}

func dispose(ticker *time.Ticker) {
	ticker.Stop()
	services.CloseToReqRESTAPIService()
	errorCloseDB := services.CloseToPostgreSQLDatabaseService()
	if errorCloseDB != nil {
		// Write to .log
		os.Exit(1)
		return
	}
	os.Exit(0)
}

func main() {
	os.Setenv("POSTGRE_SQL_URL", postgreSQLURL)
	os.Setenv("POOL_DB", poolDB)
	os.Setenv("APP_WRITE_TOKEN", appWriteToken)
	os.Setenv("APP_WRITE_URL", appWriteURL)
	os.Setenv("APP_WRITE_PROJECT_ID", appWriteProjectId)
	os.Setenv("APP_WRITE_BUCKET_ID", appWriteBucketId)
	exePath, _ := os.Executable()
	healthcheckFile, _ := os.OpenFile(
		filepath.Join(filepath.Dir(exePath), "healthcheck.log"),
		os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	defer healthcheckFile.Close()
	// Default JSON: { "character_path" : "q", "token_user" : ""}
	os.WriteFile(
		filepath.Join(filepath.Dir(exePath), "config.json"),
		[]byte("{}"), 0666)
	svc.Run("daorankedservice", &dAORanked{logFile: healthcheckFile, minutesPassed: 0})
}
