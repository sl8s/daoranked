package main

import (
	"encoding/base64"
	"fmt"
	gservices "general/services"
	"log"
	"os"
	"strings"
	"website/services"
)

func mainReqRESTAPIServiceFuncPostFileAppWriteAndDelete(iReqRESTAPIS gservices.IReqRESTAPIService, url string, headers map[string]string, pathParams map[string]string, formData map[string]string, filename string, bytesFile []byte, secondUrl string, secondHeaders map[string]string, secondPathParams map[string]string, secondQueryParams map[string]string, secondBody map[string]any) {
	mPost, errorPost := iReqRESTAPIS.PostFileAppWrite("mainReqRESTAPIServiceFuncPostFileAppWriteAndDelete", url, headers, pathParams, formData, filename, bytesFile)
	if errorPost != nil {
		log.Printf("Error: %v", errorPost)
		return
	}
	log.Printf("Success: %v", mPost)
	mDelete, errorDelete := iReqRESTAPIS.Delete("mainReqRESTAPIServiceFuncPostFileAppWriteAndDelete", secondUrl, secondHeaders, secondPathParams, secondQueryParams, secondBody)
	if errorDelete != nil {
		log.Printf("Error: %v", errorDelete)
		return
	}
	log.Printf("Success: %v", mDelete)
}

func mainReqRESTAPIServiceFuncPost(iReqRESTAPIS gservices.IReqRESTAPIService, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string, body map[string]any) {
	mPost, errorPost := iReqRESTAPIS.Post("mainReqRESTAPIServiceFuncPost", url, headers, pathParams, queryParams, body)
	if errorPost != nil {
		log.Printf("Error: %v", errorPost)
		return
	}
	log.Printf("Success: %v", mPost)
}

func mainReqRESTAPIServiceFuncGet(iReqRESTAPIS gservices.IReqRESTAPIService, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string) {
	mGet, errorGet := iReqRESTAPIS.Get("mainReqRESTAPIServiceFuncGet", url, headers, pathParams, queryParams)
	if errorGet != nil {
		log.Printf("Error: %v", errorGet)
		return
	}
	log.Printf("Success: %v", mGet)
}

func mainReqRESTAPIServiceFuncGetImageAndPostFileAppWriteAndDelete(
	iReqRESTAPIS gservices.IReqRESTAPIService,
	url string,
	headers map[string]string,
	pathParams map[string]string,
	queryParams map[string]string,
	secondUrl string,
	secondHeaders map[string]string,
	secondPathParams map[string]string,
	secondFormData map[string]string,
	thirdUrl string,
	thirdHeaders map[string]string,
	thirdPathParams map[string]string,
	thirdQueryParams map[string]string,
	thirdBody map[string]any) {
	mGetImage, errorGetImage := iReqRESTAPIS.GetImage("mainReqRESTAPIServiceFuncGetImageAndPostFileAppWriteAndDelete", url, headers, pathParams, queryParams)
	if errorGetImage != nil {
		log.Printf("Error: %v", errorGetImage)
		return
	}
	log.Printf("Success: %v", mGetImage)
	fileformat := strings.Split(mGetImage["content_type"].(string), "/")[1]
	filename := fmt.Sprintf("302.%s", fileformat)
	mPost, errorPost := iReqRESTAPIS.PostFileAppWrite("mainReqRESTAPIServiceFuncGetImageAndPostFileAppWriteAndDelete", secondUrl, secondHeaders, secondPathParams, secondFormData, filename, mGetImage["bytes_file"].([]byte))
	if errorPost != nil {
		log.Printf("Error: %v", errorPost)
		return
	}
	log.Printf("Success: %v", mPost)
	mDelete, errorDelete := iReqRESTAPIS.Delete("mainReqRESTAPIServiceFuncGetImageAndPostFileAppWriteAndDelete", thirdUrl, thirdHeaders, thirdPathParams, thirdQueryParams, thirdBody)
	if errorDelete != nil {
		log.Printf("Error: %v", errorDelete)
		return
	}
	log.Printf("Success: %v", mDelete)
}

func main() {
	if len(os.Args) < 5 {
		log.Println("Need: APP_WRITE_TOKEN, APP_WRITE_URL, APP_WRITE_PROJECT_ID, APP_WRITE_BUCKET_ID, COHERE_API_KEY")
		return
	}
	appWriteToken := os.Args[1]
	appWriteUrl := os.Args[2]
	appWriteProjectID := os.Args[3]
	appWriteBucketID := os.Args[4]
	cohereAPIKey := os.Args[5]
	instance := services.InstanceReqRESTAPIService()
	bytesFile, _ := os.ReadFile("./assets/q_portrait.png")
	encodePng := base64.StdEncoding.EncodeToString(bytesFile)
	mainReqRESTAPIServiceFuncPostFileAppWriteAndDelete(
		instance,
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
		map[string]string{
			"fileId": "q",
		},
		"q_portrait.png",
		bytesFile,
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
	mainReqRESTAPIServiceFuncPost(
		instance,
		"https://api.cohere.com/v2/chat",
		map[string]string{
			"accept":        "application/json",
			"content-type":  "application/json",
			"Authorization": fmt.Sprintf("bearer %s", cohereAPIKey),
		},
		map[string]string{},
		map[string]string{},
		map[string]any{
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
	)
	mainReqRESTAPIServiceFuncGet(
		instance,
		"https://jsonip.com",
		map[string]string{
			"Content-Type": "application/json",
		},
		map[string]string{},
		map[string]string{},
	)
	mainReqRESTAPIServiceFuncGetImageAndPostFileAppWriteAndDelete(
		instance,
		"https://picsum.photos/200/300",
		map[string]string{},
		map[string]string{},
		map[string]string{},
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
		map[string]string{
			"fileId": "302",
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
			"filename":         "302",
		},
		map[string]string{},
		map[string]any{},
	)
	services.DisposeToReqRESTAPIService()
}
