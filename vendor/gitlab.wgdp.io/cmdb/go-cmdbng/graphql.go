package cmdbng

import (
	rawGraphql "github.com/machinebox/graphql"
	"gitlab.wgdp.io/cmdb/go-graphql-client"
)

// RawRequest do a raw graphql request and stores result into dest variable
func (c *Client) RawRequest(req string, dest interface{}, vars map[string]interface{}) error {
	request := rawGraphql.NewRequest(req)

	// Set a user defined headers
	request.Header = c.conn.Headers

	// Add variables
	for k, v := range vars {
		request.Var(k, v)
	}

	err := c.conn.rawClient.Run(c.ctx, request, dest)
	if isRefreshTokenExpired(err) {
		if !c.conn.reconnectOnFailure {
			return err
		}
		if err := c.reconnect(); err != nil {
			return err
		}
		return c.conn.rawClient.Run(c.ctx, request, dest)
	}
	return err
}

// Request do a grapqhql request using a shurcool library
// see the upstream documentation at https://github.com/shurcooL/graphql#simple-query
func (c *Client) Request(query interface{}, vars map[string]interface{}) error {
	err := c.conn.client.Query(c.ctx, query, vars)
	if isRefreshTokenExpired(err) {
		if !c.conn.reconnectOnFailure {
			return err
		}
		if err := c.reconnect(); err != nil {
			return err
		}
		return c.conn.client.Query(c.ctx, query, vars)
	}
	return err
}

// Mutate do a graphql mutation request via a shurcool library
func (c *Client) Mutate(query interface{}, vars map[string]interface{}) error {
	err := c.conn.client.Mutate(c.ctx, query, vars)
	if isRefreshTokenExpired(err) {
		if !c.conn.reconnectOnFailure {
			return err
		}
		if err := c.reconnect(); err != nil {
			return err
		}
		return c.conn.client.Mutate(c.ctx, query, vars)
	}
	return err
}

// NewEnum creates a new *Enum
func NewEnum(name, value string) *graphql.Enum {
	return graphql.NewEnum(name, value)
}
