package clusters

import (
	"context"
	"sync"

	"github.com/kyverno/chainsaw/pkg/model"
	restutils "github.com/kyverno/chainsaw/pkg/utils/rest"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type Cluster interface {
	Config() (*rest.Config, error)
}

type fromConfig struct {
	config *rest.Config
}

func NewClusterFromConfig(config *rest.Config) Cluster {
	return &fromConfig{config: config}
}

func (c *fromConfig) Config() (*rest.Config, error) {
	return c.config, nil
}

type fromKubeconfig struct {
	resolver func() (*rest.Config, error)
}

func NewClusterFromKubeconfig(kubeconfig string, contextName string) Cluster {
	resolver := sync.OnceValues(func() (*rest.Config, error) {
		return restutils.Config(kubeconfig, clientcmd.ConfigOverrides{
			CurrentContext: contextName,
		})
	})
	return &fromKubeconfig{resolver: resolver}
}

func (c *fromKubeconfig) Config() (*rest.Config, error) {
	return c.resolver()
}

type warningHandler struct {
	fallback rest.WarningHandlerWithContext
}

type warningHandlerAdapter struct {
	fallback rest.WarningHandler
}

func (w warningHandlerAdapter) HandleWarningHeader(code int, agent string, text string) {
	w.fallback.HandleWarningHeader(code, agent, text)
}

func (w warningHandlerAdapter) HandleWarningHeaderWithContext(_ context.Context, code int, agent string, text string) {
	w.fallback.HandleWarningHeader(code, agent, text)
}

func newWarningHandler(fallback rest.WarningHandlerWithContext) warningHandler {
	if fallback == nil {
		fallback = rest.WarningLogger{}
	}
	return warningHandler{fallback: fallback}
}

func warningHandlerForConfig(config *rest.Config) warningHandler {
	if config.WarningHandlerWithContext != nil {
		return newWarningHandler(config.WarningHandlerWithContext)
	}
	if config.WarningHandler != nil {
		if withContext, ok := config.WarningHandler.(rest.WarningHandlerWithContext); ok {
			return newWarningHandler(withContext)
		}
		return newWarningHandler(warningHandlerAdapter{fallback: config.WarningHandler})
	}
	return newWarningHandler(rest.WarningLogger{})
}

func (w warningHandler) HandleWarningHeader(code int, agent string, text string) {
	w.HandleWarningHeaderWithContext(context.Background(), code, agent, text)
}

func (w warningHandler) HandleWarningHeaderWithContext(ctx context.Context, code int, agent string, text string) {
	if collector := model.WarningCollectorFromContext(ctx); collector != nil {
		collector.Add(code, agent, text)
		return
	}
	fallback := w.fallback
	if fallback == nil {
		fallback = rest.WarningLogger{}
	}
	fallback.HandleWarningHeaderWithContext(ctx, code, agent, text)
}
