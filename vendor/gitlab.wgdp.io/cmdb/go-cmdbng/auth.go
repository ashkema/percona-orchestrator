package cmdbng

import "os"

const (
	// The default OAuth2 client ID
	DefaultClientID string = "51fa9311-cedc-4d39-bcbc-52a850853d93"
	// The default OAuth2 resource
	DefaultResource string = "cmdbng.wgtest.net"
	// The Wargaming SSO OAuth2 token URL
	DefaultSSOTokenURL string = "https://sso.wargaming.net/adfs/oauth2/token"
)

// credentials represents the CMDBng authorization
// credentials: username and password
type credentials struct {
	Username string // User domain login i.e v_pupkin@wargaming.net
	Password string // User domain password
	ClientID string // OAuth2 client UUID
	Resource string // OAuth2 client resource
}

// getCredsFromEnv returns a credentials received from
// the environment variables
func getCredsFromEnv() *credentials {
	creds := &credentials{
		Username: os.Getenv("CMDBNG_USERNAME"),
		Password: os.Getenv("CMDBNG_PASSWORD"),
	}

	clientID := os.Getenv("CMDBNG_CLIENT_ID")
	if clientID == "" {
		clientID = DefaultClientID
	}
	resource := os.Getenv("CMDBNG_RESOURCE")
	if resource == "" {
		resource = DefaultResource
	}

	creds.ClientID = clientID
	creds.Resource = resource

	return creds
}
