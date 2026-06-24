// Package client provides a public client library for communicating with
// the keybox daemon over IPC.
package client

// Client holds the state for a connection to the keybox daemon.
// unexported fields; use NewClient to construct.
type Client struct{}

// Option is a functional option for configuring a Client.
type Option func(*Client)

// NewClient creates a new Client with the given options.
func NewClient(opts ...Option) (*Client, error) {
	c := &Client{}
	for _, o := range opts {
		o(c)
	}
	return c, nil
}

// Close releases any resources held by the Client.
func (c *Client) Close() error {
	return nil
}
