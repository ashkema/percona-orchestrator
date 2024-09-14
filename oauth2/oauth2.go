package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"

	"golang.org/x/oauth2"
)

var (
	// OAuth2 configuration values
	oauth2Config = &oauth2.Config{
		ClientID: "minio", // Replace with your client ID
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://o2-cap.wargaming.net/authorize/",
			TokenURL: "https://o2-cap.wargaming.net/token/",
		},
		RedirectURL: "https://stg-minio.srv.core.pw/oauth_callback",
		Scopes:      []string{"openid", "profile", "email"},
	}
)

func main() {
	http.HandleFunc("/", handleMain)
	http.HandleFunc("/oauth_callback", handleCallback)
	fmt.Println("Started running on https://stg-minio.srv.core.pw")
	log.Fatal(http.ListenAndServeTLS(":443", "public.crt", "private.key", nil))
}

// handleMain is the entry point for the application.
func handleMain(w http.ResponseWriter, r *http.Request) {
	// Redirect the user to the OAuth2 provider's authorization page
	url := oauth2Config.AuthCodeURL("state", oauth2.AccessTypeOffline)
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

// handleCallback handles the redirect from the OAuth2 provider after authentication.
func handleCallback(w http.ResponseWriter, r *http.Request) {
	// Retrieve the authorization code from the URL query parameters
	code := r.URL.Query().Get("code")

	// Exchange the authorization code for an access token
	token, err := oauth2Config.Exchange(context.Background(), code)
	if err != nil {
		log.Fatalf("Failed to exchange token: %s", err.Error())
	}

	// Use the access token to make authorized API requests
	client := oauth2Config.Client(context.Background(), token)

	// For example, fetch user info (you can adjust the URL based on your Identity Provider)
	resp, err := client.Get("https://o2-cap.wargaming.net/userinfo/")
	if err != nil {
		log.Fatalf("Failed to get user info: %s", err.Error())
	}

	defer resp.Body.Close()

	// Print out the response from the userinfo endpoint
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("Failed to read response body: %v", err)
	}

	// Unmarshal the JSON response
	var userInfo map[string]interface{}
	if err := json.Unmarshal(body, &userInfo); err != nil {
		log.Fatalf("Failed to unmarshal user info: %v", err)
	}

	// Print the user information
	fmt.Fprintf(w, "User Info: %v\n", userInfo)
}
