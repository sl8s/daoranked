package main

import (
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"website/services"
)

// Success: 1
func main() {
	if len(os.Args) < 1 {
		log.Println("Need: COHERE_API_KEY")
		return
	}
	cohereAPIKey := os.Args[1]
	errorITSFCAPIM := services.InitToServiceForCohereAPIMain()
	if errorITSFCAPIM != nil {
		log.Printf("Error: %v", errorITSFCAPIM)
		return
	}
	instance, errorIS := services.InstanceService()
	if errorIS != nil {
		log.Printf("Error: %v", errorIS)
		services.DisposeToServiceForCohereAPIMain()
		return
	}
	bytesFile, _ := os.ReadFile("./assets/q_portrait.png")
	encodePng := base64.StdEncoding.EncodeToString(bytesFile)
	mPost, errorPost := instance.Post(
		"main",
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
							"text": "Is this image a portrait of a character from the game Dragon Age: Origins, and does it contain nothing pornographic, and there are no words in the image ? Provide an exact answer without capitalization or periods: 'true' or 'false'",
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
	if errorPost != nil {
		log.Printf("Error: %v", errorPost)
		services.DisposeToServiceForCohereAPIMain()
		return
	}
	log.Printf("Success: %v", mPost)
	errorDTSCAPIM := services.DisposeToServiceForCohereAPIMain()
	if errorDTSCAPIM != nil {
		log.Println(errorDTSCAPIM)
		return
	}
}
