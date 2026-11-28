package hermes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/defos-ai/commander-browser-agent/browser/contracts"
	"github.com/defos-ai/commander-browser-agent/internal/sensitive"
)

const modelCheckTool = "check_browser_connection"

// CheckModel verifies access and a single Chat Completions tool call. It
// discards the completion without dispatching the call or starting a browser.
func CheckModel(ctx context.Context, model contracts.ModelConfig) (checkErr error) {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	values := sensitive.New()
	defer values.Clear()
	protected := sensitive.WithValues(ctx, values)
	if sensitive.Remember(protected, model.APIKey) != nil {
		return contracts.ErrModelRequestPolicy
	}
	if sensitive.HasValues(ctx) && sensitive.Remember(ctx, model.APIKey) != nil {
		return contracts.ErrModelRequestPolicy
	}
	redact := func(text string) string { return sensitive.Redact(protected, sensitive.Redact(ctx, text)) }
	if redact(model.Endpoint) != model.Endpoint || redact(model.Model) != model.Model {
		return contracts.ErrModelRequestPolicy
	}
	bounded, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	transport, err := startModelTransport(bounded, Request{Provider: model.Provider, Model: model.Model,
		Endpoint: model.Endpoint, APIKey: model.APIKey, MaxIterations: 1, MaxTokens: 128, TimeoutSeconds: 20}, redact)
	if err != nil {
		return contracts.ErrModelRequestPolicy
	}
	defer func() {
		closeErr := transport.Close()
		if ctx.Err() != nil {
			checkErr = ctx.Err()
		} else if bounded.Err() != nil {
			checkErr = contracts.ErrModelUnavailable
		}
		if closeErr != nil {
			checkErr = errors.Join(checkErr, contracts.ErrModelUnavailable, ErrUncertain)
		}
	}()
	allowance := "max_tokens"
	if model.Provider == "openai" || modelUsesCompletionTokens(model.Model) {
		allowance = "max_completion_tokens"
	}
	body, err := json.Marshal(map[string]any{
		"model": model.Model, "stream": false, allowance: 128,
		"messages": []any{map[string]string{"role": "user", "content": "Call " + modelCheckTool + " once with no arguments to confirm the connection."}},
		"tools": []any{map[string]any{"type": "function", "function": map[string]any{
			"name": modelCheckTool, "description": "Confirm the browser model connection.",
			"parameters": map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false},
		}}},
	})
	if err != nil {
		return contracts.ErrModelRequestPolicy
	}
	defer clear(body)
	input := &modelBody{reader: bytes.NewReader(body), closed: make(chan struct{})}
	request, err := http.NewRequestWithContext(bounded, http.MethodPost, transport.baseURL+"/chat/completions", input)
	if err != nil {
		_ = input.Close()
		return contracts.ErrModelRequestPolicy
	}
	request.Header.Set("Authorization", "Bearer "+string(transport.token))
	request.Header.Set("Content-Type", "application/json")
	localHTTP := &http.Transport{DisableKeepAlives: true, DisableCompression: true}
	defer localHTTP.CloseIdleConnections()
	client := &http.Client{Transport: localHTTP, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(request)
	defer func() { <-input.closed }()
	if err != nil {
		return contracts.ErrModelUnavailable
	}
	defer response.Body.Close()
	output, err := io.ReadAll(io.LimitReader(response.Body, modelResponseLimit+1))
	defer clear(output)
	if failure := transport.modelError(); failure != nil {
		return failure
	}
	if err != nil || len(output) > modelResponseLimit || response.StatusCode != http.StatusOK {
		return contracts.ErrModelResponse
	}
	return checkToolCompletion(output)
}

func checkToolCompletion(output []byte) error {
	var completion struct {
		Choices []struct {
			FinishReason string `json:"finish_reason"`
			Message      struct {
				Role      string `json:"role"`
				ToolCalls []struct {
					ID       string `json:"id"`
					Type     string `json:"type"`
					Function struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					} `json:"function"`
				} `json:"tool_calls"`
			} `json:"message"`
		} `json:"choices"`
	}
	if json.Unmarshal(output, &completion) != nil || len(completion.Choices) != 1 {
		return contracts.ErrModelResponse
	}
	choice := completion.Choices[0]
	if choice.Message.Role != "assistant" {
		return contracts.ErrModelResponse
	}
	switch choice.FinishReason {
	case "stop", "length", "content_filter", "function_call":
		// The endpoint returned a completion but did not demonstrate the
		// modern tool-call protocol used by the native browser.
		return contracts.ErrModelRequestRejected
	case "tool_calls":
	default:
		return contracts.ErrModelResponse
	}
	calls := choice.Message.ToolCalls
	if len(calls) == 0 {
		return contracts.ErrModelResponse
	}
	if len(calls) != 1 {
		return contracts.ErrModelRequestRejected
	}
	call := calls[0]
	var args map[string]json.RawMessage
	if strings.TrimSpace(call.ID) == "" || call.Type != "function" || call.Function.Name == "" ||
		json.Unmarshal([]byte(call.Function.Arguments), &args) != nil || args == nil {
		return contracts.ErrModelResponse
	}
	if call.Function.Name != modelCheckTool || len(args) != 0 {
		return contracts.ErrModelRequestRejected
	}
	return nil
}

// Mirror the pinned Hermes fallback for the Other wire profile. The private
// proxy hides the provider hostname from its SDK; no model ID is rewritten.
func modelUsesCompletionTokens(model string) bool {
	model = strings.ToLower(strings.TrimSpace(model))
	if index := strings.LastIndex(model, "/"); index >= 0 {
		model = model[index+1:]
	}
	for _, prefix := range []string{"gpt-4o", "gpt-4.1", "gpt-5", "o1", "o3", "o4"} {
		if strings.HasPrefix(model, prefix) {
			return true
		}
	}
	return false
}
