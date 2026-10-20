package main

import (
	gservices "general/services"
	"log"
	"os"
	"time"
	"website/services"
)

func mainJWTServiceFuncEncodeAndDecode(iJWTS gservices.IJWTService, payload map[string]any) {
	token, errorEncode := iJWTS.Encode("mainJWTServiceFuncEncodeAndDecode", payload)
	if errorEncode != nil {
		log.Printf("Error: %v", errorEncode)
		return
	}
	log.Printf("Success: %s", token)
	responsePayload, errorDecode := iJWTS.Decode("mainJWTServiceFuncEncodeAndDecode", token)
	if errorDecode != nil {
		log.Printf("Error: %v", errorDecode)
		return
	}
	log.Printf("Success: %v", responsePayload)
}

func main() {
	if len(os.Args) < 1 {
		log.Println("Need: JWT_SECRET_KEY")
		return
	}
	jWTSecretKey := os.Args[1]
	errorInit := services.InitToJWTServiceFromSecretKey(jWTSecretKey)
	if errorInit != nil {
		log.Printf("Error: %v", errorInit)
		return
	}
	instance, errorInstance := services.InstanceJWTService()
	if errorInstance != nil {
		log.Printf("Error: %v", errorInstance)
		return
	}
	mainJWTServiceFuncEncodeAndDecode(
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
	errorDispose := services.DisposeToJWTService()
	if errorDispose != nil {
		log.Printf("Error: %v", errorDispose)
		return
	}
}
