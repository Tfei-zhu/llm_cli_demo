package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const defaultAPIURL = "https://open.bigmodel.cn/api/paas/v4/chat/completions"
const defaultModel = "glm-5.2"

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
}

type ChatResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage,omitempty"`
}

func main() {
	apiKey := firstEnv("ZAI_API_KEY", "GLM_API_KEY")
	if apiKey == "" {
		exitWithError(errors.New("缺少 API Key：请先设置环境变量 ZAI_API_KEY"))
	}

	prompt := strings.TrimSpace(strings.Join(os.Args[1:], " "))
	if prompt == "" {
		exitWithError(errors.New("缺少问题：用法示例 go run . \"你好，介绍一下你自己\""))
	}

	model := getenvDefault("GLM_MODEL", defaultModel)
	apiURL := getenvDefault("GLM_API_URL", defaultAPIURL)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	reply, usage, err := callGLM(ctx, apiURL, apiKey, model, prompt)
	if err != nil {
		exitWithError(err)
	}

	fmt.Println(reply)
	if usage != nil {
		fmt.Fprintf(os.Stderr, "\nTokens: prompt=%d completion=%d total=%d\n",
			usage.PromptTokens,
			usage.CompletionTokens,
			usage.TotalTokens,
		)
	}
}

func callGLM(ctx context.Context, apiURL, apiKey, model, prompt string) (string, *struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}, error) {
	reqBody := ChatRequest{
		Model: model,
		Messages: []Message{
			// messages 是对话上下文；第一步只发送一条用户消息。
			{Role: "user", Content: prompt},
		},
		Stream: false,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", nil, fmt.Errorf("JSON 序列化失败: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", nil, fmt.Errorf("创建 HTTP 请求失败: %w", err)
	}

	// Authorization 使用 Bearer Token，这是 OpenAI 兼容接口的常见鉴权方式。
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", nil, fmt.Errorf("调用 GLM API 失败: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", nil, fmt.Errorf("读取响应失败: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", nil, fmt.Errorf("GLM API 返回错误状态码 %d: %s", resp.StatusCode, string(respBytes))
	}

	var chatResp ChatResponse
	if err := json.Unmarshal(respBytes, &chatResp); err != nil {
		return "", nil, fmt.Errorf("JSON 反序列化失败: %w\n原始响应: %s", err, string(respBytes))
	}

	if len(chatResp.Choices) == 0 {
		return "", chatResp.Usage, fmt.Errorf("响应中没有 choices: %s", string(respBytes))
	}

	return chatResp.Choices[0].Message.Content, chatResp.Usage, nil
}

func firstEnv(keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			return value
		}
	}
	return ""
}

func getenvDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func exitWithError(err error) {
	fmt.Fprintln(os.Stderr, "错误:", err)
	os.Exit(1)
}
