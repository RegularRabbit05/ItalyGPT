package api

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"io"
	"italygpt/util"
	"net/http"
	"os"
)

type DiscordInteraction struct {
	Type   float64                  `json:"type"`
	Data   DiscordInteractionData   `json:"data"`
	Member DiscordInteractionMember `json:"member"`
}

type DiscordInteractionData struct {
	Name    string                          `json:"name"`
	ID      string                          `json:"id"`
	Type    float64                         `json:"type"`
	Options []DiscordInteractionDataOptions `json:"options"`
}

type DiscordInteractionDataOptions struct {
	Name  string  `json:"name"`
	Type  float64 `json:"type"`
	Value any     `json:"value"`
}

type DiscordInteractionMember struct {
	User DiscordInteractionMemberUser `json:"user"`
}

type DiscordInteractionMemberUser struct {
	Username      string `json:"username"`
	Discriminator string `json:"discriminator"`
}

type DiscordResponse struct {
	Type float64             `json:"type"`
	Data DiscordResponseData `json:"data"`
}

type DiscordResponseData struct {
	Content string                 `json:"content"`
	Embeds  []DiscordResponseEmbed `json:"embeds,omitempty"`
	Flags   int                    `json:"flags,omitempty"`
}

type DiscordResponseEmbed struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
	Type        string `json:"type"`
}

const ChannelMessageWithSource = float64(4)

func writeResponse(w http.ResponseWriter, commandRes DiscordResponse) {
	data, _ := json.Marshal(commandRes)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func process(_ DiscordInteraction) DiscordResponse {
	api := os.Getenv("pasta_api_path")
	image, err := util.RandomPastaImage(api+"search.php?s=pasta", api+"filter.php?c=Pasta", context.Background())
	if err != nil {
		const EphemeralFlag = 1 << 6
		return DiscordResponse{
			Type: ChannelMessageWithSource,
			Data: DiscordResponseData{
				Content: "Unable to generate response...",
				Flags:   EphemeralFlag,
			},
		}
	}
	return DiscordResponse{
		Type: ChannelMessageWithSource,
		Data: DiscordResponseData{
			Content: image,
		},
	}
}

func Prompt(w http.ResponseWriter, r *http.Request) {
	var body []byte
	if r.Body != nil {
		defer func(Body io.ReadCloser) {
			_ = Body.Close()
		}(r.Body)
		body, _ = io.ReadAll(r.Body)
	}

	discordMsg := make(map[string]any)

	if err := json.Unmarshal(body, &discordMsg); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if v, ok := discordMsg["type"].(float64); ok && v == 1 {
		verify(w, r, body)
		return
	}

	msg := DiscordInteraction{}

	if err := json.Unmarshal(body, &msg); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	command := msg.Data.Name

	if command != "prompt" {
		http.Error(w, "invalid command", http.StatusBadRequest)
		return
	}

	writeResponse(w, process(msg))
}

func verify(w http.ResponseWriter, r *http.Request, body []byte) {
	publicKey := os.Getenv("discord_public_key")

	signature := r.Header.Get("X-Signature-Ed25519")
	timestamp := r.Header.Get("X-Signature-Timestamp")

	signatureHexDecoded, err := hex.DecodeString(signature)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	if len(signatureHexDecoded) != ed25519.SignatureSize {
		http.Error(w, "invalid signature length", http.StatusUnauthorized)
		return
	}

	publicKeyHexDecoded, err := hex.DecodeString(publicKey)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	pubKey := [32]byte{}

	copy(pubKey[:], publicKeyHexDecoded)

	var msg bytes.Buffer
	msg.WriteString(timestamp)
	msg.Write(body)

	verified := ed25519.Verify(publicKeyHexDecoded, msg.Bytes(), signatureHexDecoded)

	if !verified {
		http.Error(w, "invalid request signature", http.StatusUnauthorized)
		return
	}

	p := map[string]float64{
		"type": float64(1),
	}

	w.WriteHeader(http.StatusOK)
	if err = json.NewEncoder(w).Encode(p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
