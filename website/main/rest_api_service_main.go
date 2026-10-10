package main

import (
	"fmt"
	gservices "general/services"
	"log"
	"os"
	"website/services"
)

func mainInstanceRESTAPIService(nameRESTAPIService string) gservices.IRESTAPIService {
	switch nameRESTAPIService {
	case "req":
		return services.InstanceReqRESTAPIService()
	default:
		panic(fmt.Sprintf("NOT FOUND REST API SERVICE: %s", nameRESTAPIService))
	}
}

func mainCloseToRESTAPIService(nameRESTAPIService string) {
	switch nameRESTAPIService {
	case "req":
		services.CloseToReqRESTAPIService()
	default:
		panic(fmt.Sprintf("NOT FOUND REST API SERVICE: %s", nameRESTAPIService))
	}
}

func mainRESTAPIServiceFuncPostAndDelete(rESTAPIS gservices.IRESTAPIService, endpoint string, headers map[string]string, body map[string]any, secondEndpoint string, secondHeaders map[string]string, secondBody map[string]any) {
	mPost, errorPost := rESTAPIS.Post("mainRESTAPIServiceFuncPostAndDelete", endpoint, headers, body)
	if errorPost != nil {
		log.Printf("Error: %v", errorPost)
		return
	}
	log.Printf("Success: %v", mPost)
	mDelete, errorDelete := rESTAPIS.Delete("mainRESTAPIServiceFuncPostAndDelete", secondEndpoint, secondHeaders, secondBody)
	if errorDelete != nil {
		log.Printf("Error: %v", errorDelete)
		return
	}
	log.Printf("Success: %v", mDelete)
}

func main() {
	if len(os.Args) < 5 {
		log.Println("Need: REST_API_SERVICE, APP_WRITE_TOKEN, APP_WRITE_URL, APP_WRITE_PROJECT_ID, APP_WRITE_BUCKET_ID")
		return
	}
	nameRESTAPIService := os.Args[1]
	appWriteToken := os.Args[2]
	appWriteUrl := os.Args[3]
	appWriteProjectID := os.Args[4]
	appWriteBucketID := os.Args[5]
	rESTAPIS := mainInstanceRESTAPIService(nameRESTAPIService)
	bytesFile, _ := os.ReadFile("./assets/q_portrait.png")
	mainRESTAPIServiceFuncPostAndDelete(
		rESTAPIS,
		fmt.Sprintf("%s/v1/storage/buckets/%s/files", appWriteUrl, appWriteBucketID),
		map[string]string{
			"Accept":                     "application/json",
			"X-Appwrite-Project":         appWriteProjectID,
			"X-Appwrite-Response-Format": "2.3.0",
			"Authorization":              fmt.Sprintf("Bearer %s", appWriteToken),
		},
		map[string]any{
			"form_data_for_file": map[string]string{
				"fileId": "q",
			},
			"file_bytes_for_file": map[string]any{
				"filename":   "q_portrait.png",
				"bytes_file": bytesFile,
			},
		},
		fmt.Sprintf("%s/v1/storage/buckets/%s/files/%s", appWriteUrl, appWriteBucketID, "q"),
		map[string]string{
			"Content-Type":               "application/json",
			"Accept":                     "application/json",
			"X-Appwrite-Project":         appWriteProjectID,
			"X-Appwrite-Response-Format": "2.3.0",
			"Authorization":              fmt.Sprintf("Bearer %s", appWriteToken),
		},
		map[string]any{},
	)
	mainCloseToRESTAPIService(nameRESTAPIService)
}
