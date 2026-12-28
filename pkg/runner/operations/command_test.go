package operations

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kyverno/chainsaw/pkg/apis/v1alpha1"
	"github.com/kyverno/chainsaw/pkg/engine/clusters"
	enginecontext "github.com/kyverno/chainsaw/pkg/runner/context"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"
	"k8s.io/utils/clock"
)

func pollingCluster(t *testing.T, handleRead http.HandlerFunc) (enginecontext.TestContext, *rest.Config) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api":
			fmt.Fprint(w, `{"kind":"APIVersions","versions":["v1"]}`)
		case "/apis":
			fmt.Fprint(w, `{"kind":"APIGroupList","groups":[]}`)
		case "/api/v1":
			fmt.Fprint(w, `{"kind":"APIResourceList","groupVersion":"v1","resources":[{"name":"pods","namespaced":true,"kind":"Pod"}]}`)
		case "/api/v1/namespaces/default/pods/example", "/api/v1/namespaces/default/pods", "/version":
			handleRead(w, r)
		default:
			t.Errorf("unexpected request: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	config := &rest.Config{Host: server.URL}
	tc := enginecontext.EmptyContext(clock.RealClock{}).WithCluster("test", clusters.NewClusterFromConfig(config))
	tc, err := enginecontext.WithCurrentCluster(tc, "test")
	require.NoError(t, err)
	return tc.WithTimeouts(v1alpha1.Timeouts{Exec: &metav1.Duration{Duration: 2 * time.Second}}), config
}

func TestPollingCancelsKubernetesRead(t *testing.T) {
	canceled := make(chan struct{}, 1)
	tc, config := pollingCluster(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
			canceled <- struct{}{}
		case <-time.After(2 * time.Second):
			t.Error("Kubernetes read outlived the polling deadline")
		}
	})
	out, err := commandOperation(v1alpha1.Command{
		Entrypoint: "true", ActionCheck: pollCheck("($error == null)"), ActionOutputs: clusterExports(),
	}).Execute(t.Context(), tc)
	require.NoError(t, err)
	tc = tc.WithBinding("savedClient", out["savedClient"]).WithBinding("savedConfig", out["savedConfig"])
	timeout := v1alpha1.ActionTimeout{Timeout: &metav1.Duration{Duration: 500 * time.Millisecond}}
	tests := []struct {
		name string
		op   Operation
	}{
		{"command check", commandOperation(v1alpha1.Command{
			Entrypoint: "true", ActionTimeout: timeout,
			ActionCheck: pollCheck("(x_k8s_exists($client, 'v1', 'Pod', 'default', 'example'))"),
		})},
		{"exported client", commandOperation(v1alpha1.Command{
			Entrypoint: "true", ActionTimeout: timeout,
			ActionCheck: pollCheck("(x_k8s_exists($savedClient, 'v1', 'Pod', 'default', 'example'))"),
		})},
		{"exported config", scriptOperation(v1alpha1.Script{
			Content: "true", ActionTimeout: timeout,
			ActionCheck: pollCheck("(x_k8s_server_version($savedConfig) != null)"),
		})},
		{"script output", scriptOperation(v1alpha1.Script{
			Content: "true", ActionTimeout: timeout,
			ActionCheck: pollCheck("($error == null)"),
			ActionOutputs: v1alpha1.ActionOutputs{Outputs: []v1alpha1.Output{{
				Binding: v1alpha1.Binding{Name: "pods", Value: v1alpha1.NewProjection("(x_k8s_list($client, 'v1', 'Pod', 'default'))")},
			}}},
		})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := tt.op.Execute(t.Context(), tc)
			require.ErrorIs(t, err, context.DeadlineExceeded)
			assert.Nil(t, out)
			assert.Nil(t, config.WrapTransport)
			select {
			case <-canceled:
			case <-time.After(time.Second):
				t.Error("request was not canceled")
			}
		})
	}
}

func TestPollingPreservesUserBindings(t *testing.T) {
	tc := enginecontext.EmptyContext(clock.RealClock{}).WithCluster("test", clusters.NewClusterFromConfig(&rest.Config{Host: "https://example.invalid"}))
	tc, err := enginecontext.WithCurrentCluster(tc, "test")
	require.NoError(t, err)
	tc = tc.WithBinding("config", "step").WithTimeouts(v1alpha1.Timeouts{Exec: &metav1.Duration{Duration: time.Second}})
	bindings := v1alpha1.ActionBindings{Bindings: []v1alpha1.Binding{
		{Name: "client", Value: v1alpha1.NewProjection("operation")},
	}}
	check := v1alpha1.ActionCheck{
		Check:        new(v1alpha1.NewCheck(map[string]any{"($client)": "operation", "($config)": "step"})),
		PollInterval: &metav1.Duration{Duration: time.Millisecond * 100},
	}
	for _, op := range []Operation{
		commandOperation(v1alpha1.Command{Entrypoint: "true", ActionBindings: bindings, ActionCheck: check}),
		scriptOperation(v1alpha1.Script{Content: "true", ActionBindings: bindings, ActionCheck: check}),
	} {
		_, err := op.Execute(t.Context(), tc)
		assert.NoError(t, err)
	}
}

func TestPollingExportsClusterBindings(t *testing.T) {
	tc, _ := pollingCluster(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/version" {
			fmt.Fprint(w, `{"major":"1","minor":"35"}`)
			return
		}
		fmt.Fprint(w, `{"apiVersion":"v1","kind":"Pod","metadata":{"name":"example","namespace":"default"}}`)
	})
	check := pollCheck("($error == null)")
	for _, op := range []Operation{
		commandOperation(v1alpha1.Command{Entrypoint: "true", ActionCheck: check, ActionOutputs: clusterExports()}),
		scriptOperation(v1alpha1.Script{Content: "true", ActionCheck: check, ActionOutputs: clusterExports()}),
	} {
		out, err := op.Execute(t.Context(), tc)
		require.NoError(t, err)
		next := tc.WithBinding("savedClient", out["savedClient"]).WithBinding("savedConfig", out["savedConfig"])
		_, err = commandOperation(v1alpha1.Command{
			Entrypoint: "true",
			ActionCheck: v1alpha1.ActionCheck{Check: new(v1alpha1.NewCheck(map[string]any{
				"(x_k8s_exists($savedClient, 'v1', 'Pod', 'default', 'example'))": true,
				"(x_k8s_server_version($savedConfig) != null)":                    true,
			}))},
		}).Execute(t.Context(), next)
		assert.NoError(t, err)
	}
}

func pollCheck(expression string) v1alpha1.ActionCheck {
	return v1alpha1.ActionCheck{
		Check:        new(v1alpha1.NewCheck(map[string]any{expression: true})),
		PollInterval: &metav1.Duration{Duration: 100 * time.Millisecond},
	}
}

func clusterExports() v1alpha1.ActionOutputs {
	return v1alpha1.ActionOutputs{Outputs: []v1alpha1.Output{
		{Binding: v1alpha1.Binding{Name: "savedClient", Value: v1alpha1.NewProjection("($client)")}},
		{Binding: v1alpha1.Binding{Name: "savedConfig", Value: v1alpha1.NewProjection("($config)")}},
	}}
}
