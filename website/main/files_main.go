package main

import (
	"log"
	"strings"
	"website/services"
)

// Success: 7
func main() {
	errorITSFFsM := services.InitToServiceForFilesMain()
	if errorITSFFsM != nil {
		log.Printf("Error: %v", errorITSFFsM)
		return
	}
	instance, errorIS := services.InstanceService()
	if errorIS != nil {
		log.Printf("Error: %v", errorIS)
		return
	}
	bytes, errorGB := instance.GetBytes(
		"main",
		"./assets/disk_descriptor.xml",
	)
	if errorGB != nil {
		log.Printf("Error: %v", errorGB)
		return
	}
	log.Printf("Success: %v", bytes)
	bytesFR, errorGBFR := instance.GetBytesFromReader(
		"main",
		strings.NewReader("<?xml version=\"1.0\" encoding=\"UTF-8\" ?><Config Status=\"ok\"><Version>1.0</Version></Config>"),
	)
	if errorGBFR != nil {
		log.Printf("Error: %v", errorGBFR)
		return
	}
	log.Printf("Success: %v", bytesFR)
	errorAS := instance.AppendString(
		"main",
		"test_file_1.log",
		"test",
	)
	if errorAS != nil {
		log.Printf("Error: %v", errorAS)
		return
	}
	secondErrorAS := instance.AppendString(
		"main",
		"test_file_1.log",
		"test2",
	)
	if secondErrorAS != nil {
		log.Printf("Error: %v", secondErrorAS)
		return
	}
	strRS, errorRS := instance.ReadString(
		"main",
		"test_file_1.log",
	)
	if errorRS != nil {
		log.Printf("Error: %v", errorRS)
		return
	}
	log.Printf("Success: %s", strRS)
	errorWJ := instance.WriteJSON(
		"main",
		"test_file_2.json",
		map[string]any{"cat": "meow", "number": 1212},
	)
	if errorWJ != nil {
		log.Printf("Error: %v", errorWJ)
		return
	}
	mRJSON, errorRJSON := instance.ReadJSON(
		"main",
		"test_file_2.json",
	)
	if errorRJSON != nil {
		log.Printf("Error: %v", errorRJSON)
		return
	}
	log.Printf("Success: %v", mRJSON)
	errorWJs := instance.WriteJSONs(
		"main",
		"test_file_3.json",
		[]map[string]any{
			{"cat": "meow", "number": 1212},
			{"cat": "meow2", "number": 12122},
		},
	)
	if errorWJs != nil {
		log.Printf("Error: %v", errorWJs)
		return
	}
	msRJSONs, errorRJSONs := instance.ReadJSONs(
		"main",
		"test_file_3.json",
	)
	if errorRJSONs != nil {
		log.Printf("Error: %v", errorRJSONs)
		return
	}
	log.Printf("Success: %v", msRJSONs)
	mRXML, errorRXML := instance.ReadXML(
		"main",
		"./assets/disk_descriptor.xml",
	)
	if errorRXML != nil {
		log.Printf("Error: %v", errorRXML)
		return
	}
	log.Printf("Success: %v", mRXML)
	mRXMLFR, errorRXMLFR := instance.ReadXMLFromReader(
		"main",
		strings.NewReader("<?xml version=\"1.0\" encoding=\"UTF-8\" ?><Config Status=\"ok\"><Version>1.0</Version></Config>"),
	)
	if errorRXMLFR != nil {
		log.Printf("Error: %v", errorRXMLFR)
		return
	}
	log.Printf("Success: %v", mRXMLFR)
}
