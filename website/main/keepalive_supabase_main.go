package main

import (
	gservices "general/services"
	"log"
	"os"
	"time"
	"website/services"
)

func mainPostgreSQLDatabaseServiceFuncExecsAndExec(iPSQLDS gservices.IPostgreSQLDatabaseService, query string, argss [][]any, secondQuery string, args []any) {
	errorExecs := iPSQLDS.Execs("mainPostgreSQLDatabaseServiceFuncExecsAndExec", query, argss)
	if errorExecs != nil {
		log.Printf("Error: %v", errorExecs)
		return
	}
	log.Printf("Success: nil")
	errorExec := iPSQLDS.Exec("mainPostgreSQLDatabaseServiceFuncExecsAndExec", secondQuery, args)
	if errorExec != nil {
		log.Printf("Error: %v", errorExec)
		return
	}
	log.Printf("Success: nil")
}

func main() {
	if len(os.Args) < 2 {
		log.Println("Need: DB_URL, DB_POOL")
		return
	}
	dBURL := os.Args[1]
	dBPool := os.Args[2]
	services.InitToPostgreSQLDatabaseServiceFromUrlAndStrPool(dBURL, dBPool)
	instance, errorInstance := services.InstancePostgreSQLDatabaseService()
	if errorInstance != nil {
		log.Printf("Error: %v", errorInstance)
		return
	}
	mainPostgreSQLDatabaseServiceFuncExecsAndExec(
		instance,
		"INSERT INTO tests (id, created_at, name) VALUES ($1, $2, $3)",
		[][]any{
			[]any{"test_id_1", time.Now().UTC(), "test_name_1"},
			[]any{"test_id_2", time.Now().UTC(), "test_name_2"},
			[]any{"test_id_3", time.Now().UTC(), "test_name_3"},
			[]any{"test_id_4", time.Now().UTC(), "test_name_4"},
			[]any{"test_id_5", time.Now().UTC(), "test_name_5"},
			[]any{"test_id_6", time.Now().UTC(), "test_name_6"},
			[]any{"test_id_7", time.Now().UTC(), "test_name_7"},
			[]any{"test_id_8", time.Now().UTC(), "test_name_8"},
			[]any{"test_id_9", time.Now().UTC(), "test_name_9"},
			[]any{"test_id_10", time.Now().UTC(), "test_name_10"},
		},
		"DELETE FROM tests",
		[]any{},
	)
	errorDispose := services.DisposeToPostgreSQLDatabaseService()
	if errorDispose != nil {
		log.Printf("Error: %v", errorDispose)
		return
	}
}
