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
	HandleWarningHeader(code int, agent string, text string)
	HandleWarningHeaderWithContext(ctx context.Context, code int, agent string, text string)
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

func (c *fromConfig) HandleWarningHeader(code int, agent string, text string) {
	c.HandleWarningHeaderWithContext(context.Background(), code, agent, text)
}

func (c *fromConfig) HandleWarningHeaderWithContext(ctx context.Context, code int, agent string, text string) {
	if collector := model.WarningCollectorFromContext(ctx); collector != nil {
		collector.Add(code, agent, text)
	}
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

func (c *fromKubeconfig) HandleWarningHeader(code int, agent string, text string) {
	c.HandleWarningHeaderWithContext(context.Background(), code, agent, text)
}

func (c *fromKubeconfig) HandleWarningHeaderWithContext(ctx context.Context, code int, agent string, text string) {
	if collector := model.WarningCollectorFromContext(ctx); collector != nil {
		collector.Add(code, agent, text)
	}
}
