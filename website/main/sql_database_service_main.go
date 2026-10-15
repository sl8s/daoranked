package main

import (
	"fmt"
	gservices "general/services"
	"log"
	"os"
	"time"
	"website/services"
)

func mainInitToSQLDatabaseServiceFromUrlAndStrPool(nameSQLDatabaseService string, url string, strPool string) error {
	switch nameSQLDatabaseService {
	case "postgre":
		return services.InitToPostgreSQLDatabaseServiceFromUrlAndStrPool(url, strPool)
	default:
		panic(fmt.Sprintf("NOT FOUND SQL DATABASE SERVICE: %s", nameSQLDatabaseService))
	}
}

func mainDisposeToSQLDatabaseService(nameSQLDatabaseService string) error {
	switch nameSQLDatabaseService {
	case "postgre":
		return services.DisposeToPostgreSQLDatabaseService()
	default:
		panic(fmt.Sprintf("NOT FOUND SQL DATABASE SERVICE: %s", nameSQLDatabaseService))
	}
}

func mainInstanceSQLDatabaseService(nameSQLDatabaseService string) (gservices.ISQLDatabaseService, error) {
	switch nameSQLDatabaseService {
	case "postgre":
		return services.InstancePostgreSQLDatabaseService()
	default:
		panic(fmt.Sprintf("NOT FOUND SQL DATABASE SERVICE: %s", nameSQLDatabaseService))
	}
}

func mainSQLDatabaseServiceFuncExecAndRow(iSQLDS gservices.ISQLDatabaseService, query string, args []any, secondQuery string, secondArgs []any) {
	errorExec := iSQLDS.Exec("mainSQLDatabaseServiceFuncExecAndRow", query, args)
	if errorExec != nil {
		log.Printf("Error: %v", errorExec)
		return
	}
	log.Printf("Success: nil")
	m, errorRow := iSQLDS.Row("mainSQLDatabaseServiceFuncExecAndRow", secondQuery, secondArgs)
	if errorRow != nil {
		log.Printf("Error: %v", errorRow)
		return
	}
	log.Printf("Success: %v", m)
}

func mainSQLDatabaseServiceFuncExecsAndRows(iSQLDS gservices.ISQLDatabaseService, query string, argss [][]any, secondQuery string, args []any) {
	errorExecs := iSQLDS.Execs("mainSQLDatabaseServiceFuncExecsAndRows", query, argss)
	if errorExecs != nil {
		log.Printf("Error: %v", errorExecs)
		return
	}
	log.Printf("Success: nil")
	ms, errorRows := iSQLDS.Rows("mainSQLDatabaseServiceFuncExecsAndRows", secondQuery, args)
	if errorRows != nil {
		log.Printf("Error: %v", errorRows)
		return
	}
	log.Printf("Success: %v", ms)
}

func mainSQLDatabaseServiceFuncExec(iSQLDS gservices.ISQLDatabaseService, query string, args []any) {
	errorExec := iSQLDS.Exec("mainSQLDatabaseServiceFuncExec", query, args)
	if errorExec != nil {
		log.Printf("Error: %v", errorExec)
		return
	}
	log.Printf("Success: nil")
}

func main() {
	if len(os.Args) < 3 {
		log.Println("Need: SQL_DATABASE_SERVICE, DB_URL, DB_POOL")
		return
	}
	nameSQLDatabaseService := os.Args[1]
	dBURL := os.Args[2]
	dBPool := os.Args[3]
	error := mainInitToSQLDatabaseServiceFromUrlAndStrPool(nameSQLDatabaseService, dBURL, dBPool)
	if error != nil {
		log.Printf("Error: %v", error)
		return
	}
	mISQLDS, secondError := mainInstanceSQLDatabaseService(nameSQLDatabaseService)
	if secondError != nil {
		log.Printf("Error: %v", secondError)
		return
	}
	mainSQLDatabaseServiceFuncExecAndRow(
		mISQLDS,
		"INSERT INTO tests (id, created_at, name) VALUES ($1, $2, $3)",
		[]any{"test_id_52", time.Now().UTC(), "test_name_52"},
		"SELECT * FROM tests WHERE id=$1",
		[]any{"test_id_52"},
	)
	mainSQLDatabaseServiceFuncExecsAndRows(
		mISQLDS,
		"INSERT INTO tests (id, created_at, name) VALUES ($1, $2, $3)",
		[][]any{
			[]any{"test_id_32", time.Now().UTC(), "test_name_32"},
			[]any{"test_id_12", time.Now().UTC(), "test_name_12"},
		},
		"SELECT * FROM tests",
		[]any{},
	)
	mainSQLDatabaseServiceFuncExec(
		mISQLDS,
		"DELETE FROM tests",
		[]any{},
	)
	thirdError := mainDisposeToSQLDatabaseService(nameSQLDatabaseService)
	if thirdError != nil {
		log.Printf("Error: %v", thirdError)
		return
	}
}
