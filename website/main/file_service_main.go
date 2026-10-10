package main

import (
	"fmt"
	gservices "general/services"
	"log"
	"os"
	"website/services"
)

func mainInstanceFileService(nameFileService string) gservices.IFileService {
	switch nameFileService {
	case "os":
		return services.InstanceOSFileService()
	default:
		panic(fmt.Sprintf("NOT FOUND FILE SERVICE: %s", nameFileService))
	}
}

func mainFileServiceFuncGetBytes(iFS gservices.IFileService, filename string) {
	bytes, errorGB := iFS.GetBytes("mainFileServiceFuncGetBytes", filename)
	if errorGB != nil {
		log.Printf("Error: %v", errorGB)
		return
	}
	log.Printf("Success: %v", bytes)
}

func mainFileServiceFuncAppendStringAndReadString(iFS gservices.IFileService, filename string, str string, secondStr string) {
	errorAS := iFS.AppendString("mainFileServiceFuncAppendStringAndReadString", fmt.Sprintf("test_file_%s", filename), str)
	if errorAS != nil {
		log.Printf("Error: %v", errorAS)
		return
	}
	secondErrorAS := iFS.AppendString("mainFileServiceFuncAppendStringAndReadString", fmt.Sprintf("test_file_%s", filename), secondStr)
	if secondErrorAS != nil {
		log.Printf("Error: %v", secondErrorAS)
		return
	}
	str, errorRS := iFS.ReadString("mainFileServiceFuncAppendStringAndReadString", fmt.Sprintf("test_file_%s", filename))
	if errorRS != nil {
		log.Printf("Error: %v", errorRS)
		return
	}
	log.Printf("Success: %s", str)
}

func mainFileServiceFuncWriteJSONAndReadJSON(iFS gservices.IFileService, filename string, m map[string]any, secodnM map[string]any) {
	errorWJ := iFS.WriteJSON("mainFileServiceFuncWriteJSONAndReadJSON", fmt.Sprintf("test_file_%s", filename), m)
	if errorWJ != nil {
		log.Printf("Error: %v", errorWJ)
		return
	}
	secondErrorWJ := iFS.WriteJSON("mainFileServiceFuncWriteJSONAndReadJSON", fmt.Sprintf("test_file_%s", filename), secodnM)
	if secondErrorWJ != nil {
		log.Printf("Error: %v", secondErrorWJ)
		return
	}
	json, errorRJ := iFS.ReadJSON("mainFileServiceFuncWriteJSONAndReadJSON", fmt.Sprintf("test_file_%s", filename))
	if errorRJ != nil {
		log.Printf("Error: %v", errorRJ)
		return
	}
	log.Printf("Success: %v", json)
}

func mainFileServiceFuncWriteJSONsAndReadJSONs(iFS gservices.IFileService, filename string, ms []map[string]any, secondMs []map[string]any) {
	errorWJs := iFS.WriteJSONs("mainFileServiceFuncWriteJSONsAndReadJSONs", fmt.Sprintf("test_file_%s", filename), ms)
	if errorWJs != nil {
		log.Printf("Error: %v", errorWJs)
		return
	}
	secondErrorWJs := iFS.WriteJSONs("mainFileServiceFuncWriteJSONsAndReadJSONs", fmt.Sprintf("test_file_%s", filename), secondMs)
	if secondErrorWJs != nil {
		log.Printf("Error: %v", secondErrorWJs)
		return
	}
	jsons, errorRJs := iFS.ReadJSONs("mainFileServiceFuncWriteJSONsAndReadJSONs", fmt.Sprintf("test_file_%s", filename))
	if errorRJs != nil {
		log.Printf("Error: %v", errorRJs)
		return
	}
	log.Printf("Success: %v", jsons)
}

func mainFileServiceFuncReadXML(iFS gservices.IFileService, filename string) {
	xml, errorRX := iFS.ReadXML("mainFileServiceFuncReadXML", filename)
	if errorRX != nil {
		log.Printf("Error: %v", errorRX)
		return
	}
	log.Printf("Success: %v", xml)
}

func main() {
	if len(os.Args) < 1 {
		log.Println("Need: FILE_SERVICE")
		return
	}
	nameFileService := os.Args[1]
	mIFS := mainInstanceFileService(nameFileService)
	mainFileServiceFuncGetBytes(mIFS, "./assets/disk_descriptor.xml")
	mainFileServiceFuncAppendStringAndReadString(mIFS, "1.log", "test", "test2")
	mainFileServiceFuncWriteJSONAndReadJSON(
		mIFS,
		"2.json",
		map[string]any{"cat": "meow", "number": 1212},
		map[string]any{"catq": map[string]any{"meow": "deutch"}, "qwqwnumber": 1212},
	)
	mainFileServiceFuncWriteJSONsAndReadJSONs(
		mIFS,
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
	mainFileServiceFuncReadXML(
		mIFS,
		"./assets/disk_descriptor.xml",
	)
}
