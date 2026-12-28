package internal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jmespath-community/go-jmespath/pkg/binding"
	"github.com/kyverno/chainsaw/pkg/apis"
	"github.com/kyverno/chainsaw/pkg/apis/v1alpha1"
	"github.com/kyverno/chainsaw/pkg/logging"
	"github.com/kyverno/chainsaw/pkg/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func pollForReady(expression string) CommandOptions {
	return CommandOptions{
		ActionCheck: v1alpha1.ActionCheck{
			Check:        new(v1alpha1.NewCheck(map[string]any{expression: "ready"})),
			PollInterval: &metav1.Duration{Duration: time.Millisecond},
		},
	}
}

func TestRunCommandWithoutCheck(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "printf", "ready")
	options := CommandOptions{
		Outputs: []v1alpha1.Output{{
			Binding: v1alpha1.Binding{Name: "status", Value: v1alpha1.NewProjection("($stdout)")},
		}},
	}
	out, err := RunCommand(t.Context(), apis.DefaultCompilers, apis.NewBindings(), cmd, options)
	require.NoError(t, err)
	assert.Equal(t, "ready", out["status"])
}

func TestRunCommandPolling(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", `
		echo attempt >> attempts
		if [ -e flag ]; then
			echo "$STATUS"
		else
			touch flag
			echo pending
		fi`)
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), "STATUS=ready")
	options := pollForReady("(trim_space($stdout))")
	options.Outputs = []v1alpha1.Output{{
		Binding: v1alpha1.Binding{Name: "status", Value: v1alpha1.NewProjection("(trim_space($stdout))")},
	}}

	out, err := RunCommand(ctx, apis.DefaultCompilers, apis.NewBindings(), cmd, options)
	require.NoError(t, err)
	assert.Equal(t, "ready", out["status"])
	attempts, err := os.ReadFile(filepath.Join(cmd.Dir, "attempts"))
	require.NoError(t, err)
	assert.Equal(t, "attempt\nattempt\n", string(attempts))
}

func TestRunCommandStops(t *testing.T) {
	check := new(v1alpha1.NewCheck(map[string]any{"($stdout)": "ready"}))
	interval := &metav1.Duration{Duration: time.Millisecond}
	tests := []struct {
		name     string
		options  v1alpha1.ActionCheck
		wantErr  string
		wantRuns string
	}{
		{"no polling by default", v1alpha1.ActionCheck{Check: check}, "Expected value", "x"},
		{"execution error", v1alpha1.ActionCheck{Check: check, PollInterval: interval}, "exit status 1", "x"},
		{"missing check", v1alpha1.ActionCheck{PollInterval: interval}, "requires a check", ""},
		{"zero interval", v1alpha1.ActionCheck{Check: check, PollInterval: &metav1.Duration{}}, "positive", ""},
		{"negative interval", v1alpha1.ActionCheck{Check: check, PollInterval: &metav1.Duration{Duration: -time.Second}}, "positive", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, "sh", "-c", "printf x >> attempts; exit 1")
			cmd.Dir = t.TempDir()
			_, err := RunCommand(ctx, apis.DefaultCompilers, apis.NewBindings(), cmd, CommandOptions{ActionCheck: tt.options})
			require.ErrorContains(t, err, tt.wantErr)
			attempts, err := os.ReadFile(filepath.Join(cmd.Dir, "attempts"))
			if tt.wantRuns == "" {
				assert.ErrorIs(t, err, os.ErrNotExist)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.wantRuns, string(attempts))
			}
		})
	}
}

func TestRunCommandInvalidCheckStopsPolling(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", "printf x >> attempts")
	cmd.Dir = t.TempDir()
	options := CommandOptions{
		ActionCheck: v1alpha1.ActionCheck{
			Check:        new(v1alpha1.NewCheck(map[string]any{"(unknown_fn($stdout))": true})),
			PollInterval: &metav1.Duration{Duration: time.Millisecond},
		},
	}
	_, err := RunCommand(ctx, apis.DefaultCompilers, apis.NewBindings(), cmd, options)
	require.ErrorContains(t, err, "unknown function")
	attempts, err := os.ReadFile(filepath.Join(cmd.Dir, "attempts"))
	require.NoError(t, err)
	assert.Equal(t, "x", string(attempts))
}

func TestRunCommandPollingTimeout(t *testing.T) {
	for _, skip := range []bool{false, true} {
		ctx, cancel := context.WithTimeout(t.Context(), 250*time.Millisecond)
		cmd := exec.CommandContext(ctx, "sh", "-c", "echo pending; echo retrying >&2")
		options := CommandOptions{
			ActionCheck: v1alpha1.ActionCheck{
				Check:        new(v1alpha1.NewCheck(map[string]any{"(trim_space($stdout))": "ready"})),
				PollInterval: &metav1.Duration{Duration: time.Minute},
			},
			SkipLogOutput: skip,
		}
		out, err := RunCommand(ctx, apis.DefaultCompilers, apis.NewBindings(), cmd, options)
		cancel()
		assert.Nil(t, out)
		require.ErrorIs(t, err, context.DeadlineExceeded)
		assert.ErrorContains(t, err, "last check failed")
		if skip {
			assert.NotContains(t, err.Error(), "pending")
			assert.NotContains(t, err.Error(), "retrying")
		} else {
			assert.ErrorContains(t, err, "Expected value")
			assert.ErrorContains(t, err, "STDOUT\npending")
			assert.ErrorContains(t, err, "STDERR\nretrying")
		}
	}
}

func TestRunCommandPollingInterrupted(t *testing.T) {
	dir := t.TempDir()
	run := func(t *testing.T, script string) error {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "sh", "-c", script)
		cmd.Dir = dir
		options := pollForReady("(trim_space($stdout))")
		_, err := RunCommand(ctx, apis.DefaultCompilers, apis.NewBindings(), cmd, options)
		require.ErrorIs(t, err, context.DeadlineExceeded)
		return err
	}

	t.Run("first attempt", func(t *testing.T) {
		err := run(t, "echo partial; exec sleep 10")
		assert.ErrorContains(t, err, "STDOUT\npartial")
		assert.NotContains(t, err.Error(), "last check failed")
	})
	t.Run("inherited pipes", func(t *testing.T) {
		start := time.Now()
		err := run(t, "sleep 4 & printf partial")
		assert.ErrorContains(t, err, "STDOUT\npartial")
		assert.Less(t, time.Since(start), 3*time.Second)
	})
	t.Run("retry", func(t *testing.T) {
		err := run(t, `
			if [ -e flag ]; then
				touch retry-started
				echo partial
				exec sleep 10
			fi
			touch flag
			echo pending
			echo retrying >&2`)
		require.FileExists(t, filepath.Join(dir, "retry-started"))
		assert.ErrorContains(t, err, "last check failed")
		assert.ErrorContains(t, err, "STDOUT\npending")
		assert.ErrorContains(t, err, "STDERR\nretrying")
		assert.NotContains(t, err.Error(), "partial")
	})
}

func TestRunCommandPollingWaitsForOutput(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", "(sleep 2; printf ready) &")
	options := pollForReady("($stdout)")
	_, err := RunCommand(ctx, apis.DefaultCompilers, apis.NewBindings(), cmd, options)
	require.NoError(t, err)
}

func TestRunCommandPollingExitError(t *testing.T) {
	logger := &mocks.Logger{}
	ctx, cancel := context.WithTimeout(logging.WithLogger(t.Context(), logger), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", "sleep 3 & echo failed >&2; exit 7")
	_, err := RunCommand(ctx, apis.DefaultCompilers, apis.NewBindings(), cmd, pollForReady("($stdout)"))
	require.ErrorContains(t, err, "exit status 7")
	assert.NoError(t, ctx.Err())
	assert.Contains(t, strings.Join(logger.Logs, "\n"), "STDERR\nfailed")
}

func TestRunCommandPollingCancellationLogs(t *testing.T) {
	for _, skip := range []bool{false, true} {
		logger := &mocks.Logger{}
		ctx, cancel := context.WithCancel(logging.WithLogger(t.Context(), logger))
		bindings := apis.NewBindings().Register("$cancel", binding.NewDelegate(func() (any, error) {
			cancel()
			return "ready", nil
		}))
		cmd := exec.CommandContext(ctx, "printf", "partial")
		options := pollForReady("($cancel)")
		options.SkipLogOutput = skip
		_, err := RunCommand(ctx, apis.DefaultCompilers, bindings, cmd, options)
		cancel()
		require.ErrorIs(t, err, context.Canceled)
		if skip {
			assert.Empty(t, logger.Logs)
		} else {
			assert.Contains(t, strings.Join(logger.Logs, "\n"), "STDOUT\npartial")
		}
	}
}

func TestRunCommandPollingCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", "touch started")
	cmd.Dir = t.TempDir()
	options := pollForReady("($stdout)")
	_, err := RunCommand(ctx, apis.DefaultCompilers, apis.NewBindings(), cmd, options)
	require.ErrorIs(t, err, context.Canceled)
	assert.NoFileExists(t, filepath.Join(cmd.Dir, "started"))
}

func TestRunCommandPollingRejectsLateResults(t *testing.T) {
	for _, tt := range []struct{ name, check, output string }{
		{"check", "($late)", "($stdout)"},
		{"output", "($stdout)", "($late)"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 250*time.Millisecond)
			defer cancel()
			bindings := apis.NewBindings().Register("$late", binding.NewDelegate(func() (any, error) {
				<-ctx.Done()
				return "ready", nil
			}))
			cmd := exec.CommandContext(ctx, "printf", "ready")
			options := pollForReady(tt.check)
			options.Outputs = []v1alpha1.Output{{
				Binding: v1alpha1.Binding{Name: "status", Value: v1alpha1.NewProjection(tt.output)},
			}}
			out, err := RunCommand(ctx, apis.DefaultCompilers, bindings, cmd, options)
			assert.ErrorIs(t, err, context.DeadlineExceeded)
			assert.Nil(t, out)
		})
	}
}

func TestRunCommandPollingLateMismatch(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()
	first := true
	bindings := apis.NewBindings().Register("$status", binding.NewDelegate(func() (any, error) {
		if first {
			first = false
			return "starting", nil
		}
		<-ctx.Done()
		return "unavailable", nil
	}))
	cmd := exec.CommandContext(ctx, "sh", "-c", "printf x >> attempts; cat attempts")
	cmd.Dir = t.TempDir()
	_, err := RunCommand(ctx, apis.DefaultCompilers, bindings, cmd, pollForReady("($status)"))
	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.ErrorContains(t, err, "unavailable")
	assert.ErrorContains(t, err, "STDOUT\nxx")
	assert.NotContains(t, err.Error(), "starting")
}

func TestRunCommandSuppressesExpressionErrors(t *testing.T) {
	for _, tt := range []struct {
		name, check, output string
		poll                bool
	}{
		{"check", "(abs($stdout))", "($stdout)", true},
		{"output", "($stdout)", "(abs($stderr))", true},
		{"one-shot mismatch", "($stderr)", "($stdout)", false},
		{"one-shot output", "($stdout)", "(abs($stderr))", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, "sh", "-c", "printf ready; printf private >&2")
			options := pollForReady(tt.check)
			if !tt.poll {
				options.PollInterval = nil
			}
			options.SkipLogOutput = true
			options.Outputs = []v1alpha1.Output{{
				Binding: v1alpha1.Binding{Name: "result", Value: v1alpha1.NewProjection(tt.output)},
			}}
			out, err := RunCommand(ctx, apis.DefaultCompilers, apis.NewBindings(), cmd, options)
			require.ErrorContains(t, err, "output suppressed")
			assert.Nil(t, out)
			assert.NotContains(t, err.Error(), "ready")
			assert.NotContains(t, err.Error(), "private")
		})
	}
}
