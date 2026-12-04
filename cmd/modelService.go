package cmd

import (
	"context"
	"os"
	"slices"
	"strings"
	"time"

	"google.golang.org/genai"
)

// ModelInfo represents a selectable GenAI model.
type ModelInfo struct {
	DisplayName string
	ModelID     string
}

// modelsFetchTimeout caps how long the model command waits for the remote list.
const modelsFetchTimeout = 5 * time.Second

// defaultModels is the fallback list used when remote fetching fails.
// Keep it in line with https://ai.google.dev/gemini-api/docs/models and the
// deprecations page; shut down models must not be offered here.
var defaultModels = []ModelInfo{
	{DisplayName: "Gemini 3.8 Flash", ModelID: "gemini-3.8-flash"},
	{DisplayName: "Gemini 3.6 Flash", ModelID: "gemini-3.6-flash"},
	{DisplayName: "Gemini 3.5 Flash-Lite", ModelID: "gemini-3.5-flash-lite"},
	{DisplayName: "Gemini 3.1 Flash-Lite", ModelID: "gemini-3.1-flash-lite"},
	{DisplayName: "Gemini 3.1 Pro Preview", ModelID: "gemini-3.1-pro-preview"},
	{DisplayName: "Gemini 3 Flash Preview", ModelID: "gemini-3-flash-preview"},
	{DisplayName: "Gemini 4 Carbon", ModelID: "gemini-4-carbon"},
	{DisplayName: "Gemini 4 Neon", ModelID: "gemini-4-neon"},
	{DisplayName: "Gemini 4 Hydrogen", ModelID: "gemini-4-hydrogen"},
}

// listModelsFunc lists the models the API key can use. It is a variable so tests can replace it.
var listModelsFunc = func(ctx context.Context, apiKey string) ([]*genai.Model, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, err
	}
	var models []*genai.Model
	for m, err := range client.Models.All(ctx) {
		if err != nil {
			return nil, err
		}
		models = append(models, m)
	}
	return models, nil
}

// getModels fetches the available Gemini chat models from the API.
// Falls back to defaultModels on any error (no API key, network, API, timeout, empty response).
func getModels(ctx context.Context) []ModelInfo {
	apiKey := os.Getenv("GOOGLE_API_KEY")
	if apiKey == "" {
		return defaultModels
	}

	ctx, cancel := context.WithTimeout(ctx, modelsFetchTimeout)
	defer cancel()

	remote, err := listModelsFunc(ctx, apiKey)
	if err != nil {
		return defaultModels
	}

	models := filterChatModels(remote)
	if len(models) == 0 {
		return defaultModels
	}
	return models
}

// filterChatModels keeps Gemini models that can generate text and turns the API
// resource names ("models/gemini-3.8-flash") into plain model IDs ("gemini-3.8-flash").
func filterChatModels(remote []*genai.Model) []ModelInfo {
	var models []ModelInfo
	seen := map[string]bool{}
	for _, m := range remote {
		if m == nil || !slices.Contains(m.SupportedActions, "generateContent") {
			continue
		}
		id := strings.TrimPrefix(m.Name, "models/")
		if !strings.HasPrefix(id, "gemini-") || seen[id] {
			continue
		}
		// Image, speech and embedding variants also support generateContent; keep chat models only.
		if strings.Contains(id, "image") || strings.Contains(id, "tts") || strings.Contains(id, "embedding") || strings.Contains(id, "live") || strings.Contains(id, "audio") {
			continue
		}
		seen[id] = true
		name := m.DisplayName
		if name == "" {
			name = id
		}
		models = append(models, ModelInfo{DisplayName: name, ModelID: id})
	}
	return models
}
