package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

func assistantStatusHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	model := strings.TrimSpace(os.Getenv("GO_MODDER_AI_MODEL"))
	if model == "" {
		model = "gpt-4o-mini"
	}
	writeJSONResponse(w, http.StatusOK, map[string]any{
		"configured": strings.TrimSpace(os.Getenv("GO_MODDER_AI_API_KEY")) != "",
		"model":      model,
	})
}

func assistantHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	apiKey := strings.TrimSpace(os.Getenv("GO_MODDER_AI_API_KEY"))
	if apiKey == "" {
		writeJSONError(w, http.StatusServiceUnavailable, "AI is not configured. Set GO_MODDER_AI_API_KEY and restart Go-Modder.")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var request struct {
		Messages []assistantMessage `json:"messages"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid chat request")
		return
	}
	if len(request.Messages) == 0 || len(request.Messages) > 12 || request.Messages[len(request.Messages)-1].Role != "user" {
		writeJSONError(w, http.StatusBadRequest, "Chat must include a user message and contain at most 12 messages")
		return
	}
	for _, message := range request.Messages {
		if (message.Role != "user" && message.Role != "assistant") || strings.TrimSpace(message.Content) == "" || len(message.Content) > 4000 {
			writeJSONError(w, http.StatusBadRequest, "Each chat message must be 1 to 4000 characters")
			return
		}
	}

	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("GO_MODDER_AI_BASE_URL")), "/")
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	parsedURL, err := url.Parse(baseURL)
	if err != nil || (parsedURL.Scheme != "https" && parsedURL.Scheme != "http") || parsedURL.Host == "" {
		writeJSONError(w, http.StatusInternalServerError, "GO_MODDER_AI_BASE_URL must be an HTTP(S) URL")
		return
	}
	model := strings.TrimSpace(os.Getenv("GO_MODDER_AI_MODEL"))
	if model == "" {
		model = "gpt-4o-mini"
	}
	messages := make([]assistantMessage, 0, len(request.Messages)+1)
	messages = append(messages, assistantMessage{
		Role: "system",
		Content: "You are Go-Modder's assistant. Help users design game mods, work with the 2D modeler, " +
			"and use the restricted Lua/Python animation commands. You can only answer and suggest code; " +
			"you cannot edit project files. Do not claim to have changed their project.",
	})
	messages = append(messages, request.Messages...)
	payload, err := json.Marshal(map[string]any{"model": model, "messages": messages})
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Could not create assistant request")
		return
	}
	endpoint := strings.TrimRight(baseURL, "/") + "/chat/completions"
	providerRequest, err := http.NewRequestWithContext(r.Context(), http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Could not create assistant request")
		return
	}
	providerRequest.Header.Set("Authorization", "Bearer "+apiKey)
	providerRequest.Header.Set("Content-Type", "application/json")
	providerResponse, err := (&http.Client{Timeout: 45 * time.Second}).Do(providerRequest)
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "Could not reach the configured AI provider")
		return
	}
	defer providerResponse.Body.Close()
	if providerResponse.StatusCode < http.StatusOK || providerResponse.StatusCode >= http.StatusMultipleChoices {
		writeJSONError(w, http.StatusBadGateway, fmt.Sprintf("AI provider returned HTTP %d", providerResponse.StatusCode))
		return
	}
	var result struct {
		Choices []struct {
			Message assistantMessage `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(io.LimitReader(providerResponse.Body, 2<<20)).Decode(&result); err != nil || len(result.Choices) == 0 || strings.TrimSpace(result.Choices[0].Message.Content) == "" {
		writeJSONError(w, http.StatusBadGateway, "AI provider returned an invalid response")
		return
	}
	writeJSONResponse(w, http.StatusOK, map[string]string{"reply": result.Choices[0].Message.Content})
}
