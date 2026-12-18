// Package catalog mirrors https://conjectures.claude.com into this repository.
package catalog

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	Site      = "https://conjectures.claude.com"
	userAgent = "claude-conjectures-mirror/1.0 (git mirror sync tool)"
)

var httpClient = &http.Client{Timeout: 90 * time.Second}

// get fetches a site-relative path. A 404 returns (nil, nil).
func get(path string) ([]byte, error) {
	url := Site + "/" + strings.TrimLeft(path, "/")
	var lastErr error
	for attempt := 0; attempt < 5; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(1<<attempt) * time.Second)
		}
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", userAgent)
		resp, err := httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		switch {
		case resp.StatusCode == http.StatusNotFound:
			return nil, nil
		case resp.StatusCode != http.StatusOK:
			lastErr = fmt.Errorf("GET %s: %s", url, resp.Status)
		case err != nil:
			lastErr = err
		default:
			return body, nil
		}
	}
	return nil, lastErr
}
