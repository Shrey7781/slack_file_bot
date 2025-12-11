package main

import (
	"fmt"
	"log"
	"os"

	"github.com/slack-go/slack"
)

func main() {
	// Read environment variables
	token := os.Getenv("SLACK_BOT_TOKEN")
	channelID := os.Getenv("CHANNEL_ID")

	if token == "" || channelID == "" {
		log.Fatal("❌ SLACK_BOT_TOKEN or CHANNEL_ID not set. Use export or .env file.")
	}

	api := slack.New(token)

	fileArr := []string{"ff.jpg"}
	channelArr := []string{channelID}

	for _, fileName := range fileArr {
		f, err := os.Open(fileName)
		if err != nil {
			log.Fatalf("❌ Failed to open file: %v", err)
		}
		defer f.Close()

		params := slack.FileUploadParameters{
			Channels: channelArr,
			Reader:   f,
			Filename: fileName,
		}

		uploaded, err := api.UploadFile(params)
		if err != nil {
			log.Fatalf("❌ Error uploading file: %v", err)
		}

		fmt.Printf("✅ Uploaded: %s\n📎 URL: %s\n", uploaded.Name, uploaded.URLPrivate)
	}
}

