package loggergo

import (
	"context"
	"log/slog"
	"strings"
)

// redactedValue replaces the value of a redacted attribute.
const redactedValue = "[REDACTED]"

// redactHandler hides the values of attributes whose key is in a fixed set. Keys match without
// regard to case, at any depth of a group, and for attributes from With and from the record.
//
// shortcut: it matches attribute keys only. A secret inside the message text or inside an error
// string is not found. Upgrade to value scanning if that becomes a real leak.
type redactHandler struct {
	next slog.Handler
	keys map[string]struct{}
}

func newRedactHandler(next slog.Handler, keys []string) slog.Handler {
	set := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		set[strings.ToLower(key)] = struct{}{}
	}

	return &redactHandler{next: next, keys: set}
}

func (h *redactHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h *redactHandler) Handle(ctx context.Context, record slog.Record) error {
	redacted := slog.NewRecord(record.Time, record.Level, record.Message, record.PC)
	record.Attrs(func(attr slog.Attr) bool {
		redacted.AddAttrs(h.redact(attr))
		return true
	})

	return h.next.Handle(ctx, redacted)
}

func (h *redactHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	redacted := make([]slog.Attr, len(attrs))
	for i, attr := range attrs {
		redacted[i] = h.redact(attr)
	}

	return &redactHandler{next: h.next.WithAttrs(redacted), keys: h.keys}
}

func (h *redactHandler) WithGroup(name string) slog.Handler {
	return &redactHandler{next: h.next.WithGroup(name), keys: h.keys}
}

func (h *redactHandler) redact(attr slog.Attr) slog.Attr {
	if _, hidden := h.keys[strings.ToLower(attr.Key)]; hidden {
		return slog.String(attr.Key, redactedValue)
	}

	value := attr.Value.Resolve()
	if value.Kind() != slog.KindGroup {
		return attr
	}

	members := value.Group()
	redacted := make([]slog.Attr, len(members))
	for i, member := range members {
		redacted[i] = h.redact(member)
	}

	return slog.Attr{Key: attr.Key, Value: slog.GroupValue(redacted...)}
}
