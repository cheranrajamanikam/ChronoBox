package chronoboxsdk

import (
	"context"
	"os/exec"

	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
)

type ctxKey struct{}

// WithTraceParent attaches a W3C TraceParent to ctx for downstream HTTP and sandbox calls.
func WithTraceParent(ctx context.Context, tp otel.TraceParent) context.Context {
	return context.WithValue(ctx, ctxKey{}, tp)
}

// TraceParentFromContext retrieves the active TraceParent from ctx, if present.
func TraceParentFromContext(ctx context.Context) (otel.TraceParent, bool) {
	if ctx == nil {
		return otel.TraceParent{}, false
	}
	tp, ok := ctx.Value(ctxKey{}).(otel.TraceParent)
	return tp, ok
}

// PropagateToCmd injects TRACEPARENT and optional BAGGAGE from ctx into cmd.Env.
func PropagateToCmd(ctx context.Context, cmd *exec.Cmd, bag otel.Baggage) {
	tp, ok := TraceParentFromContext(ctx)
	if !ok {
		return
	}
	cmd.Env = otel.InjectSandboxEnv(cmd.Env, tp, bag)
}
