package main

import (
	gservices "general/services"
	"log"
	"website/services"
)

func mainGoregenXRegexpServiceFuncGenerateFromPatternAndHasMatchedFromIdAndPattern(iGXRS gservices.IGoregenXRegexpService, pattern string) {
	id, errorGenerateFromVersion := iGXRS.GenerateFromPattern(
		"mainGoregenXRegexpServiceFuncGenerateFromPatternAndHasMatchedFromIdAndPattern",
		pattern,
	)
	if errorGenerateFromVersion != nil {
		log.Printf("Error: %v", errorGenerateFromVersion)
		return
	}
	log.Printf("Success: %s", id)
	hasMatched, errorHasMatchedFromIdAndPattern := iGXRS.HasMatchedFromIdAndPattern(
		"mainGoregenXRegexpServiceFuncGenerateFromPatternAndHasMatchedFromIdAndPattern",
		id,
		pattern,
	)
	if errorHasMatchedFromIdAndPattern != nil {
		log.Printf("Error: %v", errorHasMatchedFromIdAndPattern)
		return
	}
	log.Printf("Success: %t", hasMatched)
}

func main() {
	instance := services.InstanceGoregenXRegexpService()
	mainGoregenXRegexpServiceFuncGenerateFromPatternAndHasMatchedFromIdAndPattern(
		instance,
		"^[a-zA-Z0-9]{10}$",
	)
}
