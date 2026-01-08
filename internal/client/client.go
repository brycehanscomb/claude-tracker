// internal/client/client.go
package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
)

// Client communicates with the daemon via Unix socket.
type Client struct {
	socketPath string
	httpClient *http.Client
}

// New creates a new client.
func New(socketPath string) *Client {
	return &Client{
		socketPath: socketPath,
		httpClient: &http.Client{
			Transport: &http.Transport{
				Dial: func(_, _ string) (net.Conn, error) {
					return net.Dial("unix", socketPath)
				},
			},
		},
	}
}

// RegisterSession registers a new session with the daemon.
func (c *Client) RegisterSession(id, tmuxPane string, pid int, workingDir, projectName string) error {
	body := map[string]interface{}{
		"id":           id,
		"tmux_pane":    tmuxPane,
		"pid":          pid,
		"working_dir":  workingDir,
		"project_name": projectName,
	}
	return c.post("/sessions", body)
}

// UpdateState updates a session's state.
func (c *Client) UpdateState(id, state string) error {
	body := map[string]string{"state": state}
	return c.patch("/sessions/"+id, body)
}

// EndSession marks a session as ended.
func (c *Client) EndSession(id string) error {
	return c.delete("/sessions/" + id)
}

// ListSessions returns all sessions.
func (c *Client) ListSessions() ([]map[string]interface{}, error) {
	resp, err := c.httpClient.Get("http://localhost/sessions")
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	var sessions []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&sessions); err != nil {
		return nil, fmt.Errorf("decode failed: %w", err)
	}
	return sessions, nil
}

func (c *Client) post(path string, body interface{}) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Post("http://localhost"+path, "application/json", bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("server error %d: %s", resp.StatusCode, body)
	}
	return nil
}

func (c *Client) patch(path string, body interface{}) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPatch, "http://localhost"+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("server error %d: %s", resp.StatusCode, body)
	}
	return nil
}

func (c *Client) delete(path string) error {
	req, err := http.NewRequest(http.MethodDelete, "http://localhost"+path, nil)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("server error %d: %s", resp.StatusCode, body)
	}
	return nil
}
