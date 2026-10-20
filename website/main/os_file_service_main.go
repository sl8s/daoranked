package main

import (
	"fmt"
	gservices "general/services"
	"log"
	"website/services"
)

func mainOSFileServiceFuncGetBytes(iOSFS gservices.IOSFileService, filename string) {
	bytes, errorGB := iOSFS.GetBytes("mainOSFileServiceFuncGetBytes", filename)
	if errorGB != nil {
		log.Printf("Error: %v", errorGB)
		return
	}
	log.Printf("Success: %v", bytes)
}

func mainOSFileServiceFuncAppendStringAndReadString(iOSFS gservices.IOSFileService, filename string, str string, secondStr string) {
	errorAS := iOSFS.AppendString("mainOSFileServiceFuncAppendStringAndReadString", fmt.Sprintf("test_file_%s", filename), str)
	if errorAS != nil {
		log.Printf("Error: %v", errorAS)
		return
	}
	secondErrorAS := iOSFS.AppendString("mainOSFileServiceFuncAppendStringAndReadString", fmt.Sprintf("test_file_%s", filename), secondStr)
	if secondErrorAS != nil {
		log.Printf("Error: %v", secondErrorAS)
		return
	}
	str, errorRS := iOSFS.ReadString("mainOSFileServiceFuncAppendStringAndReadString", fmt.Sprintf("test_file_%s", filename))
	if errorRS != nil {
		log.Printf("Error: %v", errorRS)
		return
	}
	log.Printf("Success: %s", str)
}

func mainOSFileServiceFuncWriteJSONAndReadJSON(iOSFS gservices.IOSFileService, filename string, m map[string]any, secodnM map[string]any) {
	errorWJ := iOSFS.WriteJSON("mainOSFileServiceFuncWriteJSONAndReadJSON", fmt.Sprintf("test_file_%s", filename), m)
	if errorWJ != nil {
		log.Printf("Error: %v", errorWJ)
		return
	}
	secondErrorWJ := iOSFS.WriteJSON("mainOSFileServiceFuncWriteJSONAndReadJSON", fmt.Sprintf("test_file_%s", filename), secodnM)
	if secondErrorWJ != nil {
		log.Printf("Error: %v", secondErrorWJ)
		return
	}
	json, errorRJ := iOSFS.ReadJSON("mainOSFileServiceFuncWriteJSONAndReadJSON", fmt.Sprintf("test_file_%s", filename))
	if errorRJ != nil {
		log.Printf("Error: %v", errorRJ)
		return
	}
	log.Printf("Success: %v", json)
}

func mainOSFileServiceFuncWriteJSONsAndReadJSONs(iOSFS gservices.IOSFileService, filename string, ms []map[string]any, secondMs []map[string]any) {
	errorWJs := iOSFS.WriteJSONs("mainOSFileServiceFuncWriteJSONsAndReadJSONs", fmt.Sprintf("test_file_%s", filename), ms)
	if errorWJs != nil {
		log.Printf("Error: %v", errorWJs)
		return
	}
	secondErrorWJs := iOSFS.WriteJSONs("mainOSFileServiceFuncWriteJSONsAndReadJSONs", fmt.Sprintf("test_file_%s", filename), secondMs)
	if secondErrorWJs != nil {
		log.Printf("Error: %v", secondErrorWJs)
		return
	}
	jsons, errorRJs := iOSFS.ReadJSONs("mainOSFileServiceFuncWriteJSONsAndReadJSONs", fmt.Sprintf("test_file_%s", filename))
	if errorRJs != nil {
		log.Printf("Error: %v", errorRJs)
		return
	}
	log.Printf("Success: %v", jsons)
}

func mainOSFileServiceFuncReadXML(iOSFS gservices.IOSFileService, filename string) {
	xml, errorRX := iOSFS.ReadXML("mainOSFileServiceFuncReadXML", filename)
	if errorRX != nil {
		log.Printf("Error: %v", errorRX)
		return
	}
	log.Printf("Success: %v", xml)
}

func main() {
	instance := services.InstanceOSFileService()
	mainOSFileServiceFuncGetBytes(instance, "./assets/disk_descriptor.xml")
	mainOSFileServiceFuncAppendStringAndReadString(instance, "1.log", "test", "test2")
	mainOSFileServiceFuncWriteJSONAndReadJSON(
		instance,
		"2.json",
		map[string]any{"cat": "meow", "number": 1212},
		map[string]any{"catq": map[string]any{"meow": "deutch"}, "qwqwnumber": 1212},
	)
	mainOSFileServiceFuncWriteJSONsAndReadJSONs(
		instance,
		"3.json",
		[]map[string]any{
			{"cat": "meow", "number": 1212},
			{"cat": "meow2", "number": 12122},
		},
		[]map[string]any{
			{"cat": "meoww1fewewe2", "number": 1212},
			{"cat": "meoww121212", "number": 1212},
			{"cat": "meow2", "number": 12122},
		},
	)
	mainOSFileServiceFuncReadXML(
		instance,
		"./assets/disk_descriptor.xml",
	)
}
