package main

import (
	"fmt"
	"sync"
	"windows_service/services"
)

func main() {
	mainOSFileServiceFuncGetBytes()
	mainOSFileServiceFuncAppendStringAndReadString()
	mainOSFileServiceFuncAppendStringAndReadString()
	mainOSFileServiceFuncWriteJSONAndReadJSON()
	mainOSFileServiceFuncWriteJSONsAndReadJSONs()
	mainOSFileServiceFuncReadXML()
	mainOSFileServiceMultithreading()
}

func mainOSFileServiceFuncGetBytes() {
	iOSFS := services.InstanceOSFileService()
	bytes, errorGB := iOSFS.GetBytes("./assets/disk_descriptor.xml")
	if errorGB != nil {
		fmt.Println(errorGB)
		return
	}
	fmt.Println(bytes)
}

// Success
func mainOSFileServiceFuncAppendStringAndReadString() {
	iOSFS := services.InstanceOSFileService()
	errorWS := iOSFS.AppendString("1.log", "HaHaNaotiebistesti")
	if errorWS != nil {
		fmt.Println(errorWS)
		return
	}
	secondErrorWS := iOSFS.AppendString("1.log", "HaHwqw")
	if secondErrorWS != nil {
		fmt.Println(secondErrorWS)
		return
	}
	str, errorRS := iOSFS.ReadString("1.log")
	if errorRS != nil {
		fmt.Println(errorRS)
		return
	}
	fmt.Println(str)
}

// Success
func mainOSFileServiceFuncWriteJSONAndReadJSON() {
	iOSFS := services.InstanceOSFileService()
	errorWJ := iOSFS.WriteJSON("2.json", map[string]any{"cat": "meow", "number": 1212})
	if errorWJ != nil {
		fmt.Println(errorWJ)
		return
	}
	secondErrorWJ := iOSFS.WriteJSON("2.json", map[string]any{"catq": map[string]any{"meow": "deutch"}, "qwqwnumber": 1212})
	if secondErrorWJ != nil {
		fmt.Println(secondErrorWJ)
		return
	}
	json, errorRJ := iOSFS.ReadJSON("2.json")
	if errorRJ != nil {
		fmt.Println(errorRJ)
		return
	}
	fmt.Println(json)
}

// Success
func mainOSFileServiceFuncWriteJSONsAndReadJSONs() {
	iOSFS := services.InstanceOSFileService()
	errorWJs := iOSFS.WriteJSONs("3.json", []map[string]any{
		{"cat": "meow", "number": 1212},
		{"cat": "meow2", "number": 12122},
	})
	if errorWJs != nil {
		fmt.Println(errorWJs)
		return
	}
	secondErrorWJs := iOSFS.WriteJSONs("3.json", []map[string]any{
		{"cat": "meoww1fewewe2", "number": 1212},
		{"cat": "meoww121212", "number": 1212},
		{"cat": "meow2", "number": 12122},
	})
	if secondErrorWJs != nil {
		fmt.Println(secondErrorWJs)
		return
	}
	jsons, errorRJs := iOSFS.ReadJSONs("3.json")
	if errorRJs != nil {
		fmt.Println(errorRJs)
		return
	}
	fmt.Println(jsons)
}

// Success
func mainOSFileServiceFuncReadXML() {
	iOSFS := services.InstanceOSFileService()
	xml, errorRX := iOSFS.ReadXML("./assets/disk_descriptor.xml")
	if errorRX != nil {
		fmt.Println(errorRX)
		return
	}
	fmt.Println(xml)
}

// Success
func mainOSFileServiceMultithreading() {
	iOSFS := services.InstanceOSFileService()
	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		iOSFS.AppendString("4.log", "1")
	}()
	go func() {
		defer wg.Done()
		iOSFS.AppendString("4.log", "2")
	}()
	go func() {
		defer wg.Done()
		iOSFS.AppendString("4.log", "3")
	}()
	wg.Wait()
	str, error := iOSFS.ReadString("4.log")
	if error != nil {
		fmt.Println(error)
		return
	}
	fmt.Println(str)
}
