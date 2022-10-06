package cmdbng

import (
	"encoding/json"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
	"os"
)

const (
	// The default OAuth2 client ID
	DefaultClientID string = "51fa9311-cedc-4d39-bcbc-52a850853d93"
	// The default OAuth2 resource
	DefaultResource string = "cmdbng.wgtest.net"
	// The Wargaming SSO OAuth2 token URL
	DefaultSSOTokenURL string = "https://sso.wargaming.net/adfs/oauth2/token"
	// Path to 'auth.json'
	DefaultAuthInfoPath string = "/auth.json"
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

type authInfo struct {
	AuthorizeURL string `json:"oauth2_authorize_url"`
	ClientID     string `json:"oauth2_client_id"`
	Resource     string `json:"oauth2_resource"`
	TokenURL     string `json:"oauth2_token_url"`
}

func loadAuthInfo(c Client) error {
	u, err := url.Parse(c.conn.Address)
	if err != nil {
		return err
	}
	u.Path = DefaultAuthInfoPath

	resp, err := http.Get(u.String())
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		return nil
	}

	data, err := ioutil.ReadAll(io.LimitReader(resp.Body, 1<<10))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var info authInfo
	if err = json.Unmarshal(data, &info); err != nil {
		// ignore error
		return nil
	}

	c.conn.conf.Endpoint.TokenURL = info.TokenURL
	c.creds.ClientID = info.ClientID
	c.creds.Resource = info.Resource

	return nil
}
