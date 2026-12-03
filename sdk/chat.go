package sdk

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// ChatRequestParams represents the parameters for the Chat/ChatStream method of MistralClient.
type ChatRequestParams struct {
	NullWatermarking  bool     `json:"-"`
	Watermarking      *bool    `json:"watermarking,omitempty"`
	MinTokens         *int     `json:"min_tokens,omitempty"`
	RepetitionPenalty *float64 `json:"repetition_penalty,omitempty"`
	TopK              *int     `json:"top_k,omitempty"`
	Logprobs          *bool    `json:"logprobs,omitempty"`
	TopLogprobs       *int     `json:"top_logprobs,omitempty"`
	PromptLogprobs    *bool    `json:"prompt_logprobs,omitempty"`
	TopPromptLogprobs *int     `json:"top_prompt_logprobs,omitempty"`

	// Sampling parameters
	Temperature *float64 `json:"temperature,omitempty"` // The temperature to use for sampling, between 0.0 and 0.7. Higher values make output more random.
	TopP        *float64 `json:"top_p,omitempty"`       // Nucleus sampling parameter. We recommend altering this or Temperature but not both.
	RandomSeed  *int     `json:"random_seed,omitempty"` // Seed for deterministic results

	// Token limits
	MaxTokens *int `json:"max_tokens,omitempty"` // Maximum tokens to generate

	// Stop sequences
	Stop any `json:"stop,omitempty"` // Stop generation if this token, or one of these tokens, is detected

	// Response format
	ResponseFormat any `json:"response_format,omitempty"` // ResponseFormat string or a full response_format object

	// Tools and function calling
	Tools             any   `json:"tools,omitempty"`               // Available tools for the model
	ToolChoice        any   `json:"tool_choice,omitempty"`         // How to select tools (auto, any, none, or specific tool)
	ParallelToolCalls *bool `json:"parallel_tool_calls,omitempty"` // Whether to enable parallel tool calls

	// Penalties for repetition
	PresencePenalty  *float64 `json:"presence_penalty,omitempty"`  // Penalize repetition of words/phrases
	FrequencyPenalty *float64 `json:"frequency_penalty,omitempty"` // Penalize based on frequency

	// Multiple completions
	N *int `json:"n,omitempty"` // Number of completions to return

	// Advanced features
	Prediction *Prediction        `json:"prediction,omitempty"`  // Speculative decoding prediction
	PromptMode *MistralPromptMode `json:"prompt_mode,omitempty"` // Prompt mode (e.g., "reasoning")
	SafePrompt *bool              `json:"safe_prompt,omitempty"` // Inject safety prompt
	Metadata   map[string]any     `json:"metadata,omitempty"`    // Custom metadata (added in v1.10.0)

	// 2.4.9 chat request additions
	ReasoningEffort *ReasoningEffort      `json:"reasoning_effort,omitempty"`
	Guardrails      []GuardrailConfig     `json:"guardrails,omitempty"`
	PromptCacheKey  *string               `json:"prompt_cache_key,omitempty"`
	ServiceTier     *RequestedServiceTier `json:"service_tier,omitempty"`
}

// NewChatRequestParams creates a new ChatRequestParams with sensible defaults
func NewChatRequestParams() *ChatRequestParams {
	return &ChatRequestParams{}
}

// ChatCompletionResponseChoice represents a choice in the chat completion response.
type ChatCompletionResponseChoice struct {
	PromptLogprobs *ChatCompletionResponseChoiceLogprobs `json:"prompt_logprobs,omitempty"`
	Messages       []DeltaMessage                        `json:"messages,omitempty"`
	Logprobs       *ChatCompletionResponseChoiceLogprobs `json:"logprobs,omitempty"`
	Index          int                                   `json:"index"`
	Message        ChatMessage                           `json:"message"`
	FinishReason   FinishReason                          `json:"finish_reason,omitempty"`
}

// ChatCompletionResponseChoice represents a choice in the chat completion response.
type ChatCompletionResponseChoiceStream struct {
	PromptLogprobs *ChatCompletionResponseChoiceLogprobs `json:"prompt_logprobs,omitempty"`
	Logprobs       *ChatCompletionResponseChoiceLogprobs `json:"logprobs,omitempty"`
	Index          int                                   `json:"index"`
	Delta          DeltaMessage                          `json:"delta"`
	FinishReason   FinishReason                          `json:"finish_reason,omitempty"`
}

// ChatCompletionResponse represents the response from the chat completion endpoint.
type ChatCompletionResponse struct {
	ID      string                         `json:"id"`
	Object  string                         `json:"object"`
	Created int                            `json:"created"`
	Model   string                         `json:"model"`
	Choices []ChatCompletionResponseChoice `json:"choices"`
	Usage   UsageInfo                      `json:"usage"`
}

// ChatCompletionStreamResponse represents the streamed response from the chat completion endpoint.
type ChatCompletionStreamResponse struct {
	ID      string                               `json:"id"`
	Model   string                               `json:"model"`
	Choices []ChatCompletionResponseChoiceStream `json:"choices"`
	Created int                                  `json:"created,omitempty"`
	Object  string                               `json:"object,omitempty"`
	Usage   UsageInfo                            `json:"usage,omitempty"`
	Error   error                                `json:"error,omitempty"`
}

// UsageInfo represents the usage information of a response.
type UsageInfo struct {
	CompletionTokensDetails *CompletionTokensDetails `json:"completion_tokens_details,omitempty"`
	PromptTokens            int                      `json:"prompt_tokens"`
	TotalTokens             int                      `json:"total_tokens"`
	CompletionTokens        int                      `json:"completion_tokens,omitempty"`
	PromptAudioSeconds      *int                     `json:"prompt_audio_seconds,omitempty"`
	ServiceTier             *string                  `json:"service_tier,omitempty"`
	PromptTokensDetails     *PromptTokensDetails     `json:"prompt_tokens_details,omitempty"`
}

func (c *MistralClient) Chat(model string, messages []ChatMessage, params *ChatRequestParams) (*ChatCompletionResponse, error) {
	if params == nil {
		params = NewChatRequestParams()
	}
	if err := validateCompletionTools(params.Tools); err != nil {
		return nil, err
	}

	requestData := map[string]interface{}{
		"model":    model,
		"messages": messages,
	}

	// Add optional parameters only if set
	if params.Temperature != nil {
		requestData["temperature"] = *params.Temperature
	}
	if params.TopP != nil {
		requestData["top_p"] = *params.TopP
	}
	if params.RandomSeed != nil {
		requestData["random_seed"] = *params.RandomSeed
	}
	if params.MaxTokens != nil {
		requestData["max_tokens"] = *params.MaxTokens
	}
	if params.MinTokens != nil {
		requestData["min_tokens"] = *params.MinTokens
	}
	if params.Stop != nil {
		requestData["stop"] = params.Stop
	}
	if params.Metadata != nil {
		requestData["metadata"] = params.Metadata
	}
	if params.SafePrompt != nil {
		requestData["safe_prompt"] = *params.SafePrompt
	}
	if params.PresencePenalty != nil {
		requestData["presence_penalty"] = *params.PresencePenalty
	}
	if params.MinTokens != nil {
		requestData["min_tokens"] = *params.MinTokens
	}
	if params.RepetitionPenalty != nil {
		requestData["repetition_penalty"] = *params.RepetitionPenalty
	}
	if params.TopK != nil {
		requestData["top_k"] = *params.TopK
	}
	if params.Logprobs != nil {
		requestData["logprobs"] = *params.Logprobs
	}
	if params.TopLogprobs != nil {
		requestData["top_logprobs"] = *params.TopLogprobs
	}
	if params.PromptLogprobs != nil {
		requestData["prompt_logprobs"] = *params.PromptLogprobs
	}
	if params.TopPromptLogprobs != nil {
		requestData["top_prompt_logprobs"] = *params.TopPromptLogprobs
	}
	if params.FrequencyPenalty != nil {
		requestData["frequency_penalty"] = *params.FrequencyPenalty
	}
	if params.N != nil {
		requestData["n"] = *params.N
	}
	if params.Prediction != nil {
		requestData["prediction"] = params.Prediction
	}
	if params.PromptMode != nil {
		requestData["prompt_mode"] = *params.PromptMode
	}
	if params.ParallelToolCalls != nil {
		requestData["parallel_tool_calls"] = *params.ParallelToolCalls
	}
	if params.Tools != nil {
		requestData["tools"] = params.Tools
	}
	if params.ToolChoice != nil {
		requestData["tool_choice"] = params.ToolChoice
	}
	if params.ResponseFormat != nil {
		requestData["response_format"] = responseFormatPayload(params.ResponseFormat)
	}
	if params.ReasoningEffort != nil {
		requestData["reasoning_effort"] = *params.ReasoningEffort
	}
	if params.Guardrails != nil {
		requestData["guardrails"] = params.Guardrails
	}
	if params.PromptCacheKey != nil {
		requestData["prompt_cache_key"] = *params.PromptCacheKey
	}
	if params.NullWatermarking {
		requestData["watermarking"] = nil
	} else if params.Watermarking != nil {
		requestData["watermarking"] = *params.Watermarking
	}
	if params.ServiceTier != nil {
		requestData["service_tier"] = *params.ServiceTier
	}

	response, err := c.request(http.MethodPost, requestData, "v1/chat/completions", false, nil)
	if err != nil {
		return nil, err
	}

	respData, ok := response.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid response type: %T", response)
	}

	var chatResponse ChatCompletionResponse
	err = mapToStruct(respData, &chatResponse)
	if err != nil {
		return nil, err
	}

	return &chatResponse, nil
}

// ChatStream sends a chat message and returns a channel to receive streaming responses.
func (c *MistralClient) ChatStream(model string, messages []ChatMessage, params *ChatRequestParams) (<-chan ChatCompletionStreamResponse, error) {
	if params == nil {
		params = NewChatRequestParams()
	}
	if err := validateCompletionTools(params.Tools); err != nil {
		return nil, err
	}

	var responseChannel <-chan ChatCompletionStreamResponse

	requestData := map[string]interface{}{
		"model":    model,
		"messages": messages,
		"stream":   true,
	}

	// Add optional parameters only if set
	if params.Temperature != nil {
		requestData["temperature"] = *params.Temperature
	}
	if params.TopP != nil {
		requestData["top_p"] = *params.TopP
	}
	if params.RandomSeed != nil {
		requestData["random_seed"] = *params.RandomSeed
	}
	if params.MaxTokens != nil {
		requestData["max_tokens"] = *params.MaxTokens
	}
	if params.MinTokens != nil {
		requestData["min_tokens"] = *params.MinTokens
	}
	if params.Stop != nil {
		requestData["stop"] = params.Stop
	}
	if params.Metadata != nil {
		requestData["metadata"] = params.Metadata
	}
	if params.SafePrompt != nil {
		requestData["safe_prompt"] = *params.SafePrompt
	}
	if params.PresencePenalty != nil {
		requestData["presence_penalty"] = *params.PresencePenalty
	}
	if params.MinTokens != nil {
		requestData["min_tokens"] = *params.MinTokens
	}
	if params.RepetitionPenalty != nil {
		requestData["repetition_penalty"] = *params.RepetitionPenalty
	}
	if params.TopK != nil {
		requestData["top_k"] = *params.TopK
	}
	if params.Logprobs != nil {
		requestData["logprobs"] = *params.Logprobs
	}
	if params.TopLogprobs != nil {
		requestData["top_logprobs"] = *params.TopLogprobs
	}
	if params.PromptLogprobs != nil {
		requestData["prompt_logprobs"] = *params.PromptLogprobs
	}
	if params.TopPromptLogprobs != nil {
		requestData["top_prompt_logprobs"] = *params.TopPromptLogprobs
	}
	if params.FrequencyPenalty != nil {
		requestData["frequency_penalty"] = *params.FrequencyPenalty
	}
	if params.N != nil {
		requestData["n"] = *params.N
	}
	if params.Prediction != nil {
		requestData["prediction"] = params.Prediction
	}
	if params.PromptMode != nil {
		requestData["prompt_mode"] = *params.PromptMode
	}
	if params.ParallelToolCalls != nil {
		requestData["parallel_tool_calls"] = *params.ParallelToolCalls
	}
	if params.Tools != nil {
		requestData["tools"] = params.Tools
	}
	if params.ToolChoice != nil {
		requestData["tool_choice"] = params.ToolChoice
	}
	if params.ResponseFormat != nil {
		requestData["response_format"] = responseFormatPayload(params.ResponseFormat)
	}
	if params.ReasoningEffort != nil {
		requestData["reasoning_effort"] = *params.ReasoningEffort
	}
	if params.Guardrails != nil {
		requestData["guardrails"] = params.Guardrails
	}
	if params.PromptCacheKey != nil {
		requestData["prompt_cache_key"] = *params.PromptCacheKey
	}
	if params.NullWatermarking {
		requestData["watermarking"] = nil
	} else if params.Watermarking != nil {
		requestData["watermarking"] = *params.Watermarking
	}
	if params.ServiceTier != nil {
		requestData["service_tier"] = *params.ServiceTier
	}

	response, err := c.request(http.MethodPost, requestData, "v1/chat/completions", true, nil)
	if err != nil {
		return nil, err
	}

	respBody, ok := response.(io.ReadCloser)
	if !ok {
		return nil, fmt.Errorf("invalid response type: %T", response)
	}

	// Execute the HTTP request in a separate goroutine.
	responseChannel = streamJSON(c.requestContext(), respBody, func(err error) ChatCompletionStreamResponse { return ChatCompletionStreamResponse{Error: err} })

	// Return the response channel.
	return responseChannel, nil
}

// mapToStruct is a helper function to convert a map to a struct.
func mapToStruct(m map[string]interface{}, s interface{}) error {
	jsonData, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return json.Unmarshal(jsonData, s)
}

func responseFormatPayload(format any) any {
	switch typed := format.(type) {
	case ResponseFormat:
		return map[string]any{"type": typed}
	case string:
		return map[string]any{"type": typed}
	default:
		return format
	}
}
