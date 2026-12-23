package runner

import (
	"context"

	"github.com/kyverno/chainsaw/pkg/apis/v1alpha1"
	"github.com/kyverno/chainsaw/pkg/expressions"
	enginecontext "github.com/kyverno/chainsaw/pkg/runner/context"
)

// resolveStepNames returns a copy of the steps with the expressions in their names evaluated.
func resolveStepNames(ctx context.Context, tc enginecontext.TestContext, steps ...v1alpha1.TestStep) []v1alpha1.TestStep {
	out := make([]v1alpha1.TestStep, 0, len(steps))
	for _, step := range steps {
		step.Name = resolveStepName(ctx, tc, step)
		out = append(out, step)
	}
	return out
}

// resolveStepName evaluates the expression in the name of a step.
// A name is only informative and can be plain text between parentheses, it is
// kept as is when it doesn't evaluate to a non empty string.
func resolveStepName(ctx context.Context, tc enginecontext.TestContext, step v1alpha1.TestStep) string {
	if step.Compiler != nil {
		tc = tc.WithDefaultCompiler(string(*step.Compiler))
	}
	// an unknown engine is not evaluated, the statement would be returned without its prefix
	if expression := expressions.Parse(ctx, step.Name); expression != nil && expression.Engine != "" && tc.Compilers().Compiler(expression.Engine) == nil {
		return step.Name
	}
	name, err := expressions.String(ctx, tc.Compilers(), step.Name, tc.Bindings())
	if err != nil || name == "" {
		return step.Name
	}
	return name
}
