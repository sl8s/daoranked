package main

import (
	"fmt"
	gservices "general/services"
	"github.com/sl8s/smv/packages/smvgo/v2"
	"html/template"
	"log"
	"net/http"
	"os"
	"time"
	"website/services"
)

var nameRESTAPIService string
var googleOAuthClientId string
var googleOAuthClientSecret string
var googleOAuthURLCallback string

type PageData struct {
	Link string
}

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

func page(w http.ResponseWriter, r *http.Request) {
	templ, errorParseFiles := template.ParseFiles("./main/google_oauth_main.html")
	if errorParseFiles != nil {
		log.Printf("Error template: %v", errorParseFiles)
		return
	}
	data := PageData{
		Link: fmt.Sprintf(
			"https://accounts.google.com/o/oauth2/v2/auth?"+
				"client_id=%s&"+
				"redirect_uri=%s&"+
				"response_type=code&"+
				"scope=openid profile email&"+
				"access_type=offline&"+
				"prompt=consent",
			googleOAuthClientId,
			googleOAuthURLCallback),
	}
	templ.Execute(w, data)
}

func callbackGoogleOAuth(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		log.Printf("Missing authorization code: %s", code)
		return
	}
	rESTAPIService := mainInstanceRESTAPIService(nameRESTAPIService)
	mGoogleOAuth, errorGoogleOAuth := rESTAPIService.Post(
		"callbackGoogleOAuth",
		"https://oauth2.googleapis.com/token",
		map[string]string{},
		map[string]string{},
		map[string]string{},
		map[string]any{
			"body_json": map[string]any{
				"code":          code,
				"client_id":     googleOAuthClientId,
				"client_secret": googleOAuthClientSecret,
				"redirect_uri":  googleOAuthURLCallback,
				"grant_type":    "authorization_code",
			},
		},
	)
	if errorGoogleOAuth != nil {
		mainDisposeToRESTAPIService(nameRESTAPIService)
		log.Printf("Error: %v", errorGoogleOAuth)
		return
	}
	log.Printf("Success: %v", mGoogleOAuth)
	mRefreshToken, errorRefreshToken := rESTAPIService.Post(
		"callbackGoogleOAuth",
		"https://oauth2.googleapis.com/token",
		map[string]string{},
		map[string]string{},
		map[string]string{},
		map[string]any{
			"body_json": map[string]any{
				"client_id":     googleOAuthClientId,
				"client_secret": googleOAuthClientSecret,
				"refresh_token": mGoogleOAuth["refresh_token"],
				"grant_type":    "refresh_token",
			},
		},
	)
	if errorRefreshToken != nil {
		mainDisposeToRESTAPIService(nameRESTAPIService)
		log.Printf("Error: %v", errorRefreshToken)
		return
	}
	log.Printf("Success: %v", mRefreshToken)
	mGoogleOAuthV1UserInfo, errorGoogleOAuthV1UserInfo := rESTAPIService.Get(
		"callbackGoogleOAuth",
		"https://www.googleapis.com/oauth2/v1/userinfo",
		map[string]string{
			"Authorization": fmt.Sprintf("%s %s", mRefreshToken["token_type"], mRefreshToken["access_token"]),
		},
		map[string]string{},
		map[string]string{},
	)
	if errorGoogleOAuthV1UserInfo != nil {
		mainDisposeToRESTAPIService(nameRESTAPIService)
		log.Printf("Error: %v", errorGoogleOAuthV1UserInfo)
		return
	}
	log.Printf("Success: %v", mGoogleOAuthV1UserInfo)
	mRevokeToken, errorRevokeToken := rESTAPIService.Post(
		"callbackGoogleOAuth",
		"https://oauth2.googleapis.com/revoke",
		map[string]string{
			"Content-type": "application/x-www-form-urlencoded",
		},
		map[string]string{},
		map[string]string{
			"token": mGoogleOAuth["refresh_token"].(string),
		},
		map[string]any{},
	)
	if errorRevokeToken != nil {
		mainDisposeToRESTAPIService(nameRESTAPIService)
		log.Printf("Error: %v", errorRevokeToken)
		return
	}
	log.Printf("Success: %v", mRevokeToken)
	time.Sleep(5 * time.Second)
	secondMGoogleOAuthV1UserInfo, secondErrorGoogleOAuthV1UserInfo := rESTAPIService.Get(
		"callbackGoogleOAuth",
		"https://www.googleapis.com/oauth2/v1/userinfo",
		map[string]string{
			"Authorization": fmt.Sprintf("%s %s", mRefreshToken["token_type"], mRefreshToken["access_token"]),
		},
		map[string]string{},
		map[string]string{},
	)
	if secondErrorGoogleOAuthV1UserInfo == nil {
		mainDisposeToRESTAPIService(nameRESTAPIService)
		log.Printf("Error: %v", secondMGoogleOAuthV1UserInfo)
		return
	}
	ne, existsNE := secondErrorGoogleOAuthV1UserInfo.(smvgo.NetworkError)
	if !existsNE {
		mainDisposeToRESTAPIService(nameRESTAPIService)
		log.Printf("Error: %v", secondErrorGoogleOAuthV1UserInfo)
		return
	}
	if ne.StatusCode() != 401 {
		mainDisposeToRESTAPIService(nameRESTAPIService)
		log.Printf("Error: %v", ne)
		return
	}
	mainDisposeToRESTAPIService(nameRESTAPIService)
	log.Printf("Success: %v", ne)
	http.Redirect(w, r, "/", 200)
}

func main() {
	if len(os.Args) < 4 {
		log.Println("Need: REST_API_SERVICE, GOOGLE_OAUTH_CLIENT_ID, GOOGLE_OAUTH_CLIENT_SECRET, GOOGLE_OAUTH_URL_CALLBACK")
		return
	}
	nameRESTAPIService = os.Args[1]
	googleOAuthClientId = os.Args[2]
	googleOAuthClientSecret = os.Args[3]
	googleOAuthURLCallback = os.Args[4]
	http.HandleFunc("/", page)
	http.HandleFunc("/callback_google_oauth", callbackGoogleOAuth)
	http.ListenAndServe(":8080", nil)
}
