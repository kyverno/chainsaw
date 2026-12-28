package script

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/kyverno/chainsaw/pkg/apis"
	"github.com/kyverno/chainsaw/pkg/apis/v1alpha1"
	"github.com/kyverno/chainsaw/pkg/engine/operations"
	"github.com/kyverno/chainsaw/pkg/engine/operations/internal"
	"github.com/kyverno/chainsaw/pkg/engine/outputs"
	"github.com/kyverno/chainsaw/pkg/logging"
	restutils "github.com/kyverno/chainsaw/pkg/utils/rest"
	"github.com/kyverno/kyverno-json/pkg/core/compilers"
	"github.com/kyverno/pkg/ext/output/color"
	"k8s.io/client-go/rest"
)

type operation struct {
	compilers compilers.Compilers
	script    v1alpha1.Script
	basePath  string
	namespace string
	cfg       *rest.Config
}

func New(
	compilers compilers.Compilers,
	script v1alpha1.Script,
	basePath string,
	namespace string,
	cfg *rest.Config,
) operations.Operation {
	return &operation{
		compilers: compilers,
		script:    script,
		basePath:  basePath,
		namespace: namespace,
		cfg:       cfg,
	}
}

func (o *operation) Exec(ctx context.Context, bindings apis.Bindings) (_ outputs.Outputs, _err error) {
	if bindings == nil {
		bindings = apis.NewBindings()
	}
	defer func() {
		internal.LogEnd(ctx, logging.Script, nil, _err)
	}()
	cmd, cancel, _err := o.createCommand(ctx, bindings)
	if cancel != nil {
		defer cancel()
	}
	if _err != nil {
		return nil, _err
	}
	var logOpts []fmt.Stringer
	if !o.script.SkipCommandOutput {
		logOpts = append(logOpts, logging.Section("COMMAND", cmd.String()))
	}
	internal.LogStart(ctx, logging.Command, nil, logOpts...)
	return internal.RunCommand(ctx, o.compilers, bindings, cmd, internal.CommandOptions{
		ActionCheck:   o.script.ActionCheck,
		Operation:     logging.Script,
		SkipLogOutput: o.script.SkipLogOutput,
		Outputs:       o.script.Outputs,
	})
}

func (o *operation) createCommand(ctx context.Context, bindings apis.Bindings) (*exec.Cmd, context.CancelFunc, error) {
	_, envs, err := internal.RegisterEnvs(ctx, o.compilers, o.namespace, bindings, o.script.Env...)
	if err != nil {
		return nil, nil, err
	}
	env := os.Environ()
	env = append(env, envs...)
	var cancel context.CancelFunc
	if o.cfg != nil {
		f, err := os.CreateTemp("", "chainsaw-kubeconfig-")
		if err != nil {
			return nil, nil, err
		}
		path := f.Name()
		cancel = func() {
			err := os.Remove(path)
			if err != nil {
				logging.Log(ctx, logging.Script, logging.WarnStatus, nil, color.BoldYellow, logging.ErrSection(err))
			}
		}
		defer f.Close()
		if err := restutils.Save(o.cfg, f); err != nil {
			return nil, cancel, err
		}
		env = append(env, fmt.Sprintf("KUBECONFIG=%s", path))
	}
	shell := "sh"
	if o.script.Shell != nil {
		shell = *o.script.Shell
	}
	shellArgs := []string{"-c"}
	if len(o.script.ShellArgs) > 0 {
		shellArgs = o.script.ShellArgs
	}
	shellArgs = append(shellArgs, o.script.Content)
	cmd := exec.CommandContext(ctx, shell, shellArgs...)
	cmd.Env = env
	basePath := o.basePath
	if o.script.WorkDir != nil {
		if filepath.IsAbs(*o.script.WorkDir) {
			basePath = *o.script.WorkDir
		} else {
			basePath = filepath.Join(basePath, *o.script.WorkDir)
		}
	}
	cmd.Dir = basePath
	return cmd, cancel, nil
}
