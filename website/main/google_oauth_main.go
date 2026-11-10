package main

import (
	"fmt"
	"github.com/sl8s/smv/packages/smvgo/v2"
	"html/template"
	"log"
	"net/http"
	"os"
	"time"
	"website/services"
)

var googleOAuthClientId string
var googleOAuthClientSecret string
var googleOAuthURLCallback string

type PageData struct {
	Link string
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
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	instance, errorIS := services.InstanceService()
	if errorIS != nil {
		log.Printf("Error: %v", errorIS)
		return
	}
	mGoogleOAuth, errorGoogleOAuth := instance.Post(
		"callbackGoogleOAuth",
		"https://oauth2.googleapis.com/token",
		map[string]string{},
		map[string]string{},
		map[string]string{},
		map[string]any{
			"code":          code,
			"client_id":     googleOAuthClientId,
			"client_secret": googleOAuthClientSecret,
			"redirect_uri":  googleOAuthURLCallback,
			"grant_type":    "authorization_code",
		},
	)
	if errorGoogleOAuth != nil {
		services.DisposeToServiceForGoogleOAuthMain()
		log.Printf("Error: %v", errorGoogleOAuth)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	log.Printf("Success: %v", mGoogleOAuth)
	mRefreshToken, errorRefreshToken := instance.Post(
		"callbackGoogleOAuth",
		"https://oauth2.googleapis.com/token",
		map[string]string{},
		map[string]string{},
		map[string]string{},
		map[string]any{
			"client_id":     googleOAuthClientId,
			"client_secret": googleOAuthClientSecret,
			"refresh_token": mGoogleOAuth["refresh_token"],
			"grant_type":    "refresh_token",
		},
	)
	if errorRefreshToken != nil {
		services.DisposeToServiceForGoogleOAuthMain()
		log.Printf("Error: %v", errorRefreshToken)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	log.Printf("Success: %v", mRefreshToken)
	mGoogleOAuthV1UserInfo, errorGoogleOAuthV1UserInfo := instance.Get(
		"callbackGoogleOAuth",
		"https://www.googleapis.com/oauth2/v1/userinfo",
		map[string]string{
			"Authorization": fmt.Sprintf("%s %s", mRefreshToken["token_type"], mRefreshToken["access_token"]),
		},
		map[string]string{},
		map[string]string{},
	)
	if errorGoogleOAuthV1UserInfo != nil {
		services.DisposeToServiceForGoogleOAuthMain()
		log.Printf("Error: %v", errorGoogleOAuthV1UserInfo)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	log.Printf("Success: %v", mGoogleOAuthV1UserInfo)
	mRevokeToken, errorRevokeToken := instance.Post(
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
		services.DisposeToServiceForGoogleOAuthMain()
		log.Printf("Error: %v", errorRevokeToken)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	log.Printf("Success: %v", mRevokeToken)
	time.Sleep(5 * time.Second)
	secondMGoogleOAuthV1UserInfo, secondErrorGoogleOAuthV1UserInfo := instance.Get(
		"callbackGoogleOAuth",
		"https://www.googleapis.com/oauth2/v1/userinfo",
		map[string]string{
			"Authorization": fmt.Sprintf("%s %s", mRefreshToken["token_type"], mRefreshToken["access_token"]),
		},
		map[string]string{},
		map[string]string{},
	)
	if secondErrorGoogleOAuthV1UserInfo == nil {
		services.DisposeToServiceForGoogleOAuthMain()
		log.Printf("Error: %v", secondMGoogleOAuthV1UserInfo)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	ne, existsNE := secondErrorGoogleOAuthV1UserInfo.(smvgo.NetworkError)
	if !existsNE {
		services.DisposeToServiceForGoogleOAuthMain()
		log.Printf("Error: %v", secondErrorGoogleOAuthV1UserInfo)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	if ne.StatusCode() != 401 {
		services.DisposeToServiceForGoogleOAuthMain()
		log.Printf("Error: %v", ne)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	services.DisposeToServiceForGoogleOAuthMain()
	log.Printf("Success: %v", ne)
	http.Redirect(w, r, "/", http.StatusFound)
}

func init() {
	errorITSFGOAM := services.InitToServiceForGoogleOAuthMain()
	if errorITSFGOAM != nil {
		log.Printf("Error: %v", errorITSFGOAM)
		return
	}
}

// Success: 5
func main() {
	if len(os.Args) < 3 {
		log.Println("Need: GOOGLE_OAUTH_CLIENT_ID, GOOGLE_OAUTH_CLIENT_SECRET, GOOGLE_OAUTH_URL_CALLBACK")
		return
	}
	googleOAuthClientId = os.Args[1]
	googleOAuthClientSecret = os.Args[2]
	googleOAuthURLCallback = os.Args[3]
	http.HandleFunc("/", page)
	http.HandleFunc("/callback_google_oauth", callbackGoogleOAuth)
	http.ListenAndServe(":8080", nil)
}
