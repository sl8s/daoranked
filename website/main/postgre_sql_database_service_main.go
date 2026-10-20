package main

import (
	gservices "general/services"
	"log"
	"os"
	"time"
	"website/services"
)

func mainPostgreSQLDatabaseServiceFuncExecAndRow(iPSQLDS gservices.IPostgreSQLDatabaseService, query string, args []any, secondQuery string, secondArgs []any) {
	errorExec := iPSQLDS.Exec("mainPostgreSQLDatabaseServiceFuncExecAndRow", query, args)
	if errorExec != nil {
		log.Printf("Error: %v", errorExec)
		return
	}
	log.Printf("Success: nil")
	m, errorRow := iPSQLDS.Row("mainPostgreSQLDatabaseServiceFuncExecAndRow", secondQuery, secondArgs)
	if errorRow != nil {
		log.Printf("Error: %v", errorRow)
		return
	}
	log.Printf("Success: %v", m)
}

func mainPostgreSQLDatabaseServiceFuncExecsAndRows(iPSQLDS gservices.IPostgreSQLDatabaseService, query string, argss [][]any, secondQuery string, args []any) {
	errorExecs := iPSQLDS.Execs("mainPostgreSQLDatabaseServiceFuncExecsAndRows", query, argss)
	if errorExecs != nil {
		log.Printf("Error: %v", errorExecs)
		return
	}
	log.Printf("Success: nil")
	ms, errorRows := iPSQLDS.Rows("mainPostgreSQLDatabaseServiceFuncExecsAndRows", secondQuery, args)
	if errorRows != nil {
		log.Printf("Error: %v", errorRows)
		return
	}
	log.Printf("Success: %v", ms)
}

func mainPostgreSQLDatabaseServiceFuncExec(iPSQLDS gservices.IPostgreSQLDatabaseService, query string, args []any) {
	errorExec := iPSQLDS.Exec("mainPostgreSQLDatabaseServiceFuncExec", query, args)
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
	mainPostgreSQLDatabaseServiceFuncExecAndRow(
		instance,
		"INSERT INTO tests (id, created_at, name) VALUES ($1, $2, $3)",
		[]any{"test_id_52", time.Now().UTC(), "test_name_52"},
		"SELECT * FROM tests WHERE id=$1",
		[]any{"test_id_52"},
	)
	mainPostgreSQLDatabaseServiceFuncExecsAndRows(
		instance,
		"INSERT INTO tests (id, created_at, name) VALUES ($1, $2, $3)",
		[][]any{
			[]any{"test_id_32", time.Now().UTC(), "test_name_32"},
			[]any{"test_id_12", time.Now().UTC(), "test_name_12"},
		},
		"SELECT * FROM tests",
		[]any{},
	)
	mainPostgreSQLDatabaseServiceFuncExec(
		instance,
		"DELETE FROM tests",
		[]any{},
	)
	errorDispose := services.DisposeToPostgreSQLDatabaseService()
	if errorDispose != nil {
		log.Printf("Error: %v", errorDispose)
		return
	}
}
