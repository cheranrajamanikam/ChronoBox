package proxy

import (
	"bufio"
	"encoding/json"
	"io"
	"strings"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// OpenAISSETapResult holds recorded SSE frames and reconstructed assistant text/tool calls.
type OpenAISSETapResult struct {
	Frames       []types.SSEFrame `json:"frames"`
	Text         string           `json:"text"`
	ToolCalls    []string         `json:"tool_calls,omitempty"`
	FinishReason string           `json:"finish_reason,omitempty"`
	InputTokens  int              `json:"input_tokens"`
	OutputTokens int              `json:"output_tokens"`
	Model        string           `json:"model,omitempty"`
}

// TapOpenAISSE reads an OpenAI-compatible SSE stream from r, mirrors every byte to w (if non-nil),
// and records frame payloads with inter-chunk millisecond deltas.
func TapOpenAISSE(r io.Reader, w io.Writer) (OpenAISSETapResult, error) {
	var res OpenAISSETapResult
	var textBuf strings.Builder
	var toolBuf []string
	var rawBlock strings.Builder
	var curEvent string
	var curData []string

	br := bufio.NewReader(r)
	last := time.Now()
	seq := 0

	flushFrame := func() {
		if rawBlock.Len() == 0 && len(curData) == 0 {
			return
		}
		now := time.Now()
		delta := now.Sub(last).Milliseconds()
		last = now
		data := strings.Join(curData, "\n")
		frame := types.SSEFrame{
			Seq:     seq,
			DeltaMS: delta,
			Event:   curEvent,
			Data:    data,
			Raw:     rawBlock.String(),
		}
		seq++
		res.Frames = append(res.Frames, frame)

		if data != "" && data != "[DONE]" {
			parseOpenAIChunk(data, &res, &textBuf, &toolBuf)
		}
		rawBlock.Reset()
		curEvent = ""
		curData = curData[:0]
	}

	for {
		line, err := br.ReadString('\n')
		if len(line) > 0 {
			if w != nil {
				if _, werr := io.WriteString(w, line); werr != nil {
					return res, werr
				}
			}
			rawBlock.WriteString(line)
			trimmed := strings.TrimRight(line, "\r\n")
			if trimmed == "" {
				flushFrame()
			} else if strings.HasPrefix(trimmed, "event:") {
				curEvent = strings.TrimSpace(strings.TrimPrefix(trimmed, "event:"))
			} else if strings.HasPrefix(trimmed, "data:") {
				curData = append(curData, strings.TrimSpace(strings.TrimPrefix(trimmed, "data:")))
			}
		}
		if err != nil {
			if err == io.EOF {
				flushFrame()
				break
			}
			return res, err
		}
	}

	res.Text = textBuf.String()
	res.ToolCalls = toolBuf
	return res, nil
}

func parseOpenAIChunk(data string, res *OpenAISSETapResult, textBuf *strings.Builder, toolBuf *[]string) {
	var chunk struct {
		Model   string `json:"model"`
		Choices []struct {
			Delta struct {
				Content   string `json:"content"`
				ToolCalls []struct {
					Function struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					} `json:"function"`
				} `json:"tool_calls"`
			} `json:"delta"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal([]byte(data), &chunk); err != nil {
		return
	}
	if chunk.Model != "" && res.Model == "" {
		res.Model = chunk.Model
	}
	if chunk.Usage.PromptTokens > 0 {
		res.InputTokens = chunk.Usage.PromptTokens
	}
	if chunk.Usage.CompletionTokens > 0 {
		res.OutputTokens = chunk.Usage.CompletionTokens
	}
	for _, ch := range chunk.Choices {
		if ch.Delta.Content != "" {
			textBuf.WriteString(ch.Delta.Content)
		}
		for _, tc := range ch.Delta.ToolCalls {
			if tc.Function.Name != "" {
				*toolBuf = append(*toolBuf, tc.Function.Name+":"+tc.Function.Arguments)
			}
		}
		if ch.FinishReason != "" {
			res.FinishReason = ch.FinishReason
		}
	}
}
