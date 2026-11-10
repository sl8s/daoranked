package main

import (
	"html/template"
	"log"
	"net/http"
	"strings"
	"website/services"
)

func page(w http.ResponseWriter, r *http.Request) {
	templ, errorParseFiles := template.ParseFiles("./main/upload_files_main.html")
	if errorParseFiles != nil {
		log.Printf("Error template: %v", errorParseFiles)
		return
	}
	templ.Execute(w, nil)
}

func handleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		log.Printf("Method != http.MethodPost: %s", r.Method)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 200*1024)
	fileXML, handlerFormFileXML, errorFormFileXML := r.FormFile("file_xml")
	if errorFormFileXML != nil {
		log.Printf("Error: %v", errorFormFileXML)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	defer fileXML.Close()
	filePNG, handlerFormFilePNG, errorFormFilePNG := r.FormFile("file_png")
	if errorFormFilePNG != nil {
		log.Printf("Error: %v", errorFormFilePNG)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	defer filePNG.Close()
	notHasSuffixXML := !(strings.HasSuffix(handlerFormFileXML.Filename, ".xml"))
	if notHasSuffixXML {
		log.Printf("Error: XML (Filename: %s, Size: %d (KB))", handlerFormFileXML.Filename, handlerFormFileXML.Size)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	notHasSuffixPNG := !(strings.HasSuffix(handlerFormFilePNG.Filename, ".png"))
	if notHasSuffixPNG {
		log.Printf("Error: PNG (Filename: %s, Size: %d (KB))", handlerFormFilePNG.Filename, handlerFormFilePNG.Size)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	instance, errorIS := services.InstanceService()
	if errorIS != nil {
		log.Printf("Error: %v", errorIS)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	mFileXML, errorRXMLFR := instance.ReadXMLFromReader("handleUpload", fileXML)
	if errorRXMLFR != nil {
		log.Printf("Error: %v", errorRXMLFR)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	bytesFilePNG, errorGBFR := instance.GetBytesFromReader("handleUpload", filePNG)
	if errorGBFR != nil {
		log.Printf("Error: %v", errorGBFR)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	log.Printf("Success: XML (Filename: %s, Size: %d (KB), Map: %v), PNG (Filename: %s, Size: %d (KB), Bytes: %v)",
		handlerFormFileXML.Filename,
		handlerFormFileXML.Size,
		mFileXML,
		handlerFormFilePNG.Filename,
		handlerFormFilePNG.Size,
		bytesFilePNG,
	)
	http.Redirect(w, r, "/", http.StatusFound)
}

func init() {
	errorITSFUFM := services.InitToServiceForUploadFilesMain()
	if errorITSFUFM != nil {
		log.Printf("Error: %v", errorITSFUFM)
		return
	}
}

// Success: 1
func main() {
	http.HandleFunc("/", page)
	http.HandleFunc("/handle_upload", handleUpload)
	http.ListenAndServe(":8080", nil)
}
