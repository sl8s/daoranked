package main

import (
	"html/template"
	"io"
	"log"
	"net/http"
	"strings"
)

func page(w http.ResponseWriter, r *http.Request) {
	templ, errorParseFiles := template.ParseFiles("./main/upload_files_main.html")
	if errorParseFiles != nil {
		log.Printf("Error template: %v", errorParseFiles)
		return
	}
	templ.Execute(w, nil)
}

func clickUpload(w http.ResponseWriter, r *http.Request) {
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
	bytesFromFileXML, errorReadAllFromFileXML := io.ReadAll(fileXML)
	if errorReadAllFromFileXML != nil {
		log.Printf("Error: %v", errorReadAllFromFileXML)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	notHasSuffixXML := !(strings.HasSuffix(handlerFormFileXML.Filename, ".xml"))
	if notHasSuffixXML {
		log.Printf("Error: XML (Filename: %s, Size: %d (KB), Bytes: %s)", handlerFormFileXML.Filename, handlerFormFileXML.Size, string(bytesFromFileXML))
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	filePNG, handlerFormFilePNG, errorFormFilePNG := r.FormFile("file_png")
	if errorFormFilePNG != nil {
		log.Printf("Error: %v", errorFormFilePNG)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	defer filePNG.Close()
	bytesFromFilePNG, errorReadAllFromFilePNG := io.ReadAll(filePNG)
	if errorReadAllFromFilePNG != nil {
		log.Printf("Error: %v", errorReadAllFromFilePNG)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	notHasSuffixPNG := !(strings.HasSuffix(handlerFormFilePNG.Filename, ".png"))
	if notHasSuffixPNG {
		log.Printf("Error: PNG (Filename: %s, Size: %d (KB), Bytes: %v)", handlerFormFilePNG.Filename, handlerFormFilePNG.Size, bytesFromFilePNG)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	log.Printf("Success: XML (Filename: %s, Size: %d (KB), Bytes: %v), PNG (Filename: %s, Size: %d (KB), Bytes: %v)",
		handlerFormFileXML.Filename,
		handlerFormFileXML.Size,
		string(bytesFromFileXML),
		handlerFormFilePNG.Filename,
		handlerFormFilePNG.Size,
		bytesFromFilePNG,
	)
	http.Redirect(w, r, "/", http.StatusFound)
}

func main() {
	http.HandleFunc("/", page)
	http.HandleFunc("/click_upload", clickUpload)
	http.ListenAndServe(":8080", nil)
}
