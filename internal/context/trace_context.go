package context

import "context"

const TraceID string = "trace_id"

func WriteTraceID(parent context.Context, uuid string) context.Context {
	if parent == nil {
		parent = context.Background()
	}
	return context.WithValue(parent, TraceID, uuid)
}

func ReadTraceID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v := ctx.Value(TraceID); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
