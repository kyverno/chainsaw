package test

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/kyverno/chainsaw/pkg/commands/root"
	"github.com/stretchr/testify/assert"
)

func Test_Execute(t *testing.T) {
	basePath := "../../../../testdata/commands/create/test"
	tests := []struct {
		name    string
		args    []string
		wantErr bool
		out     string
	}{{
		name: "help",
		args: []string{
			"test",
			"--help",
		},
		out:     filepath.Join(basePath, "help.txt"),
		wantErr: false,
	}, {
		name: "create",
		args: []string{
			"test",
			".",
		},
		out:     filepath.Join(basePath, "out.txt"),
		wantErr: false,
	}, {
		name: "unknow flag",
		args: []string{
			"test",
			"--foo",
		},
		wantErr: true,
	}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := root.Command()
			cmd.AddCommand(Command())
			assert.NotNil(t, cmd)
			cmd.SetArgs(tt.args)
			out := bytes.NewBufferString("")
			cmd.SetOut(out)
			err := cmd.Execute()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			actual, err := io.ReadAll(out)
			assert.NoError(t, err)
			if tt.out != "" {
				expected, err := os.ReadFile(tt.out)
				assert.NoError(t, err)
				assert.Equal(t, string(expected), string(actual))
			}
		})
	}
}

func Test_saveTestFile(t *testing.T) {
	t.Run("creates a new file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "chainsaw-test.yaml")
		assert.NoError(t, saveTestFile(path, []byte("created\n"), false))
		content, err := os.ReadFile(path)
		assert.NoError(t, err)
		assert.Equal(t, "created\n", string(content))
	})
	t.Run("refuses to overwrite without force", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "chainsaw-test.yaml")
		assert.NoError(t, os.WriteFile(path, []byte("existing\n"), 0o600))
		err := saveTestFile(path, []byte("replacement\n"), false)
		assert.ErrorContains(t, err, "already exists")
		content, err := os.ReadFile(path)
		assert.NoError(t, err)
		assert.Equal(t, "existing\n", string(content))
	})
	t.Run("truncates with force", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "chainsaw-test.yaml")
		assert.NoError(t, os.WriteFile(path, []byte("long existing content\n"), 0o600))
		assert.NoError(t, saveTestFile(path, []byte("short\n"), true))
		content, err := os.ReadFile(path)
		assert.NoError(t, err)
		assert.Equal(t, "short\n", string(content))
	})
	t.Run("refuses a dangling symlink without force", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "missing.yaml")
		path := filepath.Join(dir, "chainsaw-test.yaml")
		if err := os.Symlink(target, path); err != nil {
			t.Skipf("symlinks are not available: %v", err)
		}
		err := saveTestFile(path, []byte("created\n"), false)
		assert.ErrorContains(t, err, "already exists")
		_, err = os.Lstat(path)
		assert.NoError(t, err)
		_, err = os.Stat(target)
		assert.ErrorIs(t, err, os.ErrNotExist)
	})
	t.Run("force follows a dangling symlink", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "missing.yaml")
		path := filepath.Join(dir, "chainsaw-test.yaml")
		if err := os.Symlink(target, path); err != nil {
			t.Skipf("symlinks are not available: %v", err)
		}
		assert.NoError(t, saveTestFile(path, []byte("created\n"), true))
		content, err := os.ReadFile(target)
		assert.NoError(t, err)
		assert.Equal(t, "created\n", string(content))
	})
}

func Test_Execute_Save(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "chainsaw-test.yaml")
	run := func(force bool) error {
		cmd := root.Command()
		cmd.AddCommand(Command())
		args := []string{"test", "--save", dir}
		if force {
			args = append(args, "--force")
		}
		cmd.SetArgs(args)
		cmd.SetOut(bytes.NewBufferString(""))
		cmd.SetErr(bytes.NewBufferString(""))
		return cmd.Execute()
	}
	assert.NoError(t, run(false))
	created, err := os.ReadFile(path)
	assert.NoError(t, err)
	assert.NotEmpty(t, created)
	assert.NoError(t, os.WriteFile(path, []byte("existing\n"), 0o600))
	assert.Error(t, run(false))
	content, err := os.ReadFile(path)
	assert.NoError(t, err)
	assert.Equal(t, "existing\n", string(content))
	assert.NoError(t, run(true))
	content, err = os.ReadFile(path)
	assert.NoError(t, err)
	assert.Equal(t, string(created), string(content))
}
