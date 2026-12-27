package internal

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"

	"github.com/kyverno/chainsaw/pkg/apis"
	"github.com/kyverno/chainsaw/pkg/apis/v1alpha1"
	apibindings "github.com/kyverno/chainsaw/pkg/engine/bindings"
	"github.com/kyverno/chainsaw/pkg/engine/checks"
	"github.com/kyverno/chainsaw/pkg/engine/outputs"
	"github.com/kyverno/chainsaw/pkg/logging"
	"github.com/kyverno/kyverno-json/pkg/core/compilers"
	"github.com/kyverno/pkg/ext/output/color"
	"k8s.io/apimachinery/pkg/util/wait"
)

// CommandOptions contains the settings shared by command and script operations.
type CommandOptions struct {
	v1alpha1.ActionCheck
	Operation     logging.Operation
	SkipLogOutput bool
	Outputs       []v1alpha1.Output
}

// RunCommand runs a command once or polls its check within the operation deadline.
func RunCommand(
	ctx context.Context,
	compilers compilers.Compilers,
	bindings apis.Bindings,
	cmd *exec.Cmd,
	options CommandOptions,
) (outputs.Outputs, error) {
	poll := options.PollInterval
	hasCheck := options.Check != nil && !options.Check.IsNil()
	if poll != nil {
		if !hasCheck {
			return nil, errors.New("pollInterval requires a check")
		}
		if poll.Duration <= 0 {
			return nil, errors.New("pollInterval must be positive")
		}
	}

	var output *CommandOutput
	var result apis.Bindings
	var lastCheck error
	attempt := func(ctx context.Context) (bool, error) {
		if output != nil {
			// An exec.Cmd can only run once. Keep the resolved environment and work directory.
			next := exec.CommandContext(ctx, cmd.Args[0], cmd.Args[1:]...) //nolint:gosec
			next.Env, next.Dir = cmd.Env, cmd.Dir
			cmd = next
		}
		if poll != nil {
			// A child of a cancelled shell can keep the output pipes open.
			cmd.WaitDelay = time.Second
		}
		current := &CommandOutput{}
		cmd.Stdout = &current.Stdout
		cmd.Stderr = &current.Stderr
		runErr := cmd.Run()
		if poll != nil && ctx.Err() != nil {
			// Preserve the last completed check and its output if a retry was interrupted.
			if output == nil {
				output = current
			}
			return false, ctx.Err()
		}
		output = current
		if runErr != nil && (poll != nil || !hasCheck) {
			return false, runErr
		}
		result = output.bindings(bindings, runErr)
		if !hasCheck {
			return true, nil
		}
		errs, err := checks.Check(ctx, compilers, nil, result, options.Check)
		if err != nil {
			return false, err
		}
		if poll == nil {
			return true, errs.ToAggregate()
		}
		lastCheck = errs.ToAggregate()
		return lastCheck == nil, nil
	}

	var err error
	if poll == nil {
		_, err = attempt(ctx)
	} else {
		err = wait.PollUntilContextCancel(ctx, poll.Duration, true, attempt)
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, options.timeoutError(output, lastCheck)
		}
	}
	if !options.SkipLogOutput {
		if sections := output.Sections(); len(sections) != 0 {
			logging.Log(ctx, options.Operation, logging.LogStatus, nil, color.BoldFgCyan, sections...)
		}
	}
	if err != nil {
		return nil, err
	}
	return outputs.Process(ctx, compilers, result, nil, options.Outputs...)
}

func (o CommandOptions) timeoutError(output *CommandOutput, lastCheck error) error {
	err := context.DeadlineExceeded
	if lastCheck != nil {
		// Assertion errors can include the actual value of stdout or stderr.
		if o.SkipLogOutput {
			return fmt.Errorf("%w: last check failed (output suppressed)", err)
		}
		err = fmt.Errorf("%w: last check failed: %v", err, lastCheck)
	}
	if !o.SkipLogOutput {
		for _, section := range output.Sections() {
			err = fmt.Errorf("%w\n%s", err, section)
		}
	}
	return err
}

func (c *CommandOutput) bindings(bindings apis.Bindings, runErr error) apis.Bindings {
	bindings = apibindings.RegisterBinding(bindings, "stdout", c.Out())
	bindings = apibindings.RegisterBinding(bindings, "stderr", c.Err())
	if runErr != nil {
		return apibindings.RegisterBinding(bindings, "error", runErr.Error())
	}
	return apibindings.RegisterBinding(bindings, "error", nil)
}
