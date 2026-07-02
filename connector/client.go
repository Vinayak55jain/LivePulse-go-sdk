package middleware

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Envelope is a generic wrapper for all WebSocket messages
type Envelope struct {
	Type       string      `json:"type"`
	Timestamp  int64       `json:"timestamp"`
	ProjectKey string      `json:"projectKey"`
	APIKey     string      `json:"apiKey"`
	Payload    interface{} `json:"payload"`
}

type MetricData struct {
	ProjectKey   string `json:"projectKey"`
	APIKey       string `json:"apiKey"`
	Route        string `json:"route"`
	Method       string `json:"method"`
	StatusCode   int    `json:"statusCode"`
	ResponseTime int64  `json:"responseTime"` // milliseconds
	Timestamp    int64  `json:"timestamp"`
}

type Client struct {
	config *Config
	conn   *websocket.Conn
	mutex  sync.Mutex // Protects WebSocket writes
}

func NewClient(config *Config) *Client {
	client := &Client{config: config}
	if config.Enabled {
		client.connect()
	}
	return client
}

func (c *Client) connect() {
	var err error
	c.conn, _, err = websocket.DefaultDialer.Dial(c.config.ServerURL, nil)
	if err != nil {
		log.Printf("WebSocket connection failed: %v", err)
		return
	}
	log.Println("✓ Connected to health tracking server")
}

// Send sends a generic message wrapped in an Envelope over the multiplexed WebSocket connection
func (c *Client) Send(messageType string, payload interface{}) {
	if !c.config.Enabled || c.conn == nil {
		return
	}

	envelope := Envelope{
		Type:       messageType,
		Timestamp:  time.Now().Unix(),
		ProjectKey: c.config.ProjectKey,
		APIKey:     c.config.APIKey,
		Payload:    payload,
	}
	log.Println(envelope.ProjectKey)
	
	jsonData, err := json.Marshal(envelope)
	if err != nil {
		log.Printf("Failed to marshal envelope: %v", err)
		return
	}

	// Thread-safe write using mutex
	c.mutex.Lock()
	err = c.conn.WriteMessage(websocket.TextMessage, jsonData)
	c.mutex.Unlock()

	if err != nil {
		log.Printf("Failed to send message (type: %s): %v", messageType, err)
		// Try to reconnect on failure
		c.reconnect()
	}
}

// reconnect attempts to re-establish the WebSocket connection
func (c *Client) reconnect() {
	c.mutex.Lock()
	if c.conn != nil {
		c.conn.Close()
	}
	c.mutex.Unlock()

	c.connect()
}

// SendMetric sends HTTP metric data (deprecated: use Send instead)
func (c *Client) SendMetric(data MetricData) {
	c.Send("http_request", data)
}

func (c *Client) Close() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.conn != nil {
		c.conn.Close()
	}
}
