package api

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
)

func Init(w http.ResponseWriter, r *http.Request) {
	if os.Getenv("allow_init") != "true" {
		log.Println("Init refused")
		return
	}

	discordClientID := os.Getenv("discord_client_id")
	if len(discordClientID) == 0 {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	registerCommand := fmt.Sprintf("https://discord.com/api/v10/applications/%s/commands",
		discordClientID)

	botToken := os.Getenv("discord_bot_token")

	commandOptions := `{"name": "prompt", "description": "Prompt ItalyGPT", "options": [{"name":"message","description":"The message you would like ItalyGPT to process","type":3,"required":true}]}`

	req, err := http.NewRequest(http.MethodPost, registerCommand, strings.NewReader(commandOptions))
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "DiscordBot")
	req.Header.Set("Authorization", "Bot "+botToken)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	log.Printf("Command status: %d", res.StatusCode)

	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusCreated {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
}
