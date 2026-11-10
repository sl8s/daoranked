package main

import (
	"log"
	"os"
	"time"
	"website/services"
)

// Success: 5
func main() {
	if len(os.Args) < 2 {
		log.Println("Need: DB_URL, DB_POOL")
		return
	}
	dBURL := os.Args[1]
	dBPool := os.Args[2]
	errorITSFDBM := services.InitToServiceForDBMain(
		"pgx",
		dBURL,
		dBPool,
	)
	if errorITSFDBM != nil {
		log.Printf("Error: %v", errorITSFDBM)
		return
	}
	instance, errorIS := services.InstanceService()
	if errorIS != nil {
		log.Printf("Error: %v", errorIS)
		services.DisposeToServiceForDBMain()
		return
	}
	errorExec := instance.Exec(
		"main",
		"INSERT INTO tests (id, created_at, name) VALUES ($1, $2, $3)",
		[]any{"test_id_52", time.Now().UTC(), "test_name_52"},
	)
	if errorExec != nil {
		log.Printf("Error: %v", errorExec)
		services.DisposeToServiceForDBMain()
		return
	}
	log.Printf("Success: nil")
	mRow, errorRow := instance.Row(
		"main",
		"SELECT * FROM tests WHERE id=$1",
		[]any{"test_id_52"},
	)
	if errorRow != nil {
		log.Printf("Error: %v", errorRow)
		services.DisposeToServiceForDBMain()
		return
	}
	log.Printf("Success: %v", mRow)
	errorExecs := instance.Execs(
		"main",
		"INSERT INTO tests (id, created_at, name) VALUES ($1, $2, $3)",
		[][]any{
			[]any{"test_id_32", time.Now().UTC(), "test_name_32"},
			[]any{"test_id_12", time.Now().UTC(), "test_name_12"},
		},
	)
	if errorExecs != nil {
		log.Printf("Error: %v", errorExecs)
		services.DisposeToServiceForDBMain()
		return
	}
	log.Println("Success: nil")
	msRows, errorRows := instance.Rows(
		"main",
		"SELECT * FROM tests",
		[]any{},
	)
	if errorRows != nil {
		log.Printf("Error: %v", errorRows)
		services.DisposeToServiceForDBMain()
		return
	}
	log.Printf("Success: %v", msRows)
	secondErrorExec := instance.Exec(
		"main",
		"DELETE FROM tests",
		[]any{},
	)
	if secondErrorExec != nil {
		log.Printf("Error: %v", secondErrorExec)
		services.DisposeToServiceForDBMain()
		return
	}
	log.Println("Success: nil")
	errorDTSFDBM := services.DisposeToServiceForDBMain()
	if errorDTSFDBM != nil {
		log.Println(errorDTSFDBM)
		return
	}
}
