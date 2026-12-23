package runner

import (
	"testing"

	"github.com/kyverno/chainsaw/pkg/apis/v1alpha1"
	enginecontext "github.com/kyverno/chainsaw/pkg/runner/context"
	"github.com/stretchr/testify/assert"
	"k8s.io/utils/clock"
	"k8s.io/utils/ptr"
)

func Test_resolveStepNames(t *testing.T) {
	tests := []struct {
		name     string
		stepName string
		compiler *v1alpha1.Compiler
		want     string
	}{{
		name:     "empty",
		stepName: "",
		want:     "",
	}, {
		name:     "plain text",
		stepName: "create cluster",
		want:     "create cluster",
	}, {
		name:     "binding",
		stepName: "($version)",
		want:     "3.8.0",
	}, {
		name:     "function",
		stepName: "(join(' ', ['create cluster', $version]))",
		want:     "create cluster 3.8.0",
	}, {
		name:     "explicit engine",
		stepName: "(cel;'create cluster ' + bindings.resolve('version'))",
		want:     "create cluster 3.8.0",
	}, {
		name:     "step compiler",
		stepName: "('create cluster ' + bindings.resolve('version'))",
		compiler: ptr.To(v1alpha1.EngineCEL),
		want:     "create cluster 3.8.0",
	}, {
		name:     "expression inside text",
		stepName: "create cluster ($version)",
		want:     "create cluster ($version)",
	}, {
		name:     "text between parentheses",
		stepName: "(optional)",
		want:     "(optional)",
	}, {
		name:     "invalid expression",
		stepName: "(first) then (second)",
		want:     "(first) then (second)",
	}, {
		name:     "unknown engine",
		stepName: "(note;see docs)",
		want:     "(note;see docs)",
	}, {
		name:     "escaped",
		stepName: `\($version)\`,
		want:     "($version)",
	}, {
		name:     "number converted to string",
		stepName: "(join(' ', ['replicas', to_string($replicas)]))",
		want:     "replicas 3",
	}, {
		name:     "unknown binding",
		stepName: "($unknown)",
		want:     "($unknown)",
	}, {
		name:     "not a string",
		stepName: "($replicas)",
		want:     "($replicas)",
	}, {
		name:     "empty result",
		stepName: "('')",
		want:     "('')",
	}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tc := enginecontext.EmptyContext(clock.RealClock{}).
				WithBinding("version", "3.8.0").
				WithBinding("replicas", 3)
			steps := []v1alpha1.TestStep{{
				Name:         tt.stepName,
				TestStepSpec: v1alpha1.TestStepSpec{Compiler: tt.compiler},
			}}
			got := resolveStepNames(t.Context(), tc, steps...)
			assert.Len(t, got, 1)
			assert.Equal(t, tt.want, got[0].Name)
			// scenarios share the same steps, they must not be modified
			assert.Equal(t, tt.stepName, steps[0].Name)
		})
	}
}
