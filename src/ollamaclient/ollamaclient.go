package ollamaclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	url    string
	client *http.Client
}

func NewClient(url string, timeout time.Duration) *Client {
	return &Client{url: url, client: &http.Client{Timeout: timeout}}
}

func (c *Client) Generate(model string, promptText string) (string, error) {
	body := map[string]interface{}{
		"model":  model,
		"prompt": promptText,
		"format": "json",
		"stream": false,
	}
	b, _ := json.Marshal(body)
	req, err := http.NewRequest("POST", c.url, bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		data, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("ollama API error: %s: %s", resp.Status, string(data))
	}
	var out struct {
		Model    string `json:"model"`
		Response string `json:"response"`
		Done     bool   `json:"done"`
	}
	dec := json.NewDecoder(resp.Body)
	if err := dec.Decode(&out); err != nil {
		data, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("decode error: %v, body: %s", err, string(data))
	}
	return out.Response, nil
}
