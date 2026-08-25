package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"f/internal/domain"
)

type Client interface {
	Generate(context.Context, string) (Candidate, error)
}

type LocalClient struct{ generator LocalGenerator }

func NewLocalClient() *LocalClient { return &LocalClient{} }
func (c *LocalClient) Generate(_ context.Context,
	prompt string,
) (Candidate, error) {
	return parsePromptFallback(prompt), nil
}

func parsePromptFallback(prompt string) Candidate {
	candidate := Candidate{Theme: "生活片段", Title: "最近哪一个普通瞬间让你觉得家还在这里？", Background: "从一个普通瞬间开始，比较容易让每个人都参与。", Prompt: "先说出时间、地点和一个动作，再邀请另一位成员补充。", Directions: []string{"说出一个具体画面", "讲讲当时身边是谁", "邀请一位成员说不同版本"}, Sensitivity: 1}
	if strings.Contains(prompt, "愿望") {
		candidate.Theme = "代际愿望"
		candidate.Title = "如果今年只能实现一个家庭小愿望，你希望是什么？"
		candidate.Sensitivity = 2
	}
	return candidate
}

type HTTPClient struct {
	Endpoint string
	Token    string
	Client   *http.Client
}

func NewHTTPClient(endpoint, token string) *HTTPClient {
	return &HTTPClient{Endpoint: strings.TrimRight(endpoint, "/"), Token: token, Client: &http.Client{Timeout: 8 * time.Second}}
}
func (c *HTTPClient) Generate(ctx context.Context,
	prompt string,
) (Candidate, error) {
	if c.Endpoint == "" {
		return Candidate{}, domain.ErrInvalid
	}
	payload, _ := json.Marshal(map[string]any{"model": "family-dialogue", "messages": []map[string]string{{"role": "user", "content": prompt}}})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint+"/chat/completions", strings.NewReader(string(payload)))
	if err != nil {
		return Candidate{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	res, err := c.Client.Do(req)
	if err != nil {
		return Candidate{}, err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return Candidate{}, fmt.Errorf("ai endpoint status %d", res.StatusCode)
	}
	var envelope struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(res.Body).Decode(&envelope); err != nil {
		return Candidate{}, err
	}
	if len(envelope.Choices) == 0 {
		return Candidate{}, domain.ErrInvalid
	}
	return Parse([]byte(envelope.Choices[0].Message.Content))
}
