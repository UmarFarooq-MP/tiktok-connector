// Command ttpost publishes one video to a TikTok account.
//
// Dry run is the default. Nothing is sent unless -confirm is passed.
// Posts default to SELF_ONLY (visible only to you), which is the only
// privacy level unaudited apps may use.
//
//	export TIKTOK_ACCESS_TOKEN=...   # from your own TikTok developer app
//	ttpost -url https://example.com/clip.mp4 -title "Text"
//	ttpost -url https://example.com/clip.mp4 -title "Text" -confirm
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/UmarFarooq-MP/tiktok-connector/internal/tiktok"
)

func main() {
	videoURL := flag.String("url", "", "public https URL of the video file (MP4 or WebM)")
	title := flag.String("title", "", "caption shown on the post")
	privacy := flag.String("privacy", tiktok.PrivateSelfOnly, "privacy level, default SELF_ONLY")
	confirm := flag.Bool("confirm", false, "actually publish; without this the command is a dry run")
	flag.Parse()

	token := os.Getenv("TIKTOK_ACCESS_TOKEN")
	if token == "" {
		fmt.Fprintln(os.Stderr, "set TIKTOK_ACCESS_TOKEN in the environment")
		os.Exit(2)
	}

	post := tiktok.Post{VideoURL: *videoURL, Title: *title, PrivacyLevel: *privacy}
	client := tiktok.NewClient(token)

	body, err := client.Plan(post)
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid post:", err)
		os.Exit(2)
	}

	if !*confirm {
		fmt.Println("DRY RUN, nothing was sent.")
		fmt.Println("Would POST to:", client.BaseURL+"/v2/post/publish/video/init/")
		fmt.Println("Body:", string(body))
		fmt.Println("Add -confirm to publish this post.")
		return
	}

	id, err := client.Publish(context.Background(), post)
	if err != nil {
		fmt.Fprintln(os.Stderr, "publish failed:", err, "publish ID:", id)
		os.Exit(1)
	}
	fmt.Println("Published. Publish ID:", id)
}
