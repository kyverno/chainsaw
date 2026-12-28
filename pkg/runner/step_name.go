package runner

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/kyverno/chainsaw/pkg/apis/v1alpha1"
	"github.com/kyverno/chainsaw/pkg/expressions"
	"github.com/kyverno/chainsaw/pkg/logging"
	enginecontext "github.com/kyverno/chainsaw/pkg/runner/context"
	"github.com/kyverno/pkg/ext/output/color"
)

// expressionHint matches a binding (`$foo`) or a function call (`foo(`) in a name between parentheses.
var expressionHint = regexp.MustCompile(`^\(.*(\$[A-Za-z_]|\w\().*\)$`)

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
	name, err := evaluateStepName(ctx, tc, step.Name)
	if err != nil {
		// don't warn about plain text such as `(optional)`
		if expressionHint.MatchString(step.Name) {
			logging.Log(ctx, logging.Internal, logging.WarnStatus, nil, color.BoldYellow, logging.ErrSection(fmt.Errorf("step name %q is used as is: %w", step.Name, err)))
		}
		return step.Name
	}
	return name
}

func evaluateStepName(ctx context.Context, tc enginecontext.TestContext, name string) (string, error) {
	if name == "" {
		return "", nil
	}
	// an unknown engine is not evaluated, the statement would be returned without its prefix
	if expression := expressions.Parse(ctx, name); expression != nil && expression.Engine != "" && tc.Compilers().Compiler(expression.Engine) == nil {
		return "", fmt.Errorf("unknown engine %q", expression.Engine)
	}
	out, err := expressions.String(ctx, tc.Compilers(), name, tc.Bindings())
	if err != nil {
		return "", err
	}
	if out == "" {
		return "", errors.New("expression evaluated to an empty string")
	}
	return out, nil
}
