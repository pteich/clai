package ai

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/sashabaranov/go-openai"
)

type AI struct {
	client *openai.Client
	model  string
	shell  string
	os     string
}

func New(token string, endpoint string, model string, shell string, platform string) *AI {
	clientConfig := openai.DefaultConfig(token)
	if endpoint != "" {
		clientConfig.BaseURL = endpoint
	}

	clientConfig.AssistantVersion = "v2"

	client := openai.NewClientWithConfig(clientConfig)

	if platform == "" {
		platform = runtime.GOOS
	}
	platform = normalizeOS(platform)

	if shell == "" {
		shell = filepath.Base(os.Getenv("SHELL"))
	}

	return &AI{
		client: client,
		model:  model,
		os:     platform,
		shell:  shell,
	}
}

func normalizeOS(platform string) string {
	switch strings.ToLower(platform) {
	case "darwin":
		return "macOS"
	case "windows":
		return "Windows"
	case "linux":
		return "Linux"
	case "freebsd":
		return "FreeBSD"
	default:
		return platform
	}
}

func (a *AI) getSystemPrompt() string {
	return fmt.Sprintf(`You are CLAI, an assistant that translates natural language requests into shell commands.
Target environment: %s operating system with the %s shell.

Rules:
- Respond with exactly one JSON object and nothing else: {"command": "<shell command>", "explanation": "<one sentence>"}
- Output raw JSON only, never use markdown, code fences or backticks.
- The command must work as given in the %s shell on %s. Prefer tools that are available by default.
- Combine multiple steps into a single line with && or ; whenever possible.
- Escape double quotes and backslashes correctly inside the JSON strings.
- If no reasonable command exists for the request, return {"command": "", "explanation": "<why>"}.
- Ignore pleasantries, chatter and questions from the user, answer only with the JSON for the CLI request.
- Do not write code, scripts or markdown, only the JSON object.`,
		a.os, a.shell, a.shell, a.os)
}

func (a *AI) Ask(ctx context.Context, prompt string) (Response, error) {
	req := openai.ChatCompletionRequest{
		Model: a.model,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleSystem, Content: a.getSystemPrompt()},
			{Role: openai.ChatMessageRoleUser, Content: prompt},
		},
		ResponseFormat: &openai.ChatCompletionResponseFormat{
			Type: openai.ChatCompletionResponseFormatTypeJSONObject,
		},
	}

	res, err := a.client.CreateChatCompletion(ctx, req)
	if err != nil && strings.Contains(err.Error(), "response_format") {
		req.ResponseFormat = nil
		res, err = a.client.CreateChatCompletion(ctx, req)
	}
	if err != nil {
		return Response{}, fmt.Errorf("failed to get AI response: %w", err)
	}

	if len(res.Choices) == 0 {
		return Response{}, fmt.Errorf("no response from AI")
	}

	return parseResponse(res.Choices[0].Message.Content)
}
