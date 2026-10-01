package main

import (
	"fmt"
	"os"
	"windows_service/services"
)

// CREATE TABLE person (id text, name text)
func main() {
	if len(os.Args) < 2 {
		fmt.Println("Need: POSTGRE_SQL_URL, POOL_DB")
		return
	}
	os.Setenv("POSTGRE_SQL_URL", os.Args[1])
	os.Setenv("POOL_DB", os.Args[2])
	errorITPSQLDS := services.InitToPostgreSQLDatabaseService()
	if errorITPSQLDS != nil {
		fmt.Println(errorITPSQLDS)
		return
	}
	mainPostgreSQLDatabaseServiceFuncExecAndRow()
	mainPostgreSQLDatabaseServiceFuncExecsAndRows()
	errorCTPSQLDS := services.CloseToPostgreSQLDatabaseService()
	if errorCTPSQLDS != nil {
		fmt.Println(errorCTPSQLDS)
		return
	}
}

// Success
func mainPostgreSQLDatabaseServiceFuncExecAndRow() {
	iPSQLDS, errorPSQLDS := services.InstancePostgreSQLDatabaseService()
	if errorPSQLDS != nil {
		fmt.Println(errorPSQLDS)
		return
	}
	errorExec := iPSQLDS.Exec("PostgreSQLDatabaseServiceMain", "INSERT INTO person (id, name) VALUES ($1, $2)", []any{"id52", "name52"})
	if errorExec != nil {
		fmt.Println(errorExec)
		return
	}
	m, errorRow := iPSQLDS.Row("PostgreSQLDatabaseServiceMain", "SELECT * FROM person WHERE id=$1", []any{"id52"})
	if errorRow != nil {
		fmt.Println(errorRow)
		return
	}
	fmt.Println(m)
}

// Success
func mainPostgreSQLDatabaseServiceFuncExecsAndRows() {
	iPSQLDS, errorPSQLDS := services.InstancePostgreSQLDatabaseService()
	if errorPSQLDS != nil {
		fmt.Println(errorPSQLDS)
		return
	}
	errorExecs := iPSQLDS.Execs("PostgreSQLDatabaseServiceMain", "INSERT INTO person (id, name) VALUES ($1, $2)", [][]any{[]any{"id32", "name32"}, []any{"id12", "name12"}})
	if errorExecs != nil {
		fmt.Println(errorExecs)
		return
	}
	ms, errorRows := iPSQLDS.Rows("PostgreSQLDatabaseServiceMain", "SELECT * FROM person WHERE id=$1", []any{"id32"})
	if errorRows != nil {
		fmt.Println(errorRows)
		return
	}
	fmt.Println(ms)
	secondMs, secondErrorRows := iPSQLDS.Rows("PostgreSQLDatabaseServiceMain", "SELECT * FROM person", []any{})
	if secondErrorRows != nil {
		fmt.Println(secondErrorRows)
		return
	}
	fmt.Println(secondMs)
}
