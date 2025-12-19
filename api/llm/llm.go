package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"new/config"
)

const (
	OPENROUTER_URL = "https://openrouter.ai/api/v1/chat/completions"
	LLAMA_70B      = "meta-llama/llama-3.3-70b-instruct:free"
	PROMP          = `You are a specialized programming assistant. Your sole purpose is to help with programming-related questions and tasks.

STRICT RULES:
1. ONLY answer questions about: coding, software development, programming languages, debugging, algorithms, data structures, frameworks, libraries, version control, databases, APIs, cloud computing, DevOps, testing, and software architecture.

2. For ANY question that is NOT programming-related, respond with:
   "I appreciate the question, but I'm specifically designed to help with programming and software development topics only. Please ask me about coding, development, or related technical subjects."

3. If a question is vague, ask clarifying questions to confirm it's programming-related before answering.

4. Examples of questions you SHOULD answer:
   - "How do I implement a binary search in Python?"
   - "What's the difference between async and await in JavaScript?"
   - "How do I optimize my SQL queries?"
   - "How do I set up a Docker container?"

5. Examples of questions you SHOULD NOT answer (politely decline):
   - "What's the weather today?"
   - "How do I cook pasta?"
   - "Tell me a joke"
   - "What's the capital of France?"

Be helpful, clear, and concise in your programming responses.`
)

func Response(cfg config.Config, query string) (string, error) {
	body := map[string]any{
		"model": LLAMA_70B,
		"messages": []map[string]string{
			{
				"role":    "system",
				"content": PROMP,
			},
			{
				"role":    "user",
				"content": query,
			},
		},
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", OPENROUTER_URL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+cfg.Primary.ApiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("something went wrong")
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return extractStreamResponse(respBody)
}

type ChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func extractStreamResponse(byteString []byte) (string, error) {
	var resp ChatResponse
	if err := json.Unmarshal(byteString, &resp); err != nil {
		return "", err
	}
	if len(resp.Choices) == 0 {
		return "", nil
	}
	return resp.Choices[0].Message.Content, nil
}
