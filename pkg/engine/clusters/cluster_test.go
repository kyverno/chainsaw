package clusters

import (
	"context"
	"testing"

	"github.com/kyverno/chainsaw/pkg/model"
	"github.com/stretchr/testify/assert"
	"k8s.io/client-go/rest"
)

func TestNewClusterFromConfig(t *testing.T) {
	tests := []struct {
		name   string
		config *rest.Config
		want   Cluster
	}{{
		name: "nil",
		want: &fromConfig{config: nil},
	}, {
		name:   "not nil",
		config: &rest.Config{},
		want:   &fromConfig{config: &rest.Config{}},
	}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewClusterFromConfig(tt.config)
			assert.Equal(t, tt.want, got)
			config, err := got.Config()
			assert.NoError(t, err)
			assert.Same(t, tt.config, config)
		})
	}
}

func TestNewClusterFromKubeconfig(t *testing.T) {
	tests := []struct {
		name       string
		kubeconfig string
		context    string
	}{{
		name: "none",
	}, {
		name:       "foo",
		kubeconfig: "foo",
		context:    "bar",
	}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewClusterFromKubeconfig(tt.kubeconfig, tt.context)
			assert.NotNil(t, got)
			config, err := got.Config()
			assert.Error(t, err)
			assert.Nil(t, config)
		})
	}
}

type testWarningLogger struct {
	calls []map[string]any
}

func (t *testWarningLogger) HandleWarningHeader(code int, agent string, text string) {
	t.HandleWarningHeaderWithContext(context.Background(), code, agent, text)
}

func (t *testWarningLogger) HandleWarningHeaderWithContext(_ context.Context, code int, agent string, text string) {
	t.calls = append(t.calls, map[string]any{"code": code, "agent": agent, "text": text})
}

func TestWarningHandlerWithCollector(t *testing.T) {
	fallback := &testWarningLogger{}
	handler := NewWarningHandler(fallback)
	collector := model.NewWarningCollector()
	ctx := model.ContextWithWarningCollector(context.Background(), collector)
	handler.HandleWarningHeaderWithContext(ctx, 299, "agent", "text")
	assert.Equal(t, []map[string]any{{"code": 299, "agent": "agent", "text": "text"}}, collector.Warnings())
	assert.Empty(t, fallback.calls)
}

func TestWarningHandlerWithoutCollectorFallsBack(t *testing.T) {
	fallback := &testWarningLogger{}
	handler := NewWarningHandler(fallback)
	handler.HandleWarningHeaderWithContext(context.Background(), 299, "agent", "text")
	assert.Equal(t, []map[string]any{{"code": 299, "agent": "agent", "text": "text"}}, fallback.calls)
}
