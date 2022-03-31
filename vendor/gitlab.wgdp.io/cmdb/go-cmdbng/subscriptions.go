package cmdbng

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"os"

	graphql "gitlab.wgdp.io/cmdb/go-graphql-client"
)

const (
	// Defaults

	defaultSubscriptionTimeout      time.Duration = 10 * time.Second
	defaultSubscriptionRetryTimeout time.Duration = 10 * time.Second

	// Envs
	SubscriptionsRetryTimeoutEnv string = "CMDBNG_SUBSCRIPTIONS_RETRY_TIMEOUT"
	SubscriptionsTimeoutEnv      string = "CMDBNG_SUBSCRIPTIONS_TIMEOUT"
)

// Subscriptions error handling. It's trying to reconnect if the `MSIS9615` error received
func (c *Client) onErrorHandler(sc *graphql.SubscriptionClient, err error) error {
	if err == nil {
		return nil
	}

	subscriptionLogger(err)
	if !c.conn.reconnectOnFailure {
		sc.Close()
		return err
	}

	// reconnect
	c.reconChan <- true

	sc.Close()

	subscription, err := c.subscribe(c.subscription, c.subscription.req, c.subscription.vars)
	if err != nil {
		subscriptionLogger(err)
		return err
	}

	c.subscription.sc = subscription.sc
	c.subscription.ID = subscription.ID

	return nil
}

// Log subscription is connected
func onConnectedHandler() {
	logit(infoMsg, "Subscription: connected")
}

// Log subscription is disconnected
func onDisconnectedHandler() {
	logit(warnMsg, "Subscription: disconnected")
}

// Implements a subscription
type subscription struct {
	// Stream is a channel for the WS events
	Stream chan []byte
	// ID is a current subscription ID
	ID string

	req  interface{}
	vars map[string]interface{}
	sc   *graphql.SubscriptionClient
}

// Initializes a new subscription
func newSubscription(sc *graphql.SubscriptionClient, ch chan []byte,
	req interface{}, vars map[string]interface{}) *subscription {
	return &subscription{
		Stream: ch,

		req:  req,
		vars: vars,

		sc: sc,
	}
}

// unsubscribe from the current subscribtion and keeps the client up
func (s *subscription) unsubscribe() error {
	return s.sc.Unsubscribe(s.ID)
}

// unsubscribe from the current subscription and turn client down
func (s *subscription) Close() error {
	s.sc.Unsubscribe(s.ID)
	err := s.sc.Close()

	// Cleanup
	s = nil

	return err
}

// Subscribe subscribes to the Hasura events with a
// graphql query struct `req` and a query variables `vars`.
// It tries to reconnect on errors with a
func (c *Client) Subscribe(req interface{}, vars map[string]interface{}) *subscription {
	sub, err := c.subscribe(nil, req, vars)
	for err != nil || sub == nil {
		subscriptionLogger("Error: (c *Client) Subscribe", err)

		// Reconnect
		c.reconChan <- true
		time.Sleep(time.Duration(subscriptionRetryTimeout()) * time.Second)

		sub, err = c.subscribe(sub, req, vars)
		if sub == nil && err == nil {
			err = errors.New("nil subscription client")
		}
	}

	go func(sub *subscription) {
		subscriptionLogger("Running a new subscription", sub.ID)

		var closed bool
		for {
			// Stop goroutine
			if sub == nil {
				break
			}

			// Long running
			if err := sub.sc.Run(); err != nil {
				subscriptionLogger("Error: ", err)
			}
			closed = false

			// Reconnect
			c.reconChan <- true
			time.Sleep(time.Duration(subscriptionRetryTimeout()) * time.Second)

			if !closed {
				sub.sc.Close()
				closed = true
			}

			for {
				s, err := c.subscribe(sub, req, vars)
				if err != nil {
					subscriptionLogger("Error:", err)
					subscriptionLogger("Warn: Wait", subscriptionRetryTimeout(), "seconds")

					c.reconChan <- true

					time.Sleep(time.Duration(subscriptionRetryTimeout()) * time.Second)
					continue
				}

				if s != nil {
					sub.sc = s.sc
					sub.ID = s.ID
					sub.req = s.req
					sub.vars = s.vars
					break
				}
			}
		}
	}(sub)

	return sub
}

func (c *Client) subscribe(sub *subscription,
	req interface{}, vars map[string]interface{}) (*subscription, error) {

	sc := c.newSubscriptionClient()
	if sc == nil {
		return nil, errors.New("Cant initialize a subscription client")
	}

	var ch chan []byte
	if sub != nil {
		subscriptionLogger(fmt.Sprintf("Trying to reconnect subscribe %s", sub.ID))
		ch = sub.Stream
	} else {
		ch = make(chan []byte)
	}
	subscription := newSubscription(sc, ch, req, vars)

	id, err := sc.Subscribe(req, vars,
		func(data *json.RawMessage, err error) error {
			if err != nil {
				subscriptionLogger("Error:", err)
				return err
			}

			if data != nil {
				subscription.Stream <- *data
			}

			return nil
		})

	subscription.ID = id
	c.subscription = subscription

	return subscription, err
}

// Initializes a new subscription client
func (c *Client) newSubscriptionClient() *graphql.SubscriptionClient {
	sc := graphql.NewSubscriptionClient(c.conn.Address)
	if sc == nil {
		return nil
	}

	// Register handlers
	sc.OnConnected(onConnectedHandler)
	sc.OnDisconnected(onDisconnectedHandler)
	sc.OnError(c.onErrorHandler)

	// Use custom HTTP client
	sc.WithHTTPClient(c.conn.HTTPClient)

	setSubscriptionTimeouts(sc)

	if enableSubscriptionLogging {
		sc.WithoutLogTypes(graphql.GQL_CONNECTION_KEEP_ALIVE)
		sc.WithLog(subscriptionLogger)
	}

	return sc
}

// Adds the token to the request headers
func (c *Client) setSubscriptionParams(sc *graphql.SubscriptionClient) {
	sc.WithConnectionParams(map[string]interface{}{
		"headers": map[string]string{
			"authorization": fmt.Sprintf("Bearer %s", c.GetToken().AccessToken),
		},
	})
}

// Sets the subscriptin timeouts
func setSubscriptionTimeouts(sc *graphql.SubscriptionClient) *graphql.SubscriptionClient {
	setSubscriptionTimeout(sc)
	setRetryTimeout(sc)

	return sc
}

func subscriptionTimeout() int64 {
	timeout := os.Getenv(SubscriptionsTimeoutEnv)
	if timeout != "" {
		t, err := strconv.Atoi(timeout)
		if err != nil {
			return int64(defaultSubscriptionTimeout)
		}
		return int64(t)
	}

	return int64(defaultSubscriptionTimeout)
}

func subscriptionRetryTimeout() int64 {
	timeout := os.Getenv(SubscriptionsRetryTimeoutEnv)
	if timeout != "" {
		t, err := strconv.Atoi(timeout)
		if err != nil {
			return int64(defaultSubscriptionTimeout)
		}
		return int64(t)
	}

	return int64(defaultSubscriptionTimeout)
}

func setSubscriptionTimeout(sc *graphql.SubscriptionClient) *graphql.SubscriptionClient {
	sc.WithTimeout(time.Duration(subscriptionTimeout()))

	return sc
}

func setRetryTimeout(sc *graphql.SubscriptionClient) *graphql.SubscriptionClient {
	sc.WithTimeout(time.Duration(subscriptionRetryTimeout()))

	return sc
}
