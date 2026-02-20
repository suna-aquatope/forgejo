package discord

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"forgejo.org/modules/log"
	"forgejo.org/modules/setting"
)

// Discord Types
type DiscordEmbedFooter struct {
	Text string `json:"text"`
}

type DiscordEmbedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline"`
}


type DiscordEmbed struct {
	Title       string              `json:"title"`
	Description string              `json:"description"`
	URL         string              `json:"url"`
	Color       int                 `json:"color"`
	Fields      []DiscordEmbedField `json:"fields"`
	Footer      *DiscordEmbedFooter `json:"footer,omitempty"`
	Timestamp   string              `json:"timestamp,omitempty"`
}

type Payload struct {
	Username  string         `json:"username"`
	AvatarURL string         `json:"avatar_url,omitempty"`
	Embeds    []DiscordEmbed `json:"embeds"`
}

func Send(action, user, repo, ip string) {
	webhookURL := setting.DiscordWebhookURL
	if webhookURL == "" || setting.EnableDiscordNotify == false {
		// If not configured, just exit silently
		return
	}
	
	if setting.ShowIP == false {
		ip = "[Hidden]"
	}
	
	color := 0x7289DA
	displayAction := strings.Title(strings.ReplaceAll(action, "-", " "))

	switch {
	case strings.Contains(strings.ToLower(action), "upload-pack") || action == "Archive":
		displayAction = "Git Archive"
		color = 0x2ecc71
	case strings.Contains(strings.ToLower(action), "upload-pack") || action == "Fetch":
		displayAction = "Git Fetch / Clone"
		color = 0xf1c40f
	}

	repoURL := fmt.Sprintf("%s%s", setting.AppURL, repo)
	
	embed := DiscordEmbed{
		Title:       fmt.Sprintf("Git Activity: %s", repo),
		Description: fmt.Sprintf("**%s** accessed this repository.", user),
		URL:         repoURL,
		Color:       color,
		Timestamp:   time.Now().Format(time.RFC3339),
		Fields: []DiscordEmbedField{
			{Name: "Action", Value: fmt.Sprintf("`%s`", displayAction), Inline: true},
			{Name: "User", Value: fmt.Sprintf("`%s`", user), Inline: true},
			{Name: "IP Address", Value: fmt.Sprintf("`%s`", ip), Inline: true},
		},
		Footer: &DiscordEmbedFooter{
			Text: "GSC Notification System",
		},
	}

	payload := Payload{
		Username: "GSC Bot",
		Embeds:   []DiscordEmbed{embed},
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		log.Error("Failed to marshal discord payload: %v", err)
		return
	}

	resp, err := http.Post(webhookURL, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		log.Error("Failed to send discord webhook: %v", err)
		return
	}
	defer resp.Body.Close()
}
