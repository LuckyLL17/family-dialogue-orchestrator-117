package ai

import (
	"encoding/json"
	"f/internal/domain"
	"fmt"
)

type Candidate = struct {
	Theme       string   `json:"theme"`
	Title       string   `json:"title"`
	Background  string   `json:"background"`
	Prompt      string   `json:"prompt"`
	Directions  []string `json:"directions"`
	Sensitivity int      `json:"sensitivity"`
}

func Parse(raw []byte) (Candidate, error) {
	var c Candidate
	if err := json.Unmarshal(raw, &c); err != nil {
		return c, fmt.Errorf("parse AI response: %w", err)
	}
	if c.Title == "" || c.Prompt == "" {
		return c, domain.ErrInvalid
	}
	if len(c.Directions) == 0 {
		c.Directions = []string{"先说一个具体片段，再邀请另一位成员补充"}
	}
	return c, nil
}
