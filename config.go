package middleware

import "errors"

type Config struct {
	ProjectID  string `json:"projectId"`
	ProjectKey string `json:"projectKey"`
	APIKey     string `json:"apiKey"`
	ServerURL  string `json:"serverUrl"` // e.g., "wss://your-server.com/stream"
	Enabled    bool   `json:"enabled"`
}

func DefaultConfig() *Config {
	return &Config{
		
		ProjectKey: "",
		Enabled:    true,
		ServerURL:  "ws://localhost:8080/stream",
	}
}

func (c *Config) Validate() error {
	if !c.Enabled {
		return nil
	}
	if c.ServerURL == "" {
		return errors.New("middleware: ServerURL is required")
	}
	if  c.ProjectKey == "" {
		return errors.New("middleware: ProjectKey is required")
	}
	return nil
}
