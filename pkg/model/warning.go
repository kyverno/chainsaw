package model

import (
	"context"
	"sync"
)

type WarningCollector struct {
	mu       sync.Mutex
	warnings []map[string]any
}

func NewWarningCollector() *WarningCollector {
	return &WarningCollector{warnings: make([]map[string]any, 0)}
}

func (w *WarningCollector) Add(code int, agent string, text string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.warnings = append(w.warnings, map[string]any{"code": code, "agent": agent, "text": text})
}

func (w *WarningCollector) Warnings() []map[string]any {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make([]map[string]any, len(w.warnings))
	copy(out, w.warnings)
	return out
}

func (w *WarningCollector) Reset() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.warnings = make([]map[string]any, 0)
}

type warningCollectorKey struct{}

func ContextWithWarningCollector(ctx context.Context, collector *WarningCollector) context.Context {
	return context.WithValue(ctx, warningCollectorKey{}, collector)
}

func WarningCollectorFromContext(ctx context.Context) *WarningCollector {
	collector, _ := ctx.Value(warningCollectorKey{}).(*WarningCollector)
	return collector
}
