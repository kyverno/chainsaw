package operations

import (
	"context"
	"net/http"
	"sync/atomic"

	"github.com/kyverno/chainsaw/pkg/apis/v1alpha1"
	"github.com/kyverno/chainsaw/pkg/client/simple"
	engine "github.com/kyverno/chainsaw/pkg/engine/operations"
	opcommand "github.com/kyverno/chainsaw/pkg/engine/operations/command"
	"github.com/kyverno/chainsaw/pkg/engine/outputs"
	enginecontext "github.com/kyverno/chainsaw/pkg/runner/context"
	"k8s.io/client-go/rest"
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
		op := opcommand.New(
			tc.Compilers(),
			o.op,
			tc.BasePath(),
			ns,
			config,
		)
		return executeCommand(ctx, tc, config, o.op.PollInterval != nil, op)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func executeCommand(ctx context.Context, tc enginecontext.TestContext, config *rest.Config, polling bool, op engine.Operation) (outputs.Outputs, error) {
	ctx, cancel := context.WithTimeout(ctx, tc.Timeouts().Exec)
	defer cancel()
	if polling && config != nil {
		// Kubernetes expression functions and API discovery can issue requests
		// without the operation context. Release it when the poll ends so later
		// steps can reuse a client or config exported through outputs.
		var active atomic.Pointer[context.Context]
		active.Store(&ctx)
		defer active.Store(nil)
		config = rest.CopyConfig(config)
		config.Wrap(func(next http.RoundTripper) http.RoundTripper {
			return roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if poll := active.Load(); poll != nil {
					req = req.WithContext(*poll)
				}
				return next.RoundTrip(req)
			})
		})
		if tc.IsClusterBinding("client") {
			client, err := simple.New(config)
			if err != nil {
				return nil, err
			}
			tc = tc.WithBinding("client", client)
		}
		if tc.IsClusterBinding("config") {
			tc = tc.WithBinding("config", config)
		}
	}
	return op.Exec(ctx, tc.Bindings())
}

func commandOperation(op v1alpha1.Command) Operation {
	return commandAction{
		op: op,
	}
}
