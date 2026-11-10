package main

import (
	"log"
	"website/services"
)

// Success: 1
func main() {
	errorITSFJCAPIM := services.InitToServiceForJsonipComAPIMain()
	if errorITSFJCAPIM != nil {
		log.Printf("Error: %v", errorITSFJCAPIM)
		return
	}
	instance, errorIS := services.InstanceService()
	if errorIS != nil {
		log.Printf("Error: %v", errorIS)
		services.DisposeToServiceForJsonipComAPIMain()
		return
	}
	mGet, errorGet := instance.Get(
		"main",
		"https://jsonip.com",
		map[string]string{
			"Content-Type": "application/json",
		},
		map[string]string{},
		map[string]string{},
	)
	if errorGet != nil {
		log.Printf("Error: %v", errorGet)
		services.DisposeToServiceForJsonipComAPIMain()
		return
	}
	log.Printf("Success: %v", mGet)
	errorDTSFJCAPIM := services.DisposeToServiceForJsonipComAPIMain()
	if errorDTSFJCAPIM != nil {
		log.Println(errorDTSFJCAPIM)
		return
	}
}
