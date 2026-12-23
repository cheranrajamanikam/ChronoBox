package proxy

import (
	"encoding/json"
	"strings"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// NormalizedStreamSummary unifies SSE output from OpenAI, Anthropic, and Gemini streams.
type NormalizedStreamSummary struct {
	Provider     string   `json:"provider"`
	Model        string   `json:"model,omitempty"`
	Text         string   `json:"text"`
	ToolCalls    []string `json:"tool_calls,omitempty"`
	FinishReason string   `json:"finish_reason,omitempty"`
	InputTokens  int      `json:"input_tokens"`
	OutputTokens int      `json:"output_tokens"`
}

// ParseAnthropicSSE reduces recorded Anthropic Messages SSE frames into a NormalizedStreamSummary.
func ParseAnthropicSSE(frames []types.SSEFrame) NormalizedStreamSummary {
	out := NormalizedStreamSummary{Provider: "anthropic"}
	var text strings.Builder
	var curTool string
	var curArgs strings.Builder

	flushTool := func() {
		if curTool != "" {
			out.ToolCalls = append(out.ToolCalls, curTool+":"+curArgs.String())
			curTool = ""
			curArgs.Reset()
		}
	}

	for _, f := range frames {
		if f.Data == "" {
			continue
		}
		var ev struct {
			Type    string `json:"type"`
			Message struct {
				Model string `json:"model"`
				Usage struct {
					InputTokens  int `json:"input_tokens"`
					OutputTokens int `json:"output_tokens"`
				} `json:"usage"`
			} `json:"message"`
			ContentBlock struct {
				Type string `json:"type"`
				Name string `json:"name"`
			} `json:"content_block"`
			Delta struct {
				Type        string `json:"type"`
				Text        string `json:"text"`
				PartialJSON string `json:"partial_json"`
				StopReason  string `json:"stop_reason"`
			} `json:"delta"`
			Usage struct {
				OutputTokens int `json:"output_tokens"`
			} `json:"usage"`
		}
		if err := json.Unmarshal([]byte(f.Data), &ev); err != nil {
			continue
		}
		switch ev.Type {
		case "message_start":
			out.Model = ev.Message.Model
			if ev.Message.Usage.InputTokens > 0 {
				out.InputTokens = ev.Message.Usage.InputTokens
			}
		case "content_block_start":
			if ev.ContentBlock.Type == "tool_use" {
				flushTool()
				curTool = ev.ContentBlock.Name
			}
		case "content_block_delta":
			if ev.Delta.Type == "text_delta" {
				text.WriteString(ev.Delta.Text)
			} else if ev.Delta.Type == "input_json_delta" {
				curArgs.WriteString(ev.Delta.PartialJSON)
			}
		case "content_block_stop":
			flushTool()
		case "message_delta":
			if ev.Delta.StopReason != "" {
				out.FinishReason = ev.Delta.StopReason
			}
			if ev.Usage.OutputTokens > 0 {
				out.OutputTokens = ev.Usage.OutputTokens
			}
		}
	}
	flushTool()
	out.Text = text.String()
	return out
}

// ParseGeminiSSE reduces recorded Gemini streamGenerateContent SSE frames into a NormalizedStreamSummary.
func ParseGeminiSSE(frames []types.SSEFrame) NormalizedStreamSummary {
	out := NormalizedStreamSummary{Provider: "gemini"}
	var text strings.Builder

	for _, f := range frames {
		if f.Data == "" || f.Data == "[DONE]" {
			continue
		}
		var chunk struct {
			ModelVersion string `json:"modelVersion"`
			Candidates   []struct {
				Content struct {
					Parts []struct {
						Text         string `json:"text"`
						FunctionCall *struct {
							Name string         `json:"name"`
							Args map[string]any `json:"args"`
						} `json:"functionCall"`
					} `json:"parts"`
				} `json:"content"`
				FinishReason string `json:"finishReason"`
			} `json:"candidates"`
			UsageMetadata struct {
				PromptTokenCount     int `json:"promptTokenCount"`
				CandidatesTokenCount int `json:"candidatesTokenCount"`
			} `json:"usageMetadata"`
		}
		if err := json.Unmarshal([]byte(f.Data), &chunk); err != nil {
			continue
		}
		if chunk.ModelVersion != "" && out.Model == "" {
			out.Model = chunk.ModelVersion
		}
		if chunk.UsageMetadata.PromptTokenCount > 0 {
			out.InputTokens = chunk.UsageMetadata.PromptTokenCount
		}
		if chunk.UsageMetadata.CandidatesTokenCount > 0 {
			out.OutputTokens = chunk.UsageMetadata.CandidatesTokenCount
		}
		for _, cand := range chunk.Candidates {
			for _, part := range cand.Content.Parts {
				if part.Text != "" {
					text.WriteString(part.Text)
				}
				if part.FunctionCall != nil && part.FunctionCall.Name != "" {
					ab, _ := json.Marshal(part.FunctionCall.Args)
					out.ToolCalls = append(out.ToolCalls, part.FunctionCall.Name+":"+string(ab))
				}
			}
			if cand.FinishReason != "" {
				out.FinishReason = strings.ToLower(cand.FinishReason)
			}
		}
	}
	out.Text = text.String()
	return out
}
