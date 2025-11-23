package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"time"
)

const (
	url          = "http://192.168.1.26"
	pollInterval = 500 * time.Millisecond

	soundFile = "/usr/share/sounds/freedesktop/stereo/message.oga"
	appName   = "ESP Reed Watcher"
)

type APIResponse struct {
	PinState bool `json:"pinstate"`
}

func main() {
	fmt.Println("Starting door watcher for", url)

	var lastState *bool

	client := &http.Client{
		Timeout: 1 * time.Second,
	}

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for range ticker.C {
		state, err := fetchState(client)
		if err != nil {
			if isTimeout(err) {
				fmt.Println("Warning: timeout talking to device:", err)
			} else {
				fmt.Println("Error fetching state:", err)
			}
			continue
		}

		if lastState == nil {
			lastState = new(bool)
			*lastState = state
			fmt.Println("Initial state:", stateToText(state))
			continue
		}

		if *lastState != state {
			msg := fmt.Sprintf("Door is now %s", stateToText(state))
			fmt.Println("Change detected:", msg)

			sendNotification("Door sensor", msg)
			playSound()

			*lastState = state
		}
	}
}

func fetchState(client *http.Client) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("non-200 status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, err
	}

	var parsed APIResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return false, fmt.Errorf("json parse error: %w (body: %s)", err, string(body))
	}

	return parsed.PinState, nil
}

func stateToText(closed bool) string {
	if closed {
		return "CLOSED"
	}
	return "OPEN"
}

func sendNotification(title, body string) {
	cmd := exec.Command("notify-send", "-a", appName, "-u", "critical", title, body)
	if err := cmd.Run(); err != nil {
		fmt.Println("Failed to send notification:", err)
	}
}

func playSound() {
	cmd := exec.Command("paplay", soundFile)
	if err := cmd.Run(); err != nil {
		fmt.Println("Failed to play sound:", err)
	}
}

func isTimeout(err error) bool {
	if ne, ok := err.(net.Error); ok && ne.Timeout() {
		return true
	}
	if err == context.DeadlineExceeded {
		return true
	}
	return false
}
