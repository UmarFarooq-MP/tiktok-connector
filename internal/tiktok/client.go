// Package tiktok publishes videos to a TikTok account through the
// Content Posting API (init, then poll the publish status).
package tiktok

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Privacy levels accepted by the Content Posting API.
const (
	PrivateSelfOnly = "SELF_ONLY"
)

// Post describes one video to publish.
type Post struct {
	VideoURL     string // public https URL of an MP4 or WebM file
	Title        string // caption shown on the post (max 2200 characters)
	PrivacyLevel string // default SELF_ONLY, which is the only level unaudited apps can use
}

// Client talks to TikTok's API for one account.
type Client struct {
	BaseURL     string // https://open.tiktokapis.com
	AccessToken string
	HTTP        *http.Client
}

// NewClient returns a client with sane defaults.
func NewClient(token string) *Client {
	return &Client{
		BaseURL:     "https://open.tiktokapis.com",
		AccessToken: token,
		HTTP:        &http.Client{Timeout: 60 * time.Second},
	}
}

// Plan validates a post and returns the request body it would send.
// It sends nothing, so it's safe for dry runs and tests.
func (c *Client) Plan(p Post) ([]byte, error) {
	if err := validate(p); err != nil {
		return nil, err
	}
	privacy := p.PrivacyLevel
	if privacy == "" {
		privacy = PrivateSelfOnly
	}
	body := map[string]any{
		"post_info": map[string]any{
			"title":         p.Title,
			"privacy_level": privacy,
		},
		"source_info": map[string]any{
			"source":    "PULL_FROM_URL",
			"video_url": p.VideoURL,
		},
	}
	return json.Marshal(body)
}

// Publish starts the upload and waits until TikTok reports a final status.
// It returns the publish ID.
func (c *Client) Publish(ctx context.Context, p Post) (string, error) {
	body, err := c.Plan(p)
	if err != nil {
		return "", err
	}
	var init struct {
		Data struct {
			PublishID string `json:"publish_id"`
		} `json:"data"`
	}
	if err := c.post(ctx, "/v2/post/publish/video/init/", body, &init); err != nil {
		return "", fmt.Errorf("init publish: %w", err)
	}
	id := init.Data.PublishID
	if id == "" {
		return "", fmt.Errorf("TikTok returned no publish_id")
	}
	if err := c.waitForStatus(ctx, id); err != nil {
		return id, err
	}
	return id, nil
}

func (c *Client) waitForStatus(ctx context.Context, publishID string) error {
	deadline := time.Now().Add(10 * time.Minute)
	for {
		payload, _ := json.Marshal(map[string]string{"publish_id": publishID})
		var st struct {
			Data struct {
				Status     string `json:"status"`
				FailReason string `json:"fail_reason"`
			} `json:"data"`
		}
		if err := c.post(ctx, "/v2/post/publish/status/fetch/", payload, &st); err != nil {
			return fmt.Errorf("check status: %w", err)
		}
		switch st.Data.Status {
		case "PUBLISH_COMPLETE":
			return nil
		case "FAILED":
			return fmt.Errorf("publish %s failed: %s", publishID, st.Data.FailReason)
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("publish %s still %s after 10 minutes", publishID, st.Data.Status)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Second):
		}
	}
}

func validate(p Post) error {
	if !strings.HasPrefix(p.VideoURL, "https://") {
		return fmt.Errorf("video URL must be a public https URL")
	}
	if len(p.Title) > 2200 {
		return fmt.Errorf("title is %d characters; TikTok allows 2200", len(p.Title))
	}
	switch p.PrivacyLevel {
	case "", PrivateSelfOnly, "PUBLIC_TO_EVERYONE", "MUTUAL_FOLLOW_FRIENDS", "FOLLOWER_OF_CREATOR":
	default:
		return fmt.Errorf("unknown privacy level %q", p.PrivacyLevel)
	}
	return nil
}

func (c *Client) post(ctx context.Context, path string, body []byte, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("TikTok API returned %s: %s", resp.Status, string(raw))
	}
	return json.Unmarshal(raw, out)
}
