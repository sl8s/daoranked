package main

import (
	"fmt"
	"os"
	"windows_service/services"
)

// Get image URL:
// "%s/v1/storage/buckets/%s/files/%s/view?project=%s"- url, bucketID, characterID, projectID
func main() {
	if len(os.Args) < 4 {
		fmt.Println("Need: APP_WRITE_TOKEN, APP_WRITE_URL, APP_WRITE_PROJECT_ID, APP_WRITE_BUCKET_ID")
		return
	}
	token := os.Args[1]
	url := os.Args[2]
	projectID := os.Args[3]
	bucketID := os.Args[4]
	mainReqRESTAPIServiceFuncPostAndDelete(token, url, projectID, bucketID)
	services.CloseToReqRESTAPIService()
}

// Success and Third condition
func mainReqRESTAPIServiceFuncPostAndDelete(token string, url string, projectID string, bucketID string) {
	bytesFile, errorRF := os.ReadFile("./assets/BioWare/Dragon Age/Characters/q/q_portrait.png")
	if errorRF != nil {
		fmt.Println(errorRF)
		return
	}
	iRRESTAPIS := services.InstanceReqRESTAPIService()
	endpoint := fmt.Sprintf("%s/v1/storage/buckets/%s/files", url, bucketID)
	headers := map[string]string{
		"Accept":                     "application/json",
		"X-Appwrite-Project":         projectID,
		"X-Appwrite-Response-Format": "2.3.0",
		"Authorization":              fmt.Sprintf("Bearer %s", token),
	}
	body := map[string]any{
		"form_data_for_file": map[string]string{
			"fileId": "q",
		},
		"file_bytes_for_file": map[string]any{
			"filename":   "q_portrait.png",
			"bytes_file": bytesFile,
		},
	}
	mPost, errorPost := iRRESTAPIS.Post("ReqRESTAPIServiceMain", endpoint, headers, body)
	if errorPost != nil {
		fmt.Println(errorPost)
		return
	}
	fmt.Println(mPost)
	secondEndpoint := fmt.Sprintf("%s/v1/storage/buckets/%s/files/%s", url, bucketID, mPost["$id"])
	secondHeaders := map[string]string{
		"Content-Type":               "application/json",
		"Accept":                     "application/json",
		"X-Appwrite-Project":         projectID,
		"X-Appwrite-Response-Format": "2.3.0",
		"Authorization":              fmt.Sprintf("Bearer %s", token),
	}
	mDelete, errorDelete := iRRESTAPIS.Delete("ReqRESTAPIServiceMain", secondEndpoint, secondHeaders, map[string]any{})
	if errorDelete != nil {
		fmt.Println(errorDelete)
		return
	}
	fmt.Println(mDelete)
}
