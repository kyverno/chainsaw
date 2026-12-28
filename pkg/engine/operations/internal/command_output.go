package internal

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/kyverno/chainsaw/pkg/logging"
)

type CommandOutput struct {
	Stdout bytes.Buffer
	Stderr bytes.Buffer
}

func (c *CommandOutput) run(ctx context.Context, cmd *exec.Cmd, polling bool) error {
	if !polling {
		cmd.Stdout, cmd.Stderr = &c.Stdout, &c.Stderr
		return cmd.Run()
	}

	// Children can keep the pipes open after the command exits. Drain them until
	// EOF or cancellation, without imposing a separate timeout on normal exits.
	stdout, outWriter, err := os.Pipe()
	if err != nil {
		return err
	}
	defer stdout.Close()
	stderr, errWriter, err := os.Pipe()
	if err != nil {
		outWriter.Close()
		return err
	}
	defer stderr.Close()
	closePipes := func() {
		stdout.Close()
		stderr.Close()
	}
	stop := context.AfterFunc(ctx, closePipes)
	defer stop()

	var wg sync.WaitGroup
	var stdoutErr, stderrErr error
	wg.Go(func() { _, stdoutErr = c.Stdout.ReadFrom(stdout) })
	wg.Go(func() { _, stderrErr = c.Stderr.ReadFrom(stderr) })
	cmd.Stdout, cmd.Stderr = outWriter, errWriter
	runErr := cmd.Run()
	if ctx.Err() != nil {
		runErr = ctx.Err()
	}
	outWriter.Close()
	errWriter.Close()
	if runErr != nil {
		// Give buffered diagnostics a chance to drain without waiting for
		// background children or losing the command's exit status.
		timer := time.AfterFunc(100*time.Millisecond, closePipes)
		defer timer.Stop()
		wg.Wait()
		return runErr
	}
	wg.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return errors.Join(stdoutErr, stderrErr)
}

func (c *CommandOutput) Out() string {
	return c.Stdout.String()
}

func (c *CommandOutput) Err() string {
	return c.Stderr.String()
}

func (c *CommandOutput) Sections() []fmt.Stringer {
	var sections []fmt.Stringer
	o := strings.TrimSpace(c.Out())
	e := strings.TrimSpace(c.Err())
	if o != "" {
		sections = append(sections, logging.Section("STDOUT", o))
	}
	if e != "" {
		sections = append(sections, logging.Section("STDERR", e))
	}
	return sections
}
