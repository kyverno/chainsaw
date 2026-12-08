package operations

import (
	"context"

	"github.com/kyverno/chainsaw/pkg/apis"
	"github.com/kyverno/chainsaw/pkg/engine/bindings"
	"github.com/kyverno/chainsaw/pkg/model"
)

func RegisterWarningsInBindings(ctx context.Context, tc apis.Bindings) apis.Bindings {
	collector := model.WarningCollectorFromContext(ctx)
	if collector != nil {
		tc = bindings.RegisterBinding(tc, "warnings", collector.Warnings())
	}
	return tc
}

func ResetWarnings(ctx context.Context) context.Context {
	return model.ContextWithWarningCollector(ctx, model.NewWarningCollector())
}

func ClearWarnings(ctx context.Context) context.Context {
	return model.ContextWithWarningCollector(ctx, nil)
}
