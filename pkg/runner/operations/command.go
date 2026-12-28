package operations

import (
	"context"

	"github.com/kyverno/chainsaw/pkg/apis/v1alpha1"
	"github.com/kyverno/chainsaw/pkg/engine/functions"
	opcommand "github.com/kyverno/chainsaw/pkg/engine/operations/command"
	"github.com/kyverno/chainsaw/pkg/engine/outputs"
	enginecontext "github.com/kyverno/chainsaw/pkg/runner/context"
	"github.com/kyverno/kyverno-json/pkg/core/compilers"
	"github.com/kyverno/kyverno-json/pkg/core/compilers/jp"
)

type commandAction struct {
	op v1alpha1.Command
}

func (o commandAction) Execute(ctx context.Context, tc enginecontext.TestContext) (outputs.Outputs, error) {
	ns := ""
	if namespacer := tc.Namespacer(); namespacer != nil {
		ns = namespacer.GetNamespace()
	}
	contextData := enginecontext.ContextData{
		Cluster:  o.op.Cluster,
		Clusters: o.op.Clusters,
		Timeouts: &v1alpha1.Timeouts{Exec: o.op.Timeout},
	}
	if tc, err := enginecontext.SetupContextAndBindings(tc, contextData, o.op.Bindings...); err != nil {
		return nil, err
	} else if config, _, err := tc.CurrentClusterClient(); err != nil {
		return nil, err
	} else {
		ctx, cancel := context.WithTimeout(ctx, tc.Timeouts().Exec)
		defer cancel()
		op := opcommand.New(
			commandCompilers(ctx, tc, o.op.PollInterval != nil),
			o.op,
			tc.BasePath(),
			ns,
			config,
		)
		return op.Exec(ctx, tc.Bindings())
	}
}

func commandCompilers(ctx context.Context, tc enginecontext.TestContext, polling bool) compilers.Compilers {
	c := tc.Compilers()
	if polling {
		scoped := jp.NewCompiler(jp.WithFunctionCaller(functions.PollingCaller(ctx)))
		if c.Default == c.Jp {
			c.Default = scoped
		}
		c.Jp = scoped
	}
	return c
}

func commandOperation(op v1alpha1.Command) Operation {
	return commandAction{
		op: op,
	}
}
