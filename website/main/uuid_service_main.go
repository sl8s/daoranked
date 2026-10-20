package main

import (
	gservices "general/services"
	"log"
	"website/services"
)

func mainUUIDServiceFuncGenerateFromVersionAndCheckVersionFromStrUUID(iUUIDS gservices.IUUIDService, version string) {
	uuid, errorGenerateFromVersion := iUUIDS.GenerateFromVersion("mainUUIDServiceFuncGenerateFromVersionAndCheckVersionFromStrUUID", version)
	if errorGenerateFromVersion != nil {
		log.Printf("Error: %v", errorGenerateFromVersion)
		return
	}
	log.Printf("Success: %s", uuid)
	responseVersion, errorCheckVersionFromStrUUID := iUUIDS.CheckVersionFromStrUUID("mainUUIDServiceFuncGenerateFromVersionAndCheckVersionFromStrUUID", uuid)
	if errorCheckVersionFromStrUUID != nil {
		log.Printf("Error: %v", errorCheckVersionFromStrUUID)
		return
	}
	log.Printf("Success: %s", responseVersion)
}

func main() {
	instance := services.InstanceUUIDService()
	mainUUIDServiceFuncGenerateFromVersionAndCheckVersionFromStrUUID(
		instance,
		"4",
	)
}
