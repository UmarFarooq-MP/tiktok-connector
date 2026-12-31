package tiktok

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPlanDefaultsToSelfOnly(t *testing.T) {
	c := NewClient("token")
	raw, err := c.Plan(Post{VideoURL: "https://example.com/v.mp4", Title: "Hallo"})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got["post_info"]["privacy_level"] != PrivateSelfOnly {
		t.Errorf("privacy = %v, want SELF_ONLY", got["post_info"]["privacy_level"])
	}
	if got["source_info"]["source"] != "PULL_FROM_URL" {
		t.Errorf("source = %v", got["source_info"]["source"])
	}
}

func TestPlanDoesNotContainToken(t *testing.T) {
	c := NewClient("super-secret-token")
	raw, _ := c.Plan(Post{VideoURL: "https://example.com/v.mp4"})
	if strings.Contains(string(raw), "super-secret-token") {
		t.Error("request body must not contain the access token")
	}
}

func TestRejectsHTTP(t *testing.T) {
	c := NewClient("token")
	if _, err := c.Plan(Post{VideoURL: "http://example.com/v.mp4"}); err == nil {
		t.Error("expected error for non-https URL")
	}
}

func TestRejectsUnknownPrivacy(t *testing.T) {
	c := NewClient("token")
	if _, err := c.Plan(Post{VideoURL: "https://example.com/v.mp4", PrivacyLevel: "NOPE"}); err == nil {
		t.Error("expected error for unknown privacy level")
	}
}
