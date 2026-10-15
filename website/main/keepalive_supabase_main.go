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

func mainSQLDatabaseServiceFuncExecsAndExec(iSQLDS gservices.ISQLDatabaseService, query string, argss [][]any, secondQuery string, args []any) {
	errorExecs := iSQLDS.Execs("mainSQLDatabaseServiceFuncExecsAndExec", query, argss)
	if errorExecs != nil {
		log.Printf("Error: %v", errorExecs)
		return
	}
	log.Printf("Success: nil")
	errorExec := iSQLDS.Exec("mainSQLDatabaseServiceFuncExecsAndExec", secondQuery, args)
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
	mainSQLDatabaseServiceFuncExecsAndExec(
		mISQLDS,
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
	thirdError := mainDisposeToSQLDatabaseService(nameSQLDatabaseService)
	if thirdError != nil {
		log.Printf("Error: %v", thirdError)
		return
	}
}
