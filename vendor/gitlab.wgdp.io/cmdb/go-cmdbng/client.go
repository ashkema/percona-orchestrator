package cmdbng

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"time"

	rawGraphql "github.com/machinebox/graphql"
	graphql "gitlab.wgdp.io/cmdb/go-graphql-client"
	"golang.org/x/oauth2"
)

const (
	// The default graphql API endpoint. CMDBNG staging instance
	DefaultGraphqlEndpoint string = "https://cmdbng.wgtest.net/v1/graphql"

	// Enable the reconnection on failure
	EnableReconnection bool = true

	// The default reconnection tries count
	DefaultReconnectionCount int = 10

	// Disable reconnection tries limit
	DisableReconnectionLimit int = 0

	// Default reconnection wait time
	DefaultReconnectionWaitTime time.Duration = time.Second * 2
)

// client repsents a base graphql client
type Client struct {
	ctx          context.Context
	creds        *credentials
	conn         *conn
	oauth2Conf   *oauth2.Config
	subscription *subscription
	reconChan    chan bool
}

// NewClient initializes a new Client with credentials
// from the environment variables CMDBNG_USERNAME and CMDBNG_PASSWORD
func NewClient(ctx context.Context) *Client {
	client := &Client{
		creds:     getCredsFromEnv(),
		conn:      defaultConn(),
		ctx:       ctx,
		reconChan: make(chan bool),
	}
	go client.reconnectWait()

	return client
}

// Retrivie a token from the SSO and make
// a oauth2 client to the CMDBNG
func (c *Client) Connect() error {
	err := c.oauth2Config()
	if err != nil {
		logit(errorMsg, err)
		return err
	}

	logit(infoMsg, "Connected")
	return nil
}

// AddHeader adds a header to the graphl request
func (c *Client) AddHeader(header, value string) *Client {
	c.conn.Headers.Add(header, value)
	return c
}

// DelHeader deletes a header from the graphql request
func (c *Client) DelHeader(header string) *Client {
	c.conn.Headers.Del(header)
	return c
}

// SetAddress sets a graphql endpoint address
func (c *Client) SetAddress(addr string) *Client {
	c.conn.Address = addr
	return c
}

// SetUsername sets a user domain name
func (c *Client) SetUsername(username string) *Client {
	c.creds.Username = username
	return c
}

// SetPassword sets a user domain password
func (c *Client) SetPassword(password string) *Client {
	c.creds.Password = password
	return c
}

// SetClientID sets a OAuth2 client id
func (c *Client) SetClientID(id string) *Client {
	c.creds.ClientID = id
	return c
}

// SetResource sets a OAuth2 resource
func (c *Client) SetResource(resource string) *Client {
	c.creds.Resource = resource
	return c
}

// SetEndpoint sets a OAuth2 token endpoint URL
func (c *Client) SetEndpoint(endpoint string) *Client {
	c.conn.Endpoint = endpoint
	return c
}

// Reconncetion options

// Autoreconnect enables or disables autoreconnect if error received
func (c *Client) Autoreconnect(reconnect bool) {
	c.conn.reconnectOnFailure = reconnect
}

// SetReconnectWaitTime sets a reconnction wait time
func (c *Client) SetReconnectWaitTime(t time.Duration) {
	c.conn.reconnectionWaitTime = t
}

// SetReconnectTriesCount sets a reconnection retries count
// set it to 0 to disable counter
func (c *Client) SetReconnectTriesCount(count int) {
	c.conn.reconnectionTriesCount = count
}

// oauth2Config initializes a new OAuth2 config
func (c *Client) oauth2Config() error {
	logit(infoMsg, "Trying to get token over OAuth2")

	conf := &oauth2.Config{
		ClientID: c.creds.ClientID,
		Endpoint: oauth2.Endpoint{
			TokenURL:  c.conn.Endpoint,
			AuthStyle: oauth2.AuthStyleInParams,
		},
	}
	c.conn.conf = conf

	if err := loadAuthInfo(*c); err != nil {
		return err
	}

	token, err := conf.Exchange(c.ctx, "",
		oauth2.SetAuthURLParam("resource", c.creds.Resource),
		oauth2.SetAuthURLParam("grant_type", "password"),
		oauth2.SetAuthURLParam("username", c.creds.Username),
		oauth2.SetAuthURLParam("password", c.creds.Password),
	)
	if err != nil {
		return err
	}
	c.conn.token = token

	httpClient := conf.Client(c.ctx, token)
	c.conn.HTTPClient = httpClient

	client := graphql.NewClient(c.conn.address(), httpClient)
	c.conn.client = client
	c.conn.rawClient = rawGraphql.NewClient(c.conn.address(), rawGraphql.WithHTTPClient(httpClient))
	return nil
}

// GetConfig returns a current OAuth2 Config
func (c *Client) GetConfig() *oauth2.Config {
	return c.conn.conf
}

// GetToken returns a current OAuth2 Token
func (c *Client) GetToken() *oauth2.Token {
	return c.conn.token
}

// conn represents a cmdbng connection
type conn struct {
	// A HTTP headers that will be passed
	// to the graphql server
	Headers http.Header
	// CMDBng graphql API endpoint, http://localhost:8080/v1/graphql
	Address string
	// URL parsed graphql API endpoint address
	URL *url.URL
	// CMDBng initialized graphql client (shurcool)
	client *graphql.Client
	// CMDBng initialized raw graphql client (machinebox)
	rawClient *rawGraphql.Client

	// HTTP client
	HTTPClient *http.Client

	// OAuth2 options

	// OAuth2 token endpoint
	Endpoint string
	// OAuth2 configuration
	conf *oauth2.Config
	// OAuth2 JWT token
	token *oauth2.Token

	// Reconnecting options

	// Autoreconnect if got an MSIS9615 error
	reconnectOnFailure     bool
	reconnectionTriesCount int
	reconnectionWaitTime   time.Duration
}

// defaultConn returns graphql connection config
// with the default options
func defaultConn() *conn {
	address := os.Getenv("CMDBNG_ENDPOINT")
	if address == "" {
		address = DefaultGraphqlEndpoint
	}

	tokenURL := os.Getenv("CMDBNG_OAUTH2_TOKEN_URL")
	if tokenURL == "" {
		tokenURL = DefaultSSOTokenURL
	}

	return &conn{
		Headers:  make(http.Header),
		Address:  address,
		Endpoint: tokenURL,

		reconnectOnFailure:     EnableReconnection,
		reconnectionTriesCount: DefaultReconnectionCount,
		reconnectionWaitTime:   DefaultReconnectionWaitTime,
	}
}

// address returns an graphql endpoint address.
// If connection address was not set, the default
// endpoint address will be returned
func (c *conn) address() string {
	if c.Address == "" {
		c.URL, _ = url.Parse(DefaultGraphqlEndpoint)
		return DefaultGraphqlEndpoint
	}

	u, err := url.Parse(c.Address)
	if err != nil {
		logit(errorMsg, err.Error())
		c.URL = nil
		return DefaultGraphqlEndpoint
	}

	c.URL = u
	return c.Address
}

// reconnectWait waits bool from the channel and reconnects if data from channel is received
func (c *Client) reconnectWait() {
	for {
		select {
		case <-c.reconChan:
			if err := c.reconnect(); err != nil {
				logit(errorMsg, err)
			}
		default:
			time.Sleep(time.Millisecond * 50)
		}
	}
}

// reconnect to the OAuth2 and get the new tokens
func (c *Client) reconnect() error {
	logit(warnMsg, "Trying to reconnect to the OAuth2")
	var counter int
	for {
		if err := c.Connect(); err != nil {
			counter++
			if c.conn.reconnectionTriesCount != DisableReconnectionLimit &&
				c.conn.reconnectionTriesCount == counter {
				return err
			}
			logitf(warnMsg, "Waiting %d times before reconnect", c.conn.reconnectionWaitTime)
			time.Sleep(c.conn.reconnectionWaitTime)
		} else {
			logit(infoMsg, "Success")
			break
		}
	}
	return nil
}
