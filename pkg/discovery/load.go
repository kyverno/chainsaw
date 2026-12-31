package discovery

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/kyverno/chainsaw/pkg/apis/v1alpha1"
	"github.com/kyverno/chainsaw/pkg/loaders/steptemplate"
	"github.com/kyverno/chainsaw/pkg/loaders/test"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// CompareStepKeys orders conventional step keys, which are digit strings,
// by numeric value without converting them to an integer, so keys of any
// length cannot overflow. After trimming leading zeros, a longer digit
// string is the larger number; equal-length strings compare lexically.
// Numerically equal keys fall back to lexical order for determinism.
func CompareStepKeys(a, b string) int {
	an := strings.TrimLeft(a, "0")
	bn := strings.TrimLeft(b, "0")
	if len(an) != len(bn) {
		if len(an) < len(bn) {
			return -1
		}
		return 1
	}
	if c := strings.Compare(an, bn); c != 0 {
		return c
	}
	return strings.Compare(a, b)
}

func tryLoadTestFile(file string, remarshal bool) ([]*v1alpha1.Test, error) {
	if _, err := os.Stat(file); err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	tests, err := test.Load(file, remarshal)
	if err != nil {
		return nil, err
	}
	return tests, nil
}

func tryLoadTestFiles(fileName string, path string, remarshal bool) ([]*v1alpha1.Test, error) {
	resolve := func(name string) string {
		if filepath.IsAbs(name) {
			return name
		}
		return filepath.Join(path, name)
	}
	if filepath.Ext(fileName) != "" {
		return tryLoadTestFile(resolve(fileName), remarshal)
	}
	tests, err := tryLoadTestFile(resolve(fileName+".yaml"), remarshal)
	if err != nil {
		return nil, err
	}
	if tests != nil {
		return tests, nil
	}
	return tryLoadTestFile(resolve(fileName+".yml"), remarshal)
}

func LoadTest(fileName string, path string, remarshal bool) ([]Test, error) {
	// first, try to load a test manifest
	if path == "" {
		return nil, errors.New("path must be specified")
	}
	var tests []Test
	if fileName != "" {
		apiTests, err := tryLoadTestFiles(fileName, path, remarshal)
		if err != nil {
			return nil, err
		}
		if len(apiTests) != 0 {
			for _, apiTest := range apiTests {
				for step := range apiTest.Spec.Steps {
					step := &apiTest.Spec.Steps[step]
					if step.Use != nil {
						steptpl, err := steptemplate.Load(filepath.Join(path, step.Use.Template), remarshal)
						if err != nil {
							return nil, err
						}
						if len(steptpl) != 1 {
							return nil, errors.New("step template not found or multiple templates exist")
						}
						template := steptpl[0]
						step.Bindings = append(step.Bindings, template.Spec.Bindings...)
						step.Bindings = append(step.Bindings, step.Use.With.Bindings...)
						step.Try = append(step.Try, template.Spec.Try...)
						step.Catch = append(step.Catch, template.Spec.Catch...)
						step.Finally = append(step.Finally, template.Spec.Finally...)
						step.Cleanup = append(step.Cleanup, template.Spec.Cleanup...)
						step.Use = nil
					}
				}
			}
			for _, apiTest := range apiTests {
				tests = append(tests, Test{
					Test:     apiTest,
					BasePath: path,
					Err:      nil,
				})
			}
			return tests, nil
		}
		// an absolute path points at a single specific file - don't fall back to
		// per-folder step discovery which would ignore the path entirely
		if filepath.IsAbs(fileName) {
			return nil, nil
		}
	}
	// next, look at files
	steps, err := TryFindStepFiles(path)
	if err != nil {
		return nil, err
	}
	if len(steps) == 0 {
		return nil, nil
	}
	test := &v1alpha1.Test{
		TypeMeta: metav1.TypeMeta{
			APIVersion: v1alpha1.GroupVersion.String(),
			Kind:       "Test",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name: strings.ToLower(strings.ReplaceAll(filepath.Base(path), "_", "-")),
		},
	}
	for _, key := range slices.SortedFunc(maps.Keys(steps), CompareStepKeys) {
		step := v1alpha1.TestStep{
			Name: fmt.Sprintf("step-%s", key),
		}
		for _, file := range steps[key].OtherFiles {
			step.Try = append(step.Try, v1alpha1.Operation{
				Apply: &v1alpha1.Apply{
					ActionResourceRef: v1alpha1.ActionResourceRef{
						FileRef: v1alpha1.FileRef{
							File: v1alpha1.Expression(file),
						},
					},
				},
			})
		}
		for _, file := range steps[key].AssertFiles {
			step.Try = append(step.Try, v1alpha1.Operation{
				Assert: &v1alpha1.Assert{
					ActionCheckRef: v1alpha1.ActionCheckRef{
						FileRef: v1alpha1.FileRef{
							File: v1alpha1.Expression(file),
						},
					},
				},
			})
		}
		for _, file := range steps[key].ErrorFiles {
			step.Try = append(step.Try, v1alpha1.Operation{
				Error: &v1alpha1.Error{
					ActionCheckRef: v1alpha1.ActionCheckRef{
						FileRef: v1alpha1.FileRef{
							File: v1alpha1.Expression(file),
						},
					},
				},
			})
		}
		test.Spec.Steps = append(test.Spec.Steps, step)
	}
	tests = append(tests, Test{
		Test:     test,
		BasePath: path,
		Err:      nil,
	})
	return tests, nil
}
