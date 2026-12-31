package discovery

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kyverno/chainsaw/pkg/apis/v1alpha1"
	"github.com/kyverno/chainsaw/pkg/model"
	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestLoadTest(t *testing.T) {
	basePath := "../../testdata/discovery"
	tests := []struct {
		name     string
		fileName string
		path     string
		want     []Test
		wantErr  bool
	}{{
		name:     "invalid path",
		fileName: "chainsaw-test.yaml",
		path:     "/invalid",
		want:     nil,
		wantErr:  true,
	}, {
		name:     "no path",
		fileName: "chainsaw-test.yaml",
		path:     "",
		want:     nil,
		wantErr:  true,
	}, {
		name:     "test",
		fileName: "chainsaw-test.yaml",
		path:     filepath.Join(basePath, "test"),
		want: []Test{{
			BasePath: "../../testdata/discovery/test",
			Test: &model.Test{
				TypeMeta: metav1.TypeMeta{
					APIVersion: "chainsaw.kyverno.io/v1alpha1",
					Kind:       "Test",
				},
				ObjectMeta: metav1.ObjectMeta{
					Name: "test",
				},
				Spec: v1alpha1.TestSpec{
					Steps: []v1alpha1.TestStep{{
						Name: "create configmap",
						TestStepSpec: v1alpha1.TestStepSpec{
							Try: []v1alpha1.Operation{
								{
									Apply: &v1alpha1.Apply{
										ActionResourceRef: v1alpha1.ActionResourceRef{
											FileRef: v1alpha1.FileRef{
												File: "configmap.yaml",
											},
										},
									},
								},
							},
						},
					}, {
						Name: "assert configmap",
						TestStepSpec: v1alpha1.TestStepSpec{
							Try: []v1alpha1.Operation{{
								Assert: &v1alpha1.Assert{
									ActionCheckRef: v1alpha1.ActionCheckRef{
										FileRef: v1alpha1.FileRef{
											File: "configmap.yaml",
										},
									},
								},
							}},
						},
					}},
				},
			},
		}},
		wantErr: false,
	}, {
		name:     "test (no extension - yaml)",
		fileName: "chainsaw-test",
		path:     filepath.Join(basePath, "test"),
		want: []Test{{
			BasePath: "../../testdata/discovery/test",
			Test: &model.Test{
				TypeMeta: metav1.TypeMeta{
					APIVersion: "chainsaw.kyverno.io/v1alpha1",
					Kind:       "Test",
				},
				ObjectMeta: metav1.ObjectMeta{
					Name: "test",
				},
				Spec: v1alpha1.TestSpec{
					Steps: []v1alpha1.TestStep{{
						Name: "create configmap",
						TestStepSpec: v1alpha1.TestStepSpec{
							Try: []v1alpha1.Operation{
								{
									Apply: &v1alpha1.Apply{
										ActionResourceRef: v1alpha1.ActionResourceRef{
											FileRef: v1alpha1.FileRef{
												File: "configmap.yaml",
											},
										},
									},
								},
							},
						},
					}, {
						Name: "assert configmap",
						TestStepSpec: v1alpha1.TestStepSpec{
							Try: []v1alpha1.Operation{{
								Assert: &v1alpha1.Assert{
									ActionCheckRef: v1alpha1.ActionCheckRef{
										FileRef: v1alpha1.FileRef{
											File: "configmap.yaml",
										},
									},
								},
							}},
						},
					}},
				},
			},
		}},
		wantErr: false,
	}, {
		name:     "test (no extension - yml)",
		fileName: "chainsaw-test",
		path:     filepath.Join(basePath, "test-yml"),
		want: []Test{{
			BasePath: "../../testdata/discovery/test-yml",
			Test: &model.Test{
				TypeMeta: metav1.TypeMeta{
					APIVersion: "chainsaw.kyverno.io/v1alpha1",
					Kind:       "Test",
				},
				ObjectMeta: metav1.ObjectMeta{
					Name: "test",
				},
				Spec: v1alpha1.TestSpec{
					Steps: []v1alpha1.TestStep{{
						Name: "create configmap",
						TestStepSpec: v1alpha1.TestStepSpec{
							Try: []v1alpha1.Operation{
								{
									Apply: &v1alpha1.Apply{
										ActionResourceRef: v1alpha1.ActionResourceRef{
											FileRef: v1alpha1.FileRef{
												File: "configmap.yaml",
											},
										},
									},
								},
							},
						},
					}, {
						Name: "assert configmap",
						TestStepSpec: v1alpha1.TestStepSpec{
							Try: []v1alpha1.Operation{{
								Assert: &v1alpha1.Assert{
									ActionCheckRef: v1alpha1.ActionCheckRef{
										FileRef: v1alpha1.FileRef{
											File: "configmap.yaml",
										},
									},
								},
							}},
						},
					}},
				},
			},
		}},
		wantErr: false,
	}, {
		name:     "manifests",
		fileName: "chainsaw-test.yaml",
		path:     filepath.Join(basePath, "manifests"),
		want: []Test{{
			BasePath: "../../testdata/discovery/manifests",
			Test: &model.Test{
				TypeMeta: metav1.TypeMeta{
					APIVersion: "chainsaw.kyverno.io/v1alpha1",
					Kind:       "Test",
				},
				ObjectMeta: metav1.ObjectMeta{
					Name: "manifests",
				},
				Spec: v1alpha1.TestSpec{
					Steps: []v1alpha1.TestStep{{
						Name: "step-01",
						TestStepSpec: v1alpha1.TestStepSpec{
							Try: []v1alpha1.Operation{{
								Apply: &v1alpha1.Apply{
									ActionResourceRef: v1alpha1.ActionResourceRef{
										FileRef: v1alpha1.FileRef{
											File: "01-configmap.yaml",
										},
									},
								},
							}, {
								Assert: &v1alpha1.Assert{
									ActionCheckRef: v1alpha1.ActionCheckRef{
										FileRef: v1alpha1.FileRef{
											File: "01-assert.yaml",
										},
									},
								},
							}, {
								Error: &v1alpha1.Error{
									ActionCheckRef: v1alpha1.ActionCheckRef{
										FileRef: v1alpha1.FileRef{
											File: "01-errors.yaml",
										},
									},
								},
							}},
						},
					}},
				},
			},
		}},
		wantErr: false,
	}, {
		name:     "empty test",
		fileName: "",
		path:     filepath.Join(basePath, "empty-test"),
		want:     nil,
		wantErr:  false,
	}, {
		name:     "multiple tests",
		fileName: "chainsaw-test.yaml",
		path:     filepath.Join(basePath, "multiple-tests"),
		want: []Test{{
			BasePath: "../../testdata/discovery/multiple-tests",
			Test: &model.Test{
				TypeMeta: metav1.TypeMeta{
					APIVersion: "chainsaw.kyverno.io/v1alpha1",
					Kind:       "Test",
				},
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-1",
				},
				Spec: v1alpha1.TestSpec{
					Steps: []v1alpha1.TestStep{{
						Name: "create configmap",
						TestStepSpec: v1alpha1.TestStepSpec{
							Try: []v1alpha1.Operation{
								{
									Apply: &v1alpha1.Apply{
										ActionResourceRef: v1alpha1.ActionResourceRef{
											FileRef: v1alpha1.FileRef{
												File: "configmap.yaml",
											},
										},
									},
								},
							},
						},
					}, {
						Name: "assert configmap",
						TestStepSpec: v1alpha1.TestStepSpec{
							Try: []v1alpha1.Operation{{
								Assert: &v1alpha1.Assert{
									ActionCheckRef: v1alpha1.ActionCheckRef{
										FileRef: v1alpha1.FileRef{
											File: "configmap.yaml",
										},
									},
								},
							}},
						},
					}},
				},
			},
		}, {
			BasePath: "../../testdata/discovery/multiple-tests",
			Test: &model.Test{
				TypeMeta: metav1.TypeMeta{
					APIVersion: "chainsaw.kyverno.io/v1alpha1",
					Kind:       "Test",
				},
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-2",
				},
				Spec: v1alpha1.TestSpec{
					Steps: []v1alpha1.TestStep{{
						Name: "create configmap",
						TestStepSpec: v1alpha1.TestStepSpec{
							Try: []v1alpha1.Operation{
								{
									Apply: &v1alpha1.Apply{
										ActionResourceRef: v1alpha1.ActionResourceRef{
											FileRef: v1alpha1.FileRef{
												File: "configmap.yaml",
											},
										},
									},
								},
							},
						},
					}, {
						Name: "assert configmap",
						TestStepSpec: v1alpha1.TestStepSpec{
							Try: []v1alpha1.Operation{{
								Assert: &v1alpha1.Assert{
									ActionCheckRef: v1alpha1.ActionCheckRef{
										FileRef: v1alpha1.FileRef{
											File: "configmap.yaml",
										},
									},
								},
							}},
						},
					}},
				},
			},
		}},
		wantErr: false,
	}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := LoadTest(tt.fileName, tt.path, false)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_compareStepKeys(t *testing.T) {
	tests := []struct{ a, b string; want int }{
		{a: "2", b: "10", want: -1},
		{a: "10", b: "2", want: 1},
		{a: "2", b: "2", want: 0},
		{a: "0002", b: "2", want: -1},
		{a: "2", b: "0002", want: 1},
		{a: "0", b: "00", want: -1},
		{a: "00", b: "0", want: 1},
		{a: "0", b: "1", want: -1},
		{a: "999999999999999999999999999999", b: "1000000000000000000000000000000", want: -1},
		{a: "1000000000000000000000000000000", b: "999999999999999999999999999999", want: 1},
		{a: "000999999999999999999999999999999", b: "999999999999999999999999999999", want: -1},
		{a: "123456789012345678901234567890", b: "123456789012345678901234567891", want: -1},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, compareStepKeys(tt.a, tt.b), "compareStepKeys(%q, %q)", tt.a, tt.b)
	}
}

func TestLoadTest_conventionalStepOrdering(t *testing.T) {
	dir := t.TempDir()
	keys := []string{"10", "1000000000000000000000000000000", "2", "1", "999999999999999999999999999999", "0001"}
	for _, key := range keys {
		content := "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: cm-" + key + "\n"
		assert.NoError(t, os.WriteFile(filepath.Join(dir, key+"-configmap.yaml"), []byte(content), 0o600))
	}
	got, err := LoadTest("chainsaw-test.yaml", dir, false)
	assert.NoError(t, err)
	if assert.Len(t, got, 1) {
		names := make([]string, 0, len(got[0].Test.Spec.Steps))
		for _, step := range got[0].Test.Spec.Steps {
			names = append(names, step.Name)
		}
		assert.Equal(t, []string{"step-0001", "step-1", "step-2", "step-10", "step-999999999999999999999999999999", "step-1000000000000000000000000000000"}, names)
	}
}

func Test_tryLoadTest(t *testing.T) {
	dir := t.TempDir()
	fileName := "chainsaw-test.yaml"
	filePath := filepath.Join(dir, fileName)
	_, err := os.Create(filePath)
	if err != nil {
		t.Fatalf("Failed to create file: %v", err)
	}
	err = os.Chmod(filePath, 0o000)
	if err != nil {
		t.Fatalf("Failed to change file permissions: %v", err)
	}
	_, err = tryLoadTestFile(filePath, false)
	assert.Error(t, err)
}

func TestLoadTest_absoluteTestFile(t *testing.T) {
	absFile, err := filepath.Abs("../../testdata/discovery/test/chainsaw-test.yaml")
	if err != nil {
		t.Fatalf("Failed to resolve absolute path: %v", err)
	}
	// absolute filename is used as-is, independent of the test-dir argument
	got, err := LoadTest(absFile, "../../testdata/discovery/manifests", false)
	assert.NoError(t, err)
	assert.Len(t, got, 1)
	assert.Equal(t, "test", got[0].Test.Name)
	// absolute path that doesn't exist must not fall through to step-file discovery
	missing := filepath.Join(t.TempDir(), "does-not-exist.yaml")
	got, err = LoadTest(missing, "../../testdata/discovery/manifests", false)
	assert.NoError(t, err)
	assert.Nil(t, got)
}
