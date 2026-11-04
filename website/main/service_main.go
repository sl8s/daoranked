package main

import (
	"encoding/base64"
	"fmt"
	gservices "general/services"
	"io"
	"log"
	"os"
	"strings"
	"time"
	"website/services"
)

func mainServiceFuncGenerateFromPatternAndHasMatchedFromIdAndPattern(service gservices.IService, pattern string) {
	id, errorGenerateFromVersion := service.GenerateFromPattern(
		"mainServiceFuncGenerateFromPatternAndHasMatchedFromIdAndPattern",
		pattern,
	)
	if errorGenerateFromVersion != nil {
		log.Printf("Error: %v", errorGenerateFromVersion)
		return
	}
	log.Printf("Success: %s", id)
	hasMatched, errorHasMatchedFromIdAndPattern := service.HasMatchedFromIdAndPattern(
		"mainServiceFuncGenerateFromPatternAndHasMatchedFromIdAndPattern",
		id,
		pattern,
	)
	if errorHasMatchedFromIdAndPattern != nil {
		log.Printf("Error: %v", errorHasMatchedFromIdAndPattern)
		return
	}
	log.Printf("Success: %t", hasMatched)
}

func mainServiceFuncEncodeAndDecode(service gservices.IService, payload map[string]any) {
	token, errorEncode := service.Encode("mainServiceFuncEncodeAndDecode", payload)
	if errorEncode != nil {
		log.Printf("Error: %v", errorEncode)
		return
	}
	log.Printf("Success: %s", token)
	responsePayload, errorDecode := service.Decode("mainServiceFuncEncodeAndDecode", token)
	if errorDecode != nil {
		log.Printf("Error: %v", errorDecode)
		return
	}
	log.Printf("Success: %v", responsePayload)
}

func mainServiceFuncGetBytes(service gservices.IService, filename string) {
	bytes, errorGB := service.GetBytes("mainServiceFuncGetBytes", filename)
	if errorGB != nil {
		log.Printf("Error: %v", errorGB)
		return
	}
	log.Printf("Success: %v", bytes)
}

func mainServiceFuncGetBytesFromReader(service gservices.IService, reader io.Reader) {
	bytes, errorGBFR := service.GetBytesFromReader("mainServiceFuncGetBytesFromReader", reader)
	if errorGBFR != nil {
		log.Printf("Error: %v", errorGBFR)
		return
	}
	log.Printf("Success: %v", bytes)
}

func mainServiceFuncGenerateFromVersionAndCheckVersionFromStrUUID(service gservices.IService, version string) {
	uuid, errorGenerateFromVersion := service.GenerateFromVersion("mainServiceFuncGenerateFromVersionAndCheckVersionFromStrUUID", version)
	if errorGenerateFromVersion != nil {
		log.Printf("Error: %v", errorGenerateFromVersion)
		return
	}
	log.Printf("Success: %s", uuid)
	responseVersion, errorCheckVersionFromStrUUID := service.CheckVersionFromStrUUID("mainServiceFuncGenerateFromVersionAndCheckVersionFromStrUUID", uuid)
	if errorCheckVersionFromStrUUID != nil {
		log.Printf("Error: %v", errorCheckVersionFromStrUUID)
		return
	}
	log.Printf("Success: %s", responseVersion)
}

func mainServiceFuncAppendStringAndReadString(service gservices.IService, filename string, str string, secondStr string) {
	errorAS := service.AppendString("mainServiceFuncAppendStringAndReadString", fmt.Sprintf("test_file_%s", filename), str)
	if errorAS != nil {
		log.Printf("Error: %v", errorAS)
		return
	}
	secondErrorAS := service.AppendString("mainServiceFuncAppendStringAndReadString", fmt.Sprintf("test_file_%s", filename), secondStr)
	if secondErrorAS != nil {
		log.Printf("Error: %v", secondErrorAS)
		return
	}
	str, errorRS := service.ReadString("mainServiceFuncAppendStringAndReadString", fmt.Sprintf("test_file_%s", filename))
	if errorRS != nil {
		log.Printf("Error: %v", errorRS)
		return
	}
	log.Printf("Success: %s", str)
}

func mainServiceFuncWriteJSONAndReadJSON(service gservices.IService, filename string, m map[string]any, secodnM map[string]any) {
	errorWJ := service.WriteJSON("mainServiceFuncWriteJSONAndReadJSON", fmt.Sprintf("test_file_%s", filename), m)
	if errorWJ != nil {
		log.Printf("Error: %v", errorWJ)
		return
	}
	secondErrorWJ := service.WriteJSON("mainServiceFuncWriteJSONAndReadJSON", fmt.Sprintf("test_file_%s", filename), secodnM)
	if secondErrorWJ != nil {
		log.Printf("Error: %v", secondErrorWJ)
		return
	}
	json, errorRJ := service.ReadJSON("mainServiceFuncWriteJSONAndReadJSON", fmt.Sprintf("test_file_%s", filename))
	if errorRJ != nil {
		log.Printf("Error: %v", errorRJ)
		return
	}
	log.Printf("Success: %v", json)
}

func mainServiceFuncWriteJSONsAndReadJSONs(service gservices.IService, filename string, ms []map[string]any, secondMs []map[string]any) {
	errorWJs := service.WriteJSONs("mainServiceFuncWriteJSONsAndReadJSONs", fmt.Sprintf("test_file_%s", filename), ms)
	if errorWJs != nil {
		log.Printf("Error: %v", errorWJs)
		return
	}
	secondErrorWJs := service.WriteJSONs("mainServiceFuncWriteJSONsAndReadJSONs", fmt.Sprintf("test_file_%s", filename), secondMs)
	if secondErrorWJs != nil {
		log.Printf("Error: %v", secondErrorWJs)
		return
	}
	jsons, errorRJs := service.ReadJSONs("mainServiceFuncWriteJSONsAndReadJSONs", fmt.Sprintf("test_file_%s", filename))
	if errorRJs != nil {
		log.Printf("Error: %v", errorRJs)
		return
	}
	log.Printf("Success: %v", jsons)
}

func mainServiceFuncReadJSONs(service gservices.IService, filename string) {
	jsons, errorRJs := service.ReadJSONs("mainServiceFuncReadJSONs", filename)
	if errorRJs != nil {
		log.Printf("Error: %v", errorRJs)
		return
	}
	log.Printf("Success: %v", jsons)
}

func mainServiceFuncReadXML(service gservices.IService, filename string) {
	xml, errorRX := service.ReadXML("mainServiceFuncReadXML", filename)
	if errorRX != nil {
		log.Printf("Error: %v", errorRX)
		return
	}
	log.Printf("Success: %v", xml)
}

func mainServiceFuncReadXMLFromReader(service gservices.IService, reader io.Reader) {
	xml, errorRXFR := service.ReadXMLFromReader("mainServiceFuncReadXMLFromReader", reader)
	if errorRXFR != nil {
		log.Printf("Error: %v", errorRXFR)
		return
	}
	log.Printf("Success: %v", xml)
}

func mainServiceFuncExec(service gservices.IService, query string, args []any) {
	errorExec := service.Exec("mainServiceFuncExec", query, args)
	if errorExec != nil {
		log.Printf("Error: %v", errorExec)
		return
	}
	log.Printf("Success: nil")
}

func mainServiceFuncExecAndRow(service gservices.IService, query string, args []any, secondQuery string, secondArgs []any) {
	errorExec := service.Exec("mainServiceFuncExecAndRow", query, args)
	if errorExec != nil {
		log.Printf("Error: %v", errorExec)
		return
	}
	log.Printf("Success: nil")
	m, errorRow := service.Row("mainServiceFuncExecAndRow", secondQuery, secondArgs)
	if errorRow != nil {
		log.Printf("Error: %v", errorRow)
		return
	}
	log.Printf("Success: %v", m)
}

func mainServiceFuncExecsAndRows(service gservices.IService, query string, argss [][]any, secondQuery string, args []any) {
	errorExecs := service.Execs("mainServiceFuncExecsAndRows", query, argss)
	if errorExecs != nil {
		log.Printf("Error: %v", errorExecs)
		return
	}
	log.Printf("Success: nil")
	ms, errorRows := service.Rows("mainServiceFuncExecsAndRows", secondQuery, args)
	if errorRows != nil {
		log.Printf("Error: %v", errorRows)
		return
	}
	log.Printf("Success: %v", ms)
}

func mainServiceFuncGet(service gservices.IService, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string) {
	mGet, errorGet := service.Get("mainServiceFuncGet", url, headers, pathParams, queryParams)
	if errorGet != nil {
		log.Printf("Error: %v", errorGet)
		return
	}
	log.Printf("Success: %v", mGet)
}

func mainServiceFuncGetImageAndPostFileAppWriteAndDelete(
	service gservices.IService,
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
	mGetImage, errorGetImage := service.GetImage("mainServiceFuncGetImageAndPostFileAppWriteAndDelete", url, headers, pathParams, queryParams)
	if errorGetImage != nil {
		log.Printf("Error: %v", errorGetImage)
		return
	}
	log.Printf("Success: %v", mGetImage)
	fileformat := strings.Split(mGetImage["content_type"].(string), "/")[1]
	filename := fmt.Sprintf("302.%s", fileformat)
	mPost, errorPost := service.PostFileAppWrite("mainServiceFuncGetImageAndPostFileAppWriteAndDelete", secondUrl, secondHeaders, secondPathParams, secondFormData, filename, mGetImage["bytes_file"].([]byte))
	if errorPost != nil {
		log.Printf("Error: %v", errorPost)
		return
	}
	log.Printf("Success: %v", mPost)
	mDelete, errorDelete := service.Delete("mainServiceFuncGetImageAndPostFileAppWriteAndDelete", thirdUrl, thirdHeaders, thirdPathParams, thirdQueryParams, thirdBody)
	if errorDelete != nil {
		log.Printf("Error: %v", errorDelete)
		return
	}
	log.Printf("Success: %v", mDelete)
}

func mainServiceFuncPostFileAppWriteAndDelete(service gservices.IService, url string, headers map[string]string, pathParams map[string]string, formData map[string]string, filename string, bytesFile []byte, secondUrl string, secondHeaders map[string]string, secondPathParams map[string]string, secondQueryParams map[string]string, secondBody map[string]any) {
	mPost, errorPost := service.PostFileAppWrite("mainServiceFuncPostFileAppWriteAndDelete", url, headers, pathParams, formData, filename, bytesFile)
	if errorPost != nil {
		log.Printf("Error: %v", errorPost)
		return
	}
	log.Printf("Success: %v", mPost)
	mDelete, errorDelete := service.Delete("mainServiceFuncPostFileAppWriteAndDelete", secondUrl, secondHeaders, secondPathParams, secondQueryParams, secondBody)
	if errorDelete != nil {
		log.Printf("Error: %v", errorDelete)
		return
	}
	log.Printf("Success: %v", mDelete)
}

func mainServiceFuncPost(service gservices.IService, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string, body map[string]any) {
	mPost, errorPost := service.Post("mainServiceFuncPost", url, headers, pathParams, queryParams, body)
	if errorPost != nil {
		log.Printf("Error: %v", errorPost)
		return
	}
	log.Printf("Success: %v", mPost)
}

// Success: 25
func main() {
	if len(os.Args) < 8 {
		log.Println("Need: JWT_SECRET_KEY, DB_URL, DB_POOL, APP_WRITE_TOKEN, APP_WRITE_URL, APP_WRITE_PROJECT_ID, APP_WRITE_BUCKET_ID, COHERE_API_KEY")
		return
	}
	jWTSecretKey := os.Args[1]
	dBURL := os.Args[2]
	dBPool := os.Args[3]
	appWriteToken := os.Args[4]
	appWriteUrl := os.Args[5]
	appWriteProjectID := os.Args[6]
	appWriteBucketID := os.Args[7]
	cohereAPIKey := os.Args[8]
	errorITS := services.InitToService(
		jWTSecretKey,
		"pgx",
		dBURL,
		dBPool,
	)
	if errorITS != nil {
		log.Printf("Error: %v", errorITS)
		return
	}
	instance, errorIS := services.InstanceService()
	if errorIS != nil {
		log.Printf("Error: %v", errorIS)
		return
	}
	mainServiceFuncGenerateFromPatternAndHasMatchedFromIdAndPattern(
		instance,
		"^[a-zA-Z0-9]{10}$",
	)
	mainServiceFuncEncodeAndDecode(
		instance,
		map[string]any{
			"user_id":         "eff9f1e2-010b-47e7-9338-ea6e5f05f3af",
			"user_created_at": time.Now().UTC(),
			"user_name":       "sl8s",
			"user_type_oauth": "google",
			"ip_ip":           "35.32.45.12",
			"iat":             time.Now().Unix(),
			"exp":             time.Now().Add(time.Hour * 2).Unix(),
		},
	)
	mainServiceFuncGetBytes(instance, "./assets/disk_descriptor.xml")
	mockReader := strings.NewReader("<?xml version=\"1.0\" encoding=\"UTF-8\" ?><Config Status=\"ok\"><Version>1.0</Version></Config>")
	mainServiceFuncGetBytesFromReader(instance, mockReader)
	mainServiceFuncAppendStringAndReadString(instance, "1.log", "test", "test2")
	mainServiceFuncWriteJSONAndReadJSON(
		instance,
		"2.json",
		map[string]any{"cat": "meow", "number": 1212},
		map[string]any{"catq": map[string]any{"meow": "deutch"}, "qwqwnumber": 1212},
	)
	mainServiceFuncWriteJSONsAndReadJSONs(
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
	mainServiceFuncReadJSONs(instance, "./assets/qw.json")
	mainServiceFuncReadXML(instance, "./assets/disk_descriptor.xml")
	mockReaderSecond := strings.NewReader("<?xml version=\"1.0\" encoding=\"UTF-8\" ?><Config Status=\"ok\"><Version>1.0</Version></Config>")
	mainServiceFuncReadXMLFromReader(instance, mockReaderSecond)
	mainServiceFuncGenerateFromVersionAndCheckVersionFromStrUUID(instance, "4")
	mainServiceFuncExecAndRow(
		instance,
		"INSERT INTO tests (id, created_at, name) VALUES ($1, $2, $3)",
		[]any{"test_id_52", time.Now().UTC(), "test_name_52"},
		"SELECT * FROM tests WHERE id=$1",
		[]any{"test_id_52"},
	)
	mainServiceFuncExecsAndRows(
		instance,
		"INSERT INTO tests (id, created_at, name) VALUES ($1, $2, $3)",
		[][]any{
			[]any{"test_id_32", time.Now().UTC(), "test_name_32"},
			[]any{"test_id_12", time.Now().UTC(), "test_name_12"},
		},
		"SELECT * FROM tests",
		[]any{},
	)
	mainServiceFuncExec(
		instance,
		"DELETE FROM tests",
		[]any{},
	)
	mainServiceFuncGet(
		instance,
		"https://jsonip.com",
		map[string]string{
			"Content-Type": "application/json",
		},
		map[string]string{},
		map[string]string{},
	)
	mainServiceFuncGetImageAndPostFileAppWriteAndDelete(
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
	bytesFile, _ := os.ReadFile("./assets/q_portrait.png")
	mainServiceFuncPostFileAppWriteAndDelete(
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
	encodePng := base64.StdEncoding.EncodeToString(bytesFile)
	mainServiceFuncPost(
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
	errorDTS := services.DisposeToService()
	if errorDTS != nil {
		log.Println(errorDTS)
		return
	}
}
