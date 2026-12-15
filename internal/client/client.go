
package client

import (
	"context"
	"net/url"
	"strings"
	"net/http"
	"github.com/coder/websocket"
)

const serverURL = "wss://linetty-edge.sovernlab.workers.dev"

type Client struct {
	conn   *websocket.Conn
	ctx    context.Context
	cancel context.CancelFunc
}

func Connect(ctx context.Context, token, room string) (*Client, error) {
	clientCtx, cancel := context.WithCancel(ctx)

	endpoint := strings.TrimRight(serverURL, "/") +
		"/room/" + url.PathEscape(room)

	
	header := http.Header{}
	header.Set("Authorization","Bearer "+token)

	conn, _, err := websocket.Dial(clientCtx, endpoint, &websocket.DialOptions{
        HTTPHeader: header,
    })
	if err != nil {
		cancel()
		return nil, err
	}

	return &Client{
		conn:   conn,
		ctx:    clientCtx,
		cancel: cancel,
	}, nil
}

func (c *Client) Send(message string) error {
	return c.conn.Write(
		c.ctx,
		websocket.MessageText,
		[]byte(message),
	)
}

func (c *Client) Read() (string, error) {
	_, message, err := c.conn.Read(c.ctx)
	if err != nil {
		return "", err
	}

	return string(message), nil
}

func (c *Client) Close() {
	c.cancel()
	c.conn.Close(
		websocket.StatusNormalClosure,
		"Leaving Linetty",
	)
}
