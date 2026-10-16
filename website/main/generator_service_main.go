package main

import (
	"fmt"
	gservices "general/services"
	"log"
	"os"
	"time"
	"website/services"
)

func mainInitToGeneratorServiceFromJWTSecretKey(nameGeneratorService string, jWTSecretKey string) error {
	switch nameGeneratorService {
	case "jwt":
		return services.InitToJWTGeneratorServiceFromSecretKey(jWTSecretKey)
	case "uuid":
		return nil
	case "random":
		return nil
	default:
		panic(fmt.Sprintf("NOT FOUND GENERATOR SERVICE: %s", nameGeneratorService))
	}
}

func mainDisposeToGeneratorService(nameGeneratorService string) error {
	switch nameGeneratorService {
	case "jwt":
		return services.DisposeToJWTGeneratorService()
	case "uuid":
		return nil
	case "random":
		return nil
	default:
		panic(fmt.Sprintf("NOT FOUND GENERATOR SERVICE: %s", nameGeneratorService))
	}
}

func mainInstanceGeneratorService(nameGeneratorService string) (gservices.IGeneratorService, error) {
	switch nameGeneratorService {
	case "jwt":
		return services.InstanceJWTGeneratorService()
	case "uuid":
		return services.InstanceUUIDGeneratorService(), nil
	case "random":
		return services.InstanceRandomGeneratorService(), nil
	default:
		panic(fmt.Sprintf("NOT FOUND GENERATOR SERVICE: %s", nameGeneratorService))
	}
}

func mainGeneratorServiceFuncGenerateAndCheck(iGS gservices.IGeneratorService, data map[string]any) {
	mGenerate, errorGenerate := iGS.Generate("mainGeneratorServiceFuncGenerateAndCheck", data)
	if errorGenerate != nil {
		log.Printf("Error: %v", errorGenerate)
		return
	}
	log.Printf("Success: %v", mGenerate)
	mCheck, errorCheck := iGS.Check("mainGeneratorServiceFuncGenerateAndCheck", mGenerate)
	if errorCheck != nil {
		log.Printf("Error: %v", errorCheck)
		return
	}
	log.Printf("Success: %v", mCheck)
}

func main() {
	if len(os.Args) < 2 {
		log.Println("Need: GENERATOR_SERVICE, JWT_SECRET_KEY")
		return
	}
	nameGeneratorService := os.Args[1]
	jWTSecretKey := os.Args[2]
	error := mainInitToGeneratorServiceFromJWTSecretKey(nameGeneratorService, jWTSecretKey)
	if error != nil {
		log.Printf("Error: %v", error)
		return
	}
	mIGS, secondError := mainInstanceGeneratorService(nameGeneratorService)
	if secondError != nil {
		log.Printf("Error: %v", secondError)
		return
	}
	mainGeneratorServiceFuncGenerateAndCheck(
		mIGS,
		map[string]any{
			"jwt": map[string]any{
				"user_id": "eff9f1e2-010b-47e7-9338-ea6e5f05f3af",
				"ip":      "35.32.45.12",
				"iat":     time.Now().Unix(),
				"exp":     time.Now().Add(time.Hour * 2).Unix(),
			},
			"uuid": map[string]any{
				"version": "4",
			},
			"random": map[string]any{
				"pattern": "^[a-zA-Z0-9]{10}$",
			},
		},
	)
	thirdError := mainDisposeToGeneratorService(nameGeneratorService)
	if thirdError != nil {
		log.Printf("Error: %v", thirdError)
		return
	}
}
