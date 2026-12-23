package otel

import (
	"sort"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// SpanNode wraps a normalized span with its children and computed aggregates.
type SpanNode struct {
	Span         types.Span  `json:"span"`
	Category     string      `json:"category"` // "invoke_agent" | "chat" | "execute_tool" | "other"
	InputTokens  int         `json:"input_tokens"`
	OutputTokens int         `json:"output_tokens"`
	TotalMS      float64     `json:"total_ms"`
	Children     []*SpanNode `json:"children,omitempty"`
}

// SpanTree is a normalized parent-child DAG of gen_ai.* spans.
type SpanTree struct {
	Roots          []*SpanNode          `json:"roots"`
	ByID           map[string]*SpanNode `json:"-"`
	InvokeAgents   []*SpanNode          `json:"-"`
	Chats          []*SpanNode          `json:"-"`
	ExecuteTools   []*SpanNode          `json:"-"`
	TotalInputTok  int                  `json:"total_input_tokens"`
	TotalOutputTok int                  `json:"total_output_tokens"`
}

// NormalizeSpans builds a sorted parent-child SpanTree and aggregates token counts.
func NormalizeSpans(spans []types.Span) *SpanTree {
	tree := &SpanTree{
		ByID: make(map[string]*SpanNode, len(spans)),
	}

	// First pass: create nodes and classify operations.
	for _, s := range spans {
		if s.OperationName == "" && s.Attributes != nil {
			if op, ok := s.Attributes[AttrOperationName].(string); ok {
				s.OperationName = op
			}
		}
		if s.DurationMS == 0 && !s.EndTime.IsZero() && !s.StartTime.IsZero() && s.EndTime.After(s.StartTime) {
			s.DurationMS = float64(s.EndTime.Sub(s.StartTime).Microseconds()) / 1000.0
		}
		inTok := attrInt(s.Attributes, AttrUsageInputTokens)
		outTok := attrInt(s.Attributes, AttrUsageOutputTokens)
		cat := classifyOperation(s.OperationName)

		node := &SpanNode{
			Span:         s,
			Category:     cat,
			InputTokens:  inTok,
			OutputTokens: outTok,
			TotalMS:      s.DurationMS,
		}
		tree.ByID[s.SpanID] = node
		tree.TotalInputTok += inTok
		tree.TotalOutputTok += outTok

		switch cat {
		case OpInvokeAgent:
			tree.InvokeAgents = append(tree.InvokeAgents, node)
		case OpChat:
			tree.Chats = append(tree.Chats, node)
		case OpExecuteTool:
			tree.ExecuteTools = append(tree.ExecuteTools, node)
		}
	}

	// Second pass: attach children to parents; orphans become roots.
	for _, node := range tree.ByID {
		pid := node.Span.ParentSpanID
		if pid != "" {
			if parent, ok := tree.ByID[pid]; ok && parent != node {
				parent.Children = append(parent.Children, node)
				continue
			}
		}
		tree.Roots = append(tree.Roots, node)
	}

	// Sort roots and children deterministically by start time, then step index, then span ID.
	sortNodes(tree.Roots)
	for _, node := range tree.ByID {
		sortNodes(node.Children)
	}

	return tree
}

func classifyOperation(op string) string {
	switch op {
	case OpInvokeAgent, OpCreateAgent:
		return OpInvokeAgent
	case OpChat:
		return OpChat
	case OpExecuteTool:
		return OpExecuteTool
	default:
		return "other"
	}
}

func sortNodes(nodes []*SpanNode) {
	sort.Slice(nodes, func(i, j int) bool {
		if !nodes[i].Span.StartTime.Equal(nodes[j].Span.StartTime) {
			return nodes[i].Span.StartTime.Before(nodes[j].Span.StartTime)
		}
		if nodes[i].Span.StepIndex != nodes[j].Span.StepIndex {
			return nodes[i].Span.StepIndex < nodes[j].Span.StepIndex
		}
		return nodes[i].Span.SpanID < nodes[j].Span.SpanID
	})
}
