package main

import (
	"encoding/base64"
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

func mainDisposeToRESTAPIService(nameRESTAPIService string) {
	switch nameRESTAPIService {
	case "req":
		services.DisposeToReqRESTAPIService()
	default:
		panic(fmt.Sprintf("NOT FOUND REST API SERVICE: %s", nameRESTAPIService))
	}
}

func mainRESTAPIServiceFuncPostAndDelete(rESTAPIS gservices.IRESTAPIService, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string, body map[string]any, secondUrl string, secondHeaders map[string]string, secondPathParams map[string]string, secondQueryParams map[string]string, secondBody map[string]any) {
	mPost, errorPost := rESTAPIS.Post("mainRESTAPIServiceFuncPostAndDelete", url, headers, pathParams, queryParams, body)
	if errorPost != nil {
		log.Printf("Error: %v", errorPost)
		return
	}
	log.Printf("Success: %v", mPost)
	mDelete, errorDelete := rESTAPIS.Delete("mainRESTAPIServiceFuncPostAndDelete", secondUrl, secondHeaders, secondPathParams, secondQueryParams, secondBody)
	if errorDelete != nil {
		log.Printf("Error: %v", errorDelete)
		return
	}
	log.Printf("Success: %v", mDelete)
}

func mainRESTAPIServiceFuncPost(rESTAPIS gservices.IRESTAPIService, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string, body map[string]any) {
	mPost, errorPost := rESTAPIS.Post("mainRESTAPIServiceFuncPost", url, headers, pathParams, queryParams, body)
	if errorPost != nil {
		log.Printf("Error: %v", errorPost)
		return
	}
	log.Printf("Success: %v", mPost)
}

func mainRESTAPIServiceFuncGet(rESTAPIS gservices.IRESTAPIService, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string) {
	mGet, errorGet := rESTAPIS.Get("mainRESTAPIServiceFuncGet", url, headers, pathParams, queryParams)
	if errorGet != nil {
		log.Printf("Error: %v", errorGet)
		return
	}
	log.Printf("Success: %v", mGet)
}

func main() {
	if len(os.Args) < 6 {
		log.Println("Need: REST_API_SERVICE, APP_WRITE_TOKEN, APP_WRITE_URL, APP_WRITE_PROJECT_ID, APP_WRITE_BUCKET_ID, COHERE_API_KEY")
		return
	}
	nameRESTAPIService := os.Args[1]
	appWriteToken := os.Args[2]
	appWriteUrl := os.Args[3]
	appWriteProjectID := os.Args[4]
	appWriteBucketID := os.Args[5]
	cohereAPIKey := os.Args[6]
	rESTAPIS := mainInstanceRESTAPIService(nameRESTAPIService)
	bytesFile, _ := os.ReadFile("./assets/q_portrait.png")
	encodePng := base64.StdEncoding.EncodeToString(bytesFile)
	mainRESTAPIServiceFuncPostAndDelete(
		rESTAPIS,
		"https://{appWriteUrl}/v1/storage/buckets/{appWriteBucketID}/files",
		map[string]string{
			"Accept":                     "application/json",
			"X-Appwrite-Project":         appWriteProjectID,
			"X-Appwrite-Response-Format": "2.3.0",
			"Authorization":              fmt.Sprintf("Bearer %s", appWriteToken),
		},
		map[string]string{
			"appWriteUrl":      appWriteUrl,
			"appWriteBucketID": appWriteBucketID,
		},
		map[string]string{},
		map[string]any{
			"form_data_for_file": map[string]string{
				"fileId": "q",
			},
			"file_bytes_for_file": map[string]any{
				"filename":   "q_portrait.png",
				"bytes_file": bytesFile,
			},
		},
		"https://{appWriteUrl}/v1/storage/buckets/{appWriteBucketID}/files/{filename}",
		map[string]string{
			"Content-Type":               "application/json",
			"Accept":                     "application/json",
			"X-Appwrite-Project":         appWriteProjectID,
			"X-Appwrite-Response-Format": "2.3.0",
			"Authorization":              fmt.Sprintf("Bearer %s", appWriteToken),
		},
		map[string]string{
			"appWriteUrl":      appWriteUrl,
			"appWriteBucketID": appWriteBucketID,
			"filename":         "q",
		},
		map[string]string{},
		map[string]any{},
	)
	mainRESTAPIServiceFuncPost(
		rESTAPIS,
		"https://api.cohere.com/v2/chat",
		map[string]string{
			"accept":        "application/json",
			"content-type":  "application/json",
			"Authorization": fmt.Sprintf("bearer %s", cohereAPIKey),
		},
		map[string]string{},
		map[string]string{},
		map[string]any{
			"body_json": map[string]any{
				"model": "command-a-vision-07-2025",
				"messages": []map[string]any{
					{
						"role": "user",
						"content": []map[string]any{
							{
								"type": "text",
								"text": "Is this image a portrait of a character from the game Dragon Age: Origins, and does it contain nothing pornographic? Provide an exact answer without capitalization or periods: 'true' or 'false'",
							},
							{
								"type": "image_url",
								"image_url": map[string]any{
									"url": fmt.Sprintf("data:image/png;base64,%s", encodePng),
								},
							},
						},
					},
				},
			},
		},
	)
	mainRESTAPIServiceFuncGet(
		rESTAPIS,
		"https://jsonip.com",
		map[string]string{
			"Content-Type": "application/json",
		},
		map[string]string{},
		map[string]string{},
	)
	mainDisposeToRESTAPIService(nameRESTAPIService)
}
