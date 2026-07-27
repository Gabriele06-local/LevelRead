package kv

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type Client struct {
	url   string
	token string
	http  *http.Client
}

func New() *Client {
	url := os.Getenv("KV_REST_API_URL")
	token := os.Getenv("KV_REST_API_TOKEN")
	if url == "" || token == "" {
		return nil
	}
	return &Client{url: url, token: token, http: &http.Client{}}
}

func (c *Client) do(args ...any) (any, error) {
	body, err := json.Marshal(args)
	if err != nil {
		return nil, fmt.Errorf("kv marshal: %w", err)
	}
	req, err := http.NewRequest("POST", c.url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("kv request: %w", err)
	}
	req.SetBasicAuth("", c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("kv do: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("kv read: %w", err)
	}

	var result struct {
		Result any `json:"result"`
		Error  any `json:"error"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("kv decode: %w", err)
	}
	if result.Error != nil {
		return nil, fmt.Errorf("kv error: %v", result.Error)
	}
	return result.Result, nil
}

func (c *Client) Get(key string) (string, error) {
	v, err := c.do("GET", key)
	if err != nil {
		return "", err
	}
	if v == nil {
		return "", nil
	}
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("kv get: unexpected type %T for key %s", v, key)
	}
	return s, nil
}

func (c *Client) Set(key, value string, ttl int) error {
	_, err := c.do("SETEX", key, ttl, value)
	return err
}

func (c *Client) Incr(key string) (int, error) {
	v, err := c.do("INCR", key)
	if err != nil {
		return 0, err
	}
	f, ok := v.(float64)
	if !ok {
		return 0, fmt.Errorf("kv incr: unexpected type %T for key %s", v, key)
	}
	return int(f), nil
}

func (c *Client) Exists(key string) (bool, error) {
	v, err := c.do("EXISTS", key)
	if err != nil {
		return false, err
	}
	f, ok := v.(float64)
	if !ok {
		return false, fmt.Errorf("kv exists: unexpected type %T for key %s", v, key)
	}
	return f > 0, nil
}

func (c *Client) Expire(key string, ttl int) error {
	_, err := c.do("EXPIRE", key, ttl)
	return err
}

func (c *Client) Del(key string) error {
	_, err := c.do("DEL", key)
	return err
}
