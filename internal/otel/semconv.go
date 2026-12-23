package otel

// 2026 OpenTelemetry gen_ai.* semantic convention attribute names.
const (
	// Core operation & provider identity
	AttrOperationName  = "gen_ai.operation.name"
	AttrProviderName   = "gen_ai.provider.name"
	AttrRequestModel   = "gen_ai.request.model"
	AttrResponseModel  = "gen_ai.response.model"
	AttrAgentName      = "gen_ai.agent.name"
	AttrAgentID        = "gen_ai.agent.id"
	AttrAgentDesc      = "gen_ai.agent.description"
	AttrConversationID = "gen_ai.conversation.id"

	// Tool execution & agent-as-a-tool transfer refinements (2026 spec)
	AttrToolName          = "gen_ai.tool.name"
	AttrToolType          = "gen_ai.tool.type"
	AttrToolCallID        = "gen_ai.tool.call.id"
	AttrToolCallArguments = "gen_ai.tool.call.arguments"
	AttrToolCallResult    = "gen_ai.tool.call.result"
	AttrToolDescription   = "gen_ai.tool.description"
	AttrTransferTarget    = "gen_ai.transfer.target.name"

	// Command-execution refinements on execute_tool spans
	AttrCommandName     = "gen_ai.tool.command.name"
	AttrCommandArgs     = "gen_ai.tool.command.args"
	AttrCommandCwd      = "gen_ai.tool.command.cwd"
	AttrCommandExitCode = "gen_ai.tool.command.exit_code"
	AttrCommandStdout   = "gen_ai.tool.command.stdout"
	AttrCommandStderr   = "gen_ai.tool.command.stderr"

	// Token usage & response metadata
	AttrUsageInputTokens  = "gen_ai.usage.input_tokens"
	AttrUsageOutputTokens = "gen_ai.usage.output_tokens"
	AttrFinishReasons     = "gen_ai.response.finish_reasons"
	AttrResponseID        = "gen_ai.response.id"
	AttrRequestTemp       = "gen_ai.request.temperature"
	AttrRequestMaxTokens  = "gen_ai.request.max_tokens"

	// Optional content capture attributes
	AttrSystemInstructions = "gen_ai.system_instructions"
	AttrInputMessages      = "gen_ai.input.messages"
	AttrOutputMessages     = "gen_ai.output.messages"

	// Exception event attributes
	AttrExceptionType       = "exception.type"
	AttrExceptionMessage    = "exception.message"
	AttrExceptionStacktrace = "exception.stacktrace"
	AttrExceptionEscaped    = "exception.escaped"
	AttrErrorType           = "error.type"
)

// Operation names defined by the 2026 gen_ai specification.
const (
	OpInvokeAgent = "invoke_agent"
	OpChat        = "chat"
	OpExecuteTool = "execute_tool"
	OpEmbeddings  = "embeddings"
	OpCreateAgent = "create_agent"
)

// Event names defined by the 2026 gen_ai specification.
const (
	EventToolException = "gen_ai.execute_tool.exception"
	EventException     = "exception"
	EventSystemMessage = "gen_ai.system.message"
	EventUserMessage   = "gen_ai.user.message"
	EventChoice        = "gen_ai.choice"
)

// Tool types.
const (
	ToolTypeFunction  = "function"
	ToolTypeCommand   = "command"
	ToolTypeAgent     = "agent"
	ToolTypeExtension = "extension"
	ToolTypeMCP       = "mcp"
)

// Histogram metric names defined by the 2026 gen_ai specification.
const (
	MetricClientOperationDuration = "gen_ai.client.operation.duration"
	MetricClientTokenUsage        = "gen_ai.client.token.usage"
	MetricExecuteToolDuration     = "gen_ai.execute_tool.duration"
	MetricDeliberationRatio       = "chronobox.agent.deliberation_ratio"
)

// Standard W3C trace propagation environment variable names.
const (
	EnvTraceParent = "TRACEPARENT"
	EnvBaggage     = "BAGGAGE"
)
