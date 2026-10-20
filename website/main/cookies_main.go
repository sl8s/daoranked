package main

import (
	"html/template"
	"log"
	"net/http"
	"time"
)

func getCookieValueFromName(name string, r *http.Request) string {
	cookie, errorCookie := r.Cookie(name)
	if errorCookie != nil {
		return errorCookie.Error()
	}
	return cookie.Value
}

func page(w http.ResponseWriter, r *http.Request) {
	templ, errorParseFiles := template.ParseFiles("./main/cookies_main.html")
	if errorParseFiles != nil {
		log.Printf("Error template: %v", errorParseFiles)
		return
	}
	templ.Execute(w, nil)
}

func clickStatusCookies(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		log.Printf("Method != http.MethodPost: %s", r.Method)
		return
	}
	log.Printf("\nCookies:\n- google_oauth_token = %s\n- google_oauth_refresh_token = %s\n- token = %s",
		getCookieValueFromName("google_oauth_token", r),
		getCookieValueFromName("google_oauth_refresh_token", r),
		getCookieValueFromName("token", r),
	)
	http.Redirect(w, r, "/", http.StatusFound)
}

func clickAddCookies(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		log.Printf("Method != http.MethodPost: %s", r.Method)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:  "google_oauth_token",
		Value: "YOUR_GOOGLE_OAUTH_TOKEN",
		Path:  "/",
		// Seconds
		MaxAge:   10,
		HttpOnly: true,
		Secure:   true,
	})
	http.SetCookie(w, &http.Cookie{
		Name:  "google_oauth_refresh_token",
		Value: "YOUR_GOOGLE_OAUTH_REFRESH_TOKEN",
		Path:  "/",
		// Seconds
		MaxAge:   30,
		HttpOnly: true,
		Secure:   true,
	})
	http.SetCookie(w, &http.Cookie{
		Name:  "token",
		Value: "YOUR_TOKEN",
		Path:  "/",
		// Seconds
		MaxAge:   30,
		HttpOnly: true,
		Secure:   true,
	})
	http.Redirect(w, r, "/", http.StatusFound)
}

func clickDeleteCookies(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		log.Printf("Method != http.MethodPost: %s", r.Method)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "google_oauth_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   true,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     "google_oauth_refresh_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   true,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   true,
	})
	http.Redirect(w, r, "/", http.StatusFound)
}

func main() {
	http.HandleFunc("/", page)
	http.HandleFunc("/click_status_cookies", clickStatusCookies)
	http.HandleFunc("/click_add_cookies", clickAddCookies)
	http.HandleFunc("/click_delete_cookies", clickDeleteCookies)
	http.ListenAndServe(":8080", nil)
}
