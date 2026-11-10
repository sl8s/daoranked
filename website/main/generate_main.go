package main

import (
	"log"
	"website/services"
)

// Success: 4
func main() {
	errorITSFGM := services.InitToServiceForGenerateMain()
	if errorITSFGM != nil {
		log.Printf("Error: %v", errorITSFGM)
		return
	}
	instance, errorIS := services.InstanceService()
	if errorIS != nil {
		log.Printf("Error: %v", errorIS)
		return
	}
	id, errorGenerateFromVersion := instance.GenerateFromPattern(
		"main",
		"^[a-zA-Z0-9]{10}$",
	)
	if errorGenerateFromVersion != nil {
		log.Printf("Error: %v", errorGenerateFromVersion)
		return
	}
	log.Printf("Success: %s", id)
	hasMatched, errorHasMatchedFromIdAndPattern := instance.HasMatchedFromIdAndPattern(
		"main",
		id,
		"^[a-zA-Z0-9]{10}$",
	)
	if errorHasMatchedFromIdAndPattern != nil {
		log.Printf("Error: %v", errorHasMatchedFromIdAndPattern)
		return
	}
	log.Printf("Success: %t", hasMatched)
	uuid, errorGenerateFromVersion := instance.GenerateFromVersion(
		"main",
		"4",
	)
	if errorGenerateFromVersion != nil {
		log.Printf("Error: %v", errorGenerateFromVersion)
		return
	}
	log.Printf("Success: %s", uuid)
	responseVersion, errorCheckVersionFromStrUUID := instance.CheckVersionFromStrUUID(
		"main",
		uuid,
	)
	if errorCheckVersionFromStrUUID != nil {
		log.Printf("Error: %v", errorCheckVersionFromStrUUID)
		return
	}
	log.Printf("Success: %s", responseVersion)
}
