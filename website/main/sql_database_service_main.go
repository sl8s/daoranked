package main

import (
	"fmt"
	gservices "general/services"
	"log"
	"os"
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
	ms, errorRows := iSQLDS.Rows("mainSQLDatabaseServiceFuncExecsAndRows", secondQuery, args)
	if errorRows != nil {
		log.Printf("Error: %v", errorRows)
		return
	}
	log.Printf("Success: %v", ms)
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
		"INSERT INTO person (id, name) VALUES ($1, $2)",
		[]any{"id52", "name52"},
		"SELECT * FROM person WHERE id=$1",
		[]any{"id52"},
	)
	mainSQLDatabaseServiceFuncExecsAndRows(
		mISQLDS,
		"INSERT INTO person (id, name) VALUES ($1, $2)",
		[][]any{[]any{"id32", "name32"}, []any{"id12", "name12"}},
		"SELECT * FROM person",
		[]any{},
	)
	thirdError := mainDisposeToSQLDatabaseService(nameSQLDatabaseService)
	if thirdError != nil {
		log.Printf("Error: %v", thirdError)
		return
	}
}
