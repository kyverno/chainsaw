package operations

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/kyverno/chainsaw/pkg/apis"
	"github.com/kyverno/chainsaw/pkg/apis/v1alpha1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

const testConfigMapYAML = `apiVersion: v1
kind: ConfigMap
metadata:
  name: test-cm
data:
  key: value
`

const testPartialCheckYAML = `metadata:
  name: test-cm
data:
  key: value
`

func writeTestFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func startYAMLServer(t *testing.T, body string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, err := io.WriteString(w, body)
		assert.NoError(t, err)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func Test_fileRefOrResource(t *testing.T) {
	baseDir := t.TempDir()
	otherDir := t.TempDir()

	writeTestFile(t, baseDir, "rel.yaml", testConfigMapYAML)
	absFile := writeTestFile(t, otherDir, "abs.yaml", testConfigMapYAML)
	srvURL := startYAMLServer(t, testConfigMapYAML)

	inlineProj := &unstructured.Unstructured{
		Object: map[string]any{
			"apiVersion": "v1",
			"kind":       "ConfigMap",
			"metadata":   map[string]any{"name": "inline-cm"},
		},
	}

	tests := []struct {
		name     string
		ref      v1alpha1.ActionResourceRef
		bindings apis.Bindings
		wantName string
		wantErr  string
	}{
		{
			name:     "inline resource",
			ref:      v1alpha1.ActionResourceRef{Resource: inlineProj},
			bindings: apis.NewBindings(),
			wantName: "inline-cm",
		},
		{
			name:     "relative path",
			ref:      v1alpha1.ActionResourceRef{FileRef: v1alpha1.FileRef{File: "rel.yaml"}},
			bindings: apis.NewBindings(),
			wantName: "test-cm",
		},
		{
			name:     "absolute path",
			ref:      v1alpha1.ActionResourceRef{FileRef: v1alpha1.FileRef{File: v1alpha1.Expression(absFile)}},
			bindings: apis.NewBindings(),
			wantName: "test-cm",
		},
		{
			name:     "absolute path from binding",
			ref:      v1alpha1.ActionResourceRef{FileRef: v1alpha1.FileRef{File: "($path)"}},
			bindings: apis.NewBindings().Register("$path", apis.NewBinding(absFile)),
			wantName: "test-cm",
		},
		{
			name:     "http url",
			ref:      v1alpha1.ActionResourceRef{FileRef: v1alpha1.FileRef{File: v1alpha1.Expression(srvURL)}},
			bindings: apis.NewBindings(),
			wantName: "test-cm",
		},
		{
			name:     "neither file nor resource",
			ref:      v1alpha1.ActionResourceRef{},
			bindings: apis.NewBindings(),
			wantErr:  "file or resource must be set",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := fileRefOrResource(t.Context(), tt.ref, baseDir, apis.DefaultCompilers, tt.bindings)
			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			require.Len(t, got, 1)
			assert.Equal(t, tt.wantName, got[0].GetName())
		})
	}
}

func Test_fileRefOrCheck(t *testing.T) {
	baseDir := t.TempDir()
	otherDir := t.TempDir()

	writeTestFile(t, baseDir, "rel-check.yaml", testPartialCheckYAML)
	absCheckFile := writeTestFile(t, otherDir, "abs-check.yaml", testPartialCheckYAML)
	srvURL := startYAMLServer(t, testPartialCheckYAML)
	inlineCheck := v1alpha1.NewProjection(map[string]any{
		"metadata": map[string]any{"name": "inline-check"},
	})

	tests := []struct {
		name     string
		ref      v1alpha1.ActionCheckRef
		bindings apis.Bindings
		wantName string
		wantErr  string
	}{
		{
			name:     "inline check",
			ref:      v1alpha1.ActionCheckRef{Check: &inlineCheck},
			bindings: apis.NewBindings(),
			wantName: "inline-check",
		},
		{
			name:     "relative path",
			ref:      v1alpha1.ActionCheckRef{FileRef: v1alpha1.FileRef{File: "rel-check.yaml"}},
			bindings: apis.NewBindings(),
			wantName: "test-cm",
		},
		{
			name:     "absolute path partial manifest",
			ref:      v1alpha1.ActionCheckRef{FileRef: v1alpha1.FileRef{File: v1alpha1.Expression(absCheckFile)}},
			bindings: apis.NewBindings(),
			wantName: "test-cm",
		},
		{
			name:     "absolute path from binding",
			ref:      v1alpha1.ActionCheckRef{FileRef: v1alpha1.FileRef{File: "($path)"}},
			bindings: apis.NewBindings().Register("$path", apis.NewBinding(absCheckFile)),
			wantName: "test-cm",
		},
		{
			name:     "http url",
			ref:      v1alpha1.ActionCheckRef{FileRef: v1alpha1.FileRef{File: v1alpha1.Expression(srvURL)}},
			bindings: apis.NewBindings(),
			wantName: "test-cm",
		},
		{
			name:     "neither file nor check",
			ref:      v1alpha1.ActionCheckRef{},
			bindings: apis.NewBindings(),
			wantErr:  "file or resource must be set",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := fileRefOrCheck(t.Context(), tt.ref, baseDir, apis.DefaultCompilers, tt.bindings)
			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			require.Len(t, got, 1)
			assert.Equal(t, tt.wantName, got[0].GetName())
		})
	}
}
