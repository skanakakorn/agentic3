package main

import (
	"context"
	"encoding/json"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/sashabaranov/go-openai"
)

// ClassificationResult holds the result of intent classification
type ClassificationResult struct {
	Intent     string                 `json:"intent"`
	Slots      map[string]interface{} `json:"slots"`
	Confidence float64                `json:"confidence"`
}

const classificationPrompt = `You are an intent classifier for a banking assistant.

Classify the user message into one of these intents:
- CHECK_BALANCE: User wants to know their account balance
- TRANSFER_MONEY: User wants to send/transfer money to someone

Also extract any slots:
- amount: The transfer amount (number)
- payee: The recipient name or nickname (string)

User message: "%s"

Respond in JSON only, no other text:
{"intent": "CHECK_BALANCE" or "TRANSFER_MONEY", "slots": {"amount": <number or null>, "payee": <string or null>}, "confidence": <0.0-1.0>}`

// Classifier handles intent classification using LLM
type Classifier struct {
	client *openai.Client
}

// NewClassifier creates a new classifier
func NewClassifier() *Classifier {
	apiKey := os.Getenv("OPENAI_API_KEY")
	var client *openai.Client
	if apiKey != "" {
		client = openai.NewClient(apiKey)
	}
	return &Classifier{client: client}
}

// Classify classifies a user message
func (c *Classifier) Classify(message string) (*ClassificationResult, error) {
	// If no OpenAI client, use fallback
	if c.client == nil {
		return c.fallbackClassify(message), nil
	}

	resp, err := c.client.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{
			Model: "gpt-4.1-nano",
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleUser,
					Content: strings.ReplaceAll(classificationPrompt, "%s", message),
				},
			},
			Temperature: 0.1,
		},
	)

	if err != nil {
		// Fallback on error
		return c.fallbackClassify(message), nil
	}

	if len(resp.Choices) == 0 {
		return c.fallbackClassify(message), nil
	}

	content := resp.Choices[0].Message.Content
	var result ClassificationResult
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return c.fallbackClassify(message), nil
	}

	return &result, nil
}

// fallbackClassify provides basic classification without LLM
func (c *Classifier) fallbackClassify(message string) *ClassificationResult {
	lower := strings.ToLower(message)
	result := &ClassificationResult{
		Slots:      make(map[string]interface{}),
		Confidence: 0.8,
	}

	// Check for balance intent
	if strings.Contains(lower, "balance") || strings.Contains(lower, "how much") {
		result.Intent = "CHECK_BALANCE"
		return result
	}

	// Default to transfer
	result.Intent = "TRANSFER_MONEY"

	// Extract amount
	amountRe := regexp.MustCompile(`(\d+(?:\.\d+)?)\s*(?:baht|฿)?`)
	if match := amountRe.FindStringSubmatch(lower); len(match) > 1 {
		if amount, err := strconv.ParseFloat(match[1], 64); err == nil {
			result.Slots["amount"] = amount
		}
	}

	// Extract common payees
	payees := []string{"mom", "dad", "john smith", "john"}
	for _, payee := range payees {
		if strings.Contains(lower, payee) {
			result.Slots["payee"] = payee
			break
		}
	}

	return result
}

