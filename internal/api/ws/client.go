package ws

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const (
	sendBufferSize = 64
	writeTimeout   = 10 * time.Second
	pingInterval   = 50 * time.Second
)

// Client represents a single WebSocket connection.
type Client struct {
	hub    *Hub
	userID int64
	conn   *websocket.Conn
	send   chan []byte
}

// NewClient creates a Client and starts its read/write pumps.
func NewClient(hub *Hub, userID int64, conn *websocket.Conn) *Client {
	return &Client{
		hub:    hub,
		userID: userID,
		conn:   conn,
		send:   make(chan []byte, sendBufferSize),
	}
}

// Run starts the client's read and write pumps. Blocks until the connection closes.
func (c *Client) Run(ctx context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	go c.writePump(ctx)
	c.readPump(ctx)
}

// readPump reads (and discards) incoming messages. It detects disconnection.
func (c *Client) readPump(ctx context.Context) {
	defer func() {
		c.hub.Unregister(c.userID, c)
		c.conn.Close(websocket.StatusNormalClosure, "")
	}()

	for {
		_, _, err := c.conn.Read(ctx)
		if err != nil {
			if websocket.CloseStatus(err) != -1 {
				log.Printf("[ws] client %d disconnected: %v", c.userID, err)
			}
			return
		}
	}
}

// writePump sends queued messages to the WebSocket connection.
func (c *Client) writePump(ctx context.Context) {
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()

	for {
		select {
		case msg, ok := <-c.send:
			if !ok {
				return
			}
			writeCtx, cancel := context.WithTimeout(ctx, writeTimeout)
			err := wsjson.Write(writeCtx, c.conn, json.RawMessage(msg))
			cancel()
			if err != nil {
				log.Printf("[ws] write user %d: %v", c.userID, err)
				return
			}
		case <-ticker.C:
			err := c.conn.Ping(ctx)
			if err != nil {
				return
			}
		case <-ctx.Done():
			return
		}
	}
}
