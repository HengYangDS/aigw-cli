package domain

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

const inferenceProbeMaxTokens = 512
const inferenceProbePrompt = "Reply with exactly pong."

// ModelInferenceRequest constructs one capped, non-streaming request carrying
// the Route's exact upstream model. It does not read credentials or responses.
func ModelInferenceRequest(ctx context.Context, endpoint string, protocol EndpointProtocol, token, model string) (*http.Request, error) {
	if strings.TrimSpace(model) == "" {
		return nil, fmt.Errorf("inference probe requires an upstream model")
	}

	parsed, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("inference probe requires an absolute endpoint URL")
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/")

	var path string
	var body any
	switch protocol {
	case ProtocolAnthropic:
		path = "/v1/messages"
		if strings.HasSuffix(parsed.Path, "/v1") {
			path = "/messages"
		}
		body = struct {
			Model     string            `json:"model"`
			MaxTokens int               `json:"max_tokens"`
			Messages  []inferencePrompt `json:"messages"`
		}{Model: model, MaxTokens: inferenceProbeMaxTokens, Messages: []inferencePrompt{{Role: "user", Content: inferenceProbePrompt}}}
	case ProtocolResponses:
		path = "/responses"
		body = struct {
			Model           string `json:"model"`
			Input           string `json:"input"`
			MaxOutputTokens int    `json:"max_output_tokens"`
			Store           bool   `json:"store"`
		}{Model: model, Input: inferenceProbePrompt, MaxOutputTokens: inferenceProbeMaxTokens, Store: false}
	case ProtocolChat:
		path = "/chat/completions"
		body = struct {
			Model     string            `json:"model"`
			MaxTokens int               `json:"max_tokens"`
			Messages  []inferencePrompt `json:"messages"`
		}{Model: model, MaxTokens: inferenceProbeMaxTokens, Messages: []inferencePrompt{{Role: "user", Content: inferenceProbePrompt}}}
	default:
		return nil, fmt.Errorf("unsupported inference protocol %q", protocol)
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encode inference probe: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, parsed.JoinPath(path).String(), bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Content-Type", "application/json")
	authenticate(request, protocol, token)
	return request, nil
}

type inferencePrompt struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
