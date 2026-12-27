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
	stop := context.AfterFunc(ctx, func() {
		stdout.Close()
		stderr.Close()
	})
	defer stop()

	var wg sync.WaitGroup
	var stdoutErr, stderrErr error
	wg.Go(func() { _, stdoutErr = c.Stdout.ReadFrom(stdout) })
	wg.Go(func() { _, stderrErr = c.Stderr.ReadFrom(stderr) })
	cmd.Stdout, cmd.Stderr = outWriter, errWriter
	runErr := cmd.Run()
	outWriter.Close()
	errWriter.Close()
	wg.Wait()
	return errors.Join(runErr, stdoutErr, stderrErr)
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
