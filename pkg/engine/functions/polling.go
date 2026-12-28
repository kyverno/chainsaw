package functions

import (
	"context"
	"net/http"
	"slices"

	"github.com/jmespath-community/go-jmespath/pkg/interpreter"
	"github.com/kyverno/chainsaw/pkg/client"
	"github.com/kyverno/chainsaw/pkg/client/simple"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/transport"
)

type clusterClient struct {
	client.Client
	config *rest.Config
}

// ClusterClient keeps the cluster configuration with a client even when a
// test saves it under a different name or switches clusters.
func ClusterClient(c client.Client, config *rest.Config) client.Client {
	if c == nil || config == nil {
		return c
	}
	return &clusterClient{c, config}
}

type pollingCaller struct {
	wrap    transport.WrapperFunc
	clients map[*rest.Config]client.Client
}

// PollingCaller scopes Kubernetes reads to one operation. Bindings and exported
// outputs keep the original values so they can be reused after the poll ends.
func PollingCaller(ctx context.Context) interpreter.FunctionCaller {
	// API discovery can issue requests without a caller-supplied context.
	wrap := func(next http.RoundTripper) http.RoundTripper {
		return roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return next.RoundTrip(req.WithContext(ctx))
		})
	}
	return &pollingCaller{wrap: wrap, clients: make(map[*rest.Config]client.Client)}
}

func (p *pollingCaller) CallFunction(name string, args []any) (any, error) {
	if len(args) == 0 {
		return Caller().CallFunction(name, args)
	}
	switch name {
	case k8sGet, k8sList, k8sExists, k8sResourceExists:
		if c, ok := args[0].(*clusterClient); ok {
			scoped, err := p.clientFor(c.config)
			if err != nil {
				return nil, err
			}
			args = slices.Clone(args)
			args[0] = scoped
		}
	case k8sServerVersion:
		if cfg, ok := args[0].(*rest.Config); ok && cfg != nil {
			args = slices.Clone(args)
			args[0] = p.requestConfig(cfg)
		}
	}
	return Caller().CallFunction(name, args)
}

func (p *pollingCaller) clientFor(config *rest.Config) (client.Client, error) {
	if c := p.clients[config]; c != nil {
		return c, nil
	}
	c, err := simple.New(p.requestConfig(config))
	if err != nil {
		return nil, err
	}
	p.clients[config] = c
	return c, nil
}

func (p *pollingCaller) requestConfig(config *rest.Config) *rest.Config {
	cfg := rest.CopyConfig(config)
	cfg.Wrap(p.wrap)
	return cfg
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}
