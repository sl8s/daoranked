package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"website/services"
)

// Success: 3
func main() {
	if len(os.Args) < 4 {
		log.Println("Need: APP_WRITE_TOKEN, APP_WRITE_URL, APP_WRITE_PROJECT_ID, APP_WRITE_BUCKET_ID")
		return
	}
	appWriteToken := os.Args[1]
	appWriteUrl := os.Args[2]
	appWriteProjectID := os.Args[3]
	appWriteBucketID := os.Args[4]
	errorITSFAWAPIM := services.InitToServiceForAppWriteAPIMain()
	if errorITSFAWAPIM != nil {
		log.Printf("Error: %v", errorITSFAWAPIM)
		return
	}
	instance, errorIS := services.InstanceService()
	if errorIS != nil {
		log.Printf("Error: %v", errorIS)
		services.DisposeToServiceForAppWriteAPIMain()
		return
	}
	mGetImage, errorGetImage := instance.GetImage(
		"main",
		"https://picsum.photos/200/300",
		map[string]string{},
		map[string]string{},
		map[string]string{},
	)
	if errorGetImage != nil {
		log.Printf("Error: %v", errorGetImage)
		services.DisposeToServiceForAppWriteAPIMain()
		return
	}
	log.Printf("Success: %v", mGetImage)
	fileformat := strings.Split(mGetImage["content_type"].(string), "/")[1]
	filename := fmt.Sprintf("302.%s", fileformat)
	mPost, errorPost := instance.PostFileAppWrite(
		"main",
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
		filename,
		mGetImage["bytes_file"].([]byte),
	)
	if errorPost != nil {
		log.Printf("Error: %v", errorPost)
		services.DisposeToServiceForAppWriteAPIMain()
		return
	}
	log.Printf("Success: %v", mPost)
	mDelete, errorDelete := instance.Delete(
		"main",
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
	if errorDelete != nil {
		log.Printf("Error: %v", errorDelete)
		services.DisposeToServiceForAppWriteAPIMain()
		return
	}
	log.Printf("Success: %v", mDelete)
	errorDTSFAWAPIM := services.DisposeToServiceForAppWriteAPIMain()
	if errorDTSFAWAPIM != nil {
		log.Println(errorDTSFAWAPIM)
		return
	}
}
