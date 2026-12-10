package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// callAPI 呼叫 OpenAI 格式的 /chat/completions。
func callAPI(api ChatAPI, system, prompt string) (string, error) {
	url := strings.TrimRight(strings.TrimSpace(api.URL), "/")
	if url == "" || strings.TrimSpace(api.Model) == "" {
		return "", errors.New("API 網址或模型沒有填")
	}
	if !strings.HasSuffix(url, "/chat/completions") {
		url += "/chat/completions"
	}
	type message struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	body, _ := json.Marshal(map[string]any{
		"model": strings.TrimSpace(api.Model),
		"messages": []message{
			{Role: "system", Content: system},
			{Role: "user", Content: prompt},
		},
	})

	ctx, cancel := context.WithTimeout(context.Background(), modelTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if key := strings.TrimSpace(api.Key); key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	jsonErr := json.Unmarshal(data, &out)
	if resp.StatusCode != http.StatusOK || out.Error != nil {
		msg := resp.Status
		if out.Error != nil && out.Error.Message != "" {
			msg += "：" + out.Error.Message
		} else if jsonErr != nil {
			msg += "：" + lastLine(string(data))
		}
		return "", errors.New(msg)
	}
	if jsonErr != nil {
		return "", fmt.Errorf("看不懂 API 的回應：%w", jsonErr)
	}
	if len(out.Choices) == 0 {
		return "", errors.New("模型沒有回話")
	}
	reply := strings.Trim(strings.TrimSpace(out.Choices[0].Message.Content), "「」\"")
	if reply == "" {
		return "", errors.New("模型沒有回話")
	}
	return reply, nil
}
