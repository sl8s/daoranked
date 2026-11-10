package main

import (
	"log"
	"os"
	"time"
	"website/services"
)

// Success: 2
func main() {
	if len(os.Args) < 1 {
		log.Println("Need: JWT_SECRET_KEY")
		return
	}
	jWTSecretKey := os.Args[1]
	errorITSFJWTM := services.InitToServiceForJWTMain(
		jWTSecretKey,
	)
	if errorITSFJWTM != nil {
		log.Printf("Error: %v", errorITSFJWTM)
		return
	}
	instance, errorIS := services.InstanceService()
	if errorIS != nil {
		log.Printf("Error: %v", errorIS)
		services.DisposeToServiceForJWTMain()
		return
	}
	token, errorEncode := instance.Encode(
		"main",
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
	if errorEncode != nil {
		log.Printf("Error: %v", errorEncode)
		services.DisposeToServiceForJWTMain()
		return
	}
	log.Printf("Success: %s", token)
	responsePayload, errorDecode := instance.Decode(
		"main",
		token,
	)
	if errorDecode != nil {
		log.Printf("Error: %v", errorDecode)
		services.DisposeToServiceForJWTMain()
		return
	}
	log.Printf("Success: %v", responsePayload)
	errorDTSFJWTM := services.DisposeToServiceForJWTMain()
	if errorDTSFJWTM != nil {
		log.Println(errorDTSFJWTM)
		return
	}
}
