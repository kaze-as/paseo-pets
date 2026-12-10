package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

// callAPI 呼叫 OpenAI 格式的 /chat/completions。
func callAPI(api ChatAPI, system, prompt string) (string, error) {
	url := strings.TrimRight(api.URL, "/")
	if !strings.HasSuffix(url, "/chat/completions") {
		url += "/chat/completions"
	}
	body, _ := json.Marshal(map[string]any{
		"model": api.Model,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": prompt},
		},
	})

	ctx, cancel := context.WithTimeout(context.Background(), modelTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if api.Key != "" {
		req.Header.Set("Authorization", "Bearer "+api.Key)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)

	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if resp.StatusCode != http.StatusOK || json.Unmarshal(data, &out) != nil {
		return "", errors.New(resp.Status + "：" + clip(strings.TrimSpace(string(data)), 200))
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
