package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model          string            `json:"model"`
	Messages       []chatMessage     `json:"messages"`
	Temperature    float64           `json:"temperature"`
	ResponseFormat map[string]string `json:"response_format,omitempty"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// LLM talks to any OpenAI-compatible /chat/completions endpoint
// (OpenAI, OpenRouter, Groq, Ollama, LM Studio, vLLM, 9router, ...).
type LLM struct {
	BaseURL  string
	APIKey   string
	Model    string
	JSONMode bool
	Client   *http.Client
}

func (l *LLM) Chat(ctx context.Context, msgs []chatMessage) (string, error) {
	req := chatRequest{Model: l.Model, Messages: msgs, Temperature: 0.4}
	if l.JSONMode {
		req.ResponseFormat = map[string]string{"type": "json_object"}
	}
	body, _ := json.Marshal(req)
	url := strings.TrimRight(l.BaseURL, "/") + "/chat/completions"
	hr, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	hr.Header.Set("Content-Type", "application/json")
	if l.APIKey != "" {
		hr.Header.Set("Authorization", "Bearer "+l.APIKey)
	}
	resp, err := l.Client.Do(hr)
	if err != nil {
		return "", fmt.Errorf("gagal menghubungi AI: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	var cr chatResponse
	_ = json.Unmarshal(raw, &cr)
	if resp.StatusCode/100 != 2 {
		msg := strings.TrimSpace(string(raw))
		if cr.Error != nil && cr.Error.Message != "" {
			msg = cr.Error.Message
		}
		if len(msg) > 300 {
			msg = msg[:300]
		}
		return "", fmt.Errorf("AI membalas HTTP %d: %s", resp.StatusCode, msg)
	}
	if len(cr.Choices) == 0 || cr.Choices[0].Message.Content == "" {
		return "", fmt.Errorf("AI tidak mengirim isi balasan")
	}
	return cr.Choices[0].Message.Content, nil
}
