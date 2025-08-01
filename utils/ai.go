package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

func SummarizeText(input string) string {
	// Step 1: Build the API request payload
	payload := map[string]interface{}{
		"model": "mistralai/mistral-7b-instruct",
		"messages": []map[string]string{
			{"role": "user", "content": "Summarize this: " + input},
		},
	}

	// Step 2: Convert payload to JSON
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return "Error encoding JSON: " + err.Error()
	}

	// Step 3: Create HTTP POST request
	req, _ := http.NewRequest("POST", "https://openrouter.ai/api/v1/chat/completions", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return "Error creating request: " + err.Error()
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer " + os.Getenv("OPENROUTER_API_KEY"))
	req.Header.Set("HTTP-Referer", "https://github.com/PROTOMAC1/pdf-summary-api")
	req.Header.Set("X-Title", "PDF Summarizer")             

	// Step 4: Send the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "Failed to contact OpenAI: " + err.Error()
	}
	defer resp.Body.Close()

	// Step 5: Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "Error reading response: " + err.Error()
	}

	// ✅ Now we can print the body (after it's defined)
	fmt.Println("OpenAI Response:", string(body))

	// Step 6: Extract the summary from the response
	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	err = json.Unmarshal(body, &result)
	if err != nil {
		return "Failed to parse response: " + err.Error()
	}

	if len(result.Choices) == 0 {
		return "No response from OpenAI"
	}

	return result.Choices[0].Message.Content
}
