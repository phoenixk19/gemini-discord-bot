package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bwmarrin/discordgo"
	"google.golang.org/genai"
)

func main() {
	// 1. Initialize Gemini Client
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  os.Getenv("GEMINI_API_KEY"),
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		log.Fatalf("Failed to create Gemini client: %v", err)
	}

	// 2. Initialize Discord Session
	dg, err := discordgo.New("Bot " + os.Getenv("DISCORD_TOKEN"))
	if err != nil {
		log.Fatalf("Failed to create Discord session: %v", err)
	}

	// Network fix for cloud environments
	dg.Client = &http.Client{
		Transport: &http.Transport{
			TLSHandshakeTimeout: 30 * time.Second,
		},
		Timeout: 60 * time.Second,
	}

	// 3. Register the handler
	dg.AddHandler(func(s *discordgo.Session, m *discordgo.MessageCreate) {
		if m.Author.ID == s.State.User.ID {
			return
		}

		// Simple trigger: Bot responds to messages starting with !ask
		if len(m.Content) > 5 && m.Content[:5] == "!ask " {
			prompt := m.Content[5:]
			
			resp, err := client.Models.GenerateContent(ctx, "gemini-2.0-flash", genai.Text(prompt), nil)
			if err != nil {
				s.ChannelMessageSend(m.ChannelID, "Gemini Error: "+err.Error())
				return
			}
			
			if len(resp.Candidates) > 0 && len(resp.Candidates[0].Content.Parts) > 0 {
				s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("%v", resp.Candidates[0].Content.Parts[0]))
			}
		}
	})

	// 4. Open connection with retry logic
	for i := 0; i < 5; i++ {
		err = dg.Open()
		if err == nil {
			fmt.Println("Bot is now running. Press CTRL-C to exit.")
			break
		}
		fmt.Printf("Attempt %d failed: %v. Retrying...\n", i+1, err)
		time.Sleep(10 * time.Second)
	}

	// Keep-alive web server for Render/HuggingFace
	go http.ListenAndServe(":7860", nil)

	// Wait for termination signal
	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc
	dg.Close()
}