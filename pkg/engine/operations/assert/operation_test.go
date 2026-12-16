package assert

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kyverno/chainsaw/pkg/apis"
	"github.com/kyverno/chainsaw/pkg/client"
	tclient "github.com/kyverno/chainsaw/pkg/client/testing"
	"github.com/kyverno/chainsaw/pkg/engine/namespacer"
	tnamespacer "github.com/kyverno/chainsaw/pkg/engine/namespacer/testing"
	"github.com/kyverno/chainsaw/pkg/logging"
	"github.com/kyverno/chainsaw/pkg/mocks"
	"github.com/stretchr/testify/assert"
	kerror "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

func Test_operationAssert(t *testing.T) {
	tests := []struct {
		name         string
		expected     unstructured.Unstructured
		client       *tclient.FakeClient
		namespacer   func(c client.Client) namespacer.Namespacer
		expectedLogs []string
		expectErr    bool
	}{{
		name: "Successful match using Get",
		expected: unstructured.Unstructured{
			Object: map[string]any{
				"apiVersion": "v1",
				"kind":       "Pod",
				"metadata": map[string]any{
					"name": "test-pod",
				},
			},
		},
		client: &tclient.FakeClient{
			GetFn: func(ctx context.Context, _ int, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
				t.Helper()
				obj.(*unstructured.Unstructured).Object = map[string]any{
					"apiVersion": "v1",
					"kind":       "Pod",
					"metadata": map[string]any{
						"name": "test-pod",
					},
				}
				return nil
			},
		},
		expectedLogs: []string{"ASSERT: RUN - []", "ASSERT: DONE - []"},
	}, {
		name: "Failed match using Get",
		expected: unstructured.Unstructured{
			Object: map[string]any{
				"apiVersion": "v1",
				"kind":       "Pod",
				"metadata": map[string]any{
					"name": "test-pod",
				},
				"spec": map[string]any{
					"containers": []any{
						map[string]any{
							"name":  "test-container",
							"image": "test-image",
						},
					},
				},
			},
		},
		client: &tclient.FakeClient{
			GetFn: func(ctx context.Context, _ int, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
				t.Helper()
				obj.(*unstructured.Unstructured).Object = map[string]any{
					"apiVersion": "v1",
					"kind":       "Pod",
					"metadata": map[string]any{
						"name": "test-pod",
					},
					"spec": map[string]any{
						"containers": []any{
							map[string]any{
								"name":  "fake-container",
								"image": "fake-image",
							},
						},
					},
				}
				return nil
			},
		},
		expectErr: true,
		expectedLogs: []string{
			"ASSERT: RUN - []",
			"ASSERT: ERROR - [=== ERROR\n---------------\nv1/Pod/test-pod\n---------------\n* spec.containers[0].image: Invalid value: \"fake-image\": Expected value: \"test-image\"\n* spec.containers[0].name: Invalid value: \"fake-container\": Expected value: \"test-container\"\n\n--- expected\n+++ actual\n@@ -4,6 +4,6 @@\n   name: test-pod\n spec:\n   containers:\n-  - image: test-image\n-    name: test-container\n+  - image: fake-image\n+    name: fake-container\n \n\ncontext deadline exceeded]",
		},
	}, {
		name: "Not found using Get",
		expected: unstructured.Unstructured{
			Object: map[string]any{
				"apiVersion": "v1",
				"kind":       "Pod",
				"metadata": map[string]any{
					"name": "test-pod",
				},
			},
		},
		client: &tclient.FakeClient{
			GetFn: func(ctx context.Context, _ int, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
				t.Helper()
				obj.(*unstructured.Unstructured).Object = nil
				return kerror.NewNotFound(schema.GroupResource{Group: "", Resource: "pods"}, "test-pod")
			},
		},
		expectErr:    true,
		expectedLogs: []string{"ASSERT: RUN - []", "ASSERT: ERROR - [=== ERROR\nactual resource not found\ncontext deadline exceeded]"},
	}, {
		name: "Bad assert",
		expected: unstructured.Unstructured{
			Object: map[string]any{
				"apiVersion": "v1",
				"kind":       "Pod",
				"metadata": map[string]any{
					"name": "test-pod",
				},
				"spec": map[string]any{
					"(foo('bar'))": "test-pod",
				},
			},
		},
		client: &tclient.FakeClient{
			GetFn: func(ctx context.Context, _ int, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
				t.Helper()
				obj.(*unstructured.Unstructured).Object = map[string]any{
					"apiVersion": "v1",
					"kind":       "Pod",
					"metadata": map[string]any{
						"name": "test-pod",
					},
					"spec": map[string]any{},
				}
				return nil
			},
		},
		expectedLogs: []string{"ASSERT: RUN - []", "ASSERT: ERROR - [=== ERROR\nspec.(foo('bar')): Internal error: unknown function: foo]"},
		expectErr:    true,
	}, {
		name: "Bad projection",
		expected: unstructured.Unstructured{
			Object: map[string]any{
				"apiVersion": "v1",
				"kind":       "Pod",
				"metadata": map[string]any{
					"name": "test-pod",
				},
				"spec": map[string]any{
					"foo": "bar",
				},
			},
		},
		client: &tclient.FakeClient{
			GetFn: func(ctx context.Context, _ int, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
				t.Helper()
				obj.(*unstructured.Unstructured).Object = map[string]any{
					"apiVersion": "v1",
					"kind":       "Pod",
					"metadata": map[string]any{
						"name": "test-pod",
					},
					"spec": map[string]any{},
				}
				return nil
			},
		},
		expectedLogs: []string{"ASSERT: RUN - []", "ASSERT: ERROR - [=== ERROR\n---------------\nv1/Pod/test-pod\n---------------\n* spec.foo: Required value: field not found in the input object\n\n--- expected\n+++ actual\n@@ -2,6 +2,5 @@\n kind: Pod\n metadata:\n   name: test-pod\n-spec:\n-  foo: bar\n+spec: {}\n \n\ncontext deadline exceeded]"},
		expectErr:    true,
	}, {
		name: "Successful match using List",
		expected: unstructured.Unstructured{
			Object: map[string]any{
				"apiVersion": "apps/v1",
				"kind":       "Deployment",
				"metadata": map[string]any{
					"namespace": "test-ns",
					"labels": map[string]any{
						"app": "my-app",
					},
				},
			},
		},
		client: &tclient.FakeClient{
			ListFn: func(ctx context.Context, _ int, list client.ObjectList, opts ...client.ListOption) error {
				t.Helper()
				uList := list.(*unstructured.UnstructuredList)
				uList.Items = append(uList.Items, unstructured.Unstructured{
					Object: map[string]any{
						"apiVersion": "apps/v1",
						"kind":       "Deployment",
						"metadata": map[string]any{
							"namespace": "test-ns",
							"labels": map[string]any{
								"app": "my-app",
							},
						},
					},
				})
				return nil
			},
		},
		expectedLogs: []string{"ASSERT: RUN - []", "ASSERT: DONE - []"},
	}, {
		name: "No resources found using List",
		expected: unstructured.Unstructured{
			Object: map[string]any{
				"apiVersion": "v1",
				"kind":       "Pod",
				"metadata": map[string]any{
					"namespace": "test-ns",
					"labels": map[string]any{
						"app": "my-app",
					},
				},
				"spec": map[string]any{
					"containers": []any{
						map[string]any{
							"name":  "test-container",
							"image": "test-image",
						},
					},
				},
			},
		},
		client: &tclient.FakeClient{
			ListFn: func(ctx context.Context, _ int, list client.ObjectList, opts ...client.ListOption) error {
				t.Helper()
				uList := list.(*unstructured.UnstructuredList)
				uList.Items = nil
				return nil
			},
		},
		expectErr:    true,
		expectedLogs: []string{"ASSERT: RUN - []", "ASSERT: ERROR - [=== ERROR\ncontext deadline exceeded\nno actual resource found]"},
	}, {
		name: "List operation fails",
		expected: unstructured.Unstructured{
			Object: map[string]any{
				"apiVersion": "apps/v1",
				"kind":       "Deployment",
				"metadata": map[string]any{
					"namespace": "test-ns",
					"labels": map[string]any{
						"app": "my-app",
					},
				},
			},
		},
		client: &tclient.FakeClient{
			ListFn: func(ctx context.Context, _ int, list client.ObjectList, opts ...client.ListOption) error {
				t.Helper()
				return errors.New("internal server error")
			},
		},
		expectErr:    true,
		expectedLogs: []string{"ASSERT: RUN - []", "ASSERT: ERROR - [=== ERROR\ncontext deadline exceeded\ninternal server error]"},
	}, {
		name: "List operation fails with permanent error",
		expected: unstructured.Unstructured{
			Object: map[string]any{
				"apiVersion": "apps/v1",
				"kind":       "Deployment",
				"metadata": map[string]any{
					"namespace": "test-ns",
					"labels": map[string]any{
						"app": "my-app",
					},
				},
			},
		},
		client: &tclient.FakeClient{
			ListFn: func(ctx context.Context, _ int, list client.ObjectList, opts ...client.ListOption) error {
				t.Helper()
				return kerror.NewBadRequest("invalid request")
			},
		},
		expectErr:    true,
		expectedLogs: []string{"ASSERT: RUN - []", "ASSERT: ERROR - [=== ERROR\ninvalid request]"},
	}, {
		name: "with namespacer",
		expected: unstructured.Unstructured{
			Object: map[string]any{
				"apiVersion": "apps/v1",
				"kind":       "Deployment",
				"metadata": map[string]any{
					"labels": map[string]any{
						"app": "my-app",
					},
				},
			},
		},
		client: &tclient.FakeClient{
			ListFn: func(ctx context.Context, _ int, list client.ObjectList, opts ...client.ListOption) error {
				assert.Contains(t, opts, client.InNamespace("bar"))
				uList := list.(*unstructured.UnstructuredList)
				uList.Items = append(uList.Items, unstructured.Unstructured{
					Object: map[string]any{
						"apiVersion": "apps/v1",
						"kind":       "Deployment",
						"metadata": map[string]any{
							"namespace": "bar",
							"labels": map[string]any{
								"app": "my-app",
							},
						},
					},
				})
				return nil
			},
			IsObjectNamespacedFn: func(int, runtime.Object) (bool, error) {
				return true, nil
			},
		},
		namespacer: func(c client.Client) namespacer.Namespacer {
			return namespacer.New("bar")
		},
		expectedLogs: []string{"ASSERT: RUN - []", "ASSERT: DONE - []"},
	}, {
		name: "with namespacer error",
		expected: unstructured.Unstructured{
			Object: map[string]any{
				"apiVersion": "apps/v1",
				"kind":       "Deployment",
				"metadata": map[string]any{
					"labels": map[string]any{
						"app": "my-app",
					},
				},
			},
		},
		client: &tclient.FakeClient{
			IsObjectNamespacedFn: func(int, runtime.Object) (bool, error) {
				return true, nil
			},
		},
		namespacer: func(c client.Client) namespacer.Namespacer {
			return &tnamespacer.FakeNamespacer{
				ApplyFn: func(call int, client client.Client, obj client.Object) error {
					return errors.New("namespacer error")
				},
			}
		},
		expectErr:    true,
		expectedLogs: []string{"ASSERT: ERROR - [=== ERROR\nnamespacer error]"},
	}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			var nspacer namespacer.Namespacer
			if tt.namespacer != nil {
				nspacer = tt.namespacer(tt.client)
			}
			operation := New(
				apis.DefaultCompilers,
				tt.client,
				tt.expected,
				nspacer,
				false,
			)
			logger := &mocks.Logger{}
			outputs, err := operation.Exec(logging.WithLogger(ctx, logger), nil)
			assert.Nil(t, outputs)
			if tt.expectErr {
				assert.NotNil(t, err)
			} else {
				assert.Nil(t, err)
			}
			assert.Equal(t, tt.expectedLogs, logger.Logs)
		})
	}
}

func Test_operationAssertRetriesTransientReadErrors(t *testing.T) {
	calls := 0
	expected := unstructured.Unstructured{
		Object: map[string]any{
			"apiVersion": "apps/v1",
			"kind":       "Deployment",
			"metadata": map[string]any{
				"namespace": "test-ns",
				"labels": map[string]any{
					"app": "my-app",
				},
			},
		},
	}
	c := &tclient.FakeClient{
		ListFn: func(ctx context.Context, _ int, list client.ObjectList, opts ...client.ListOption) error {
			t.Helper()
			calls++
			switch calls {
			case 1:
				return kerror.NewServiceUnavailable("service unavailable")
			case 2:
				return kerror.NewUnauthorized("token expired")
			}
			uList := list.(*unstructured.UnstructuredList)
			uList.Items = append(uList.Items, unstructured.Unstructured{
				Object: map[string]any{
					"apiVersion": "apps/v1",
					"kind":       "Deployment",
					"metadata": map[string]any{
						"namespace": "test-ns",
						"labels": map[string]any{
							"app": "my-app",
						},
					},
				},
			})
			return nil
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	operation := New(apis.DefaultCompilers, c, expected, nil, false)
	logger := &mocks.Logger{}
	outputs, err := operation.Exec(logging.WithLogger(ctx, logger), nil)
	assert.Nil(t, outputs)
	assert.NoError(t, err)
	assert.Equal(t, []string{"ASSERT: RUN - []", "ASSERT: DONE - []"}, logger.Logs)
	assert.GreaterOrEqual(t, calls, 3)
}

func Test_operationAssertDiscardsPreviousPollErrors(t *testing.T) {
	calls := 0
	expected := unstructured.Unstructured{
		Object: map[string]any{
			"apiVersion": "apps/v1",
			"kind":       "Deployment",
			"metadata": map[string]any{
				"namespace": "test-ns",
				"labels": map[string]any{
					"app": "my-app",
				},
			},
		},
	}
	c := &tclient.FakeClient{
		ListFn: func(ctx context.Context, _ int, list client.ObjectList, opts ...client.ListOption) error {
			t.Helper()
			calls++
			if calls == 1 {
				return kerror.NewServiceUnavailable("service unavailable")
			}
			return kerror.NewBadRequest("invalid request")
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	operation := New(apis.DefaultCompilers, c, expected, nil, false)
	logger := &mocks.Logger{}
	_, err := operation.Exec(logging.WithLogger(ctx, logger), nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid request")
	assert.NotContains(t, err.Error(), "service unavailable")
	assert.Equal(t, []string{"ASSERT: RUN - []", "ASSERT: ERROR - [=== ERROR\ninvalid request]"}, logger.Logs)
}

func Test_operationAssertIncludesContextErrorWithReadError(t *testing.T) {
	expected := unstructured.Unstructured{
		Object: map[string]any{
			"apiVersion": "apps/v1",
			"kind":       "Deployment",
			"metadata": map[string]any{
				"namespace": "test-ns",
				"labels": map[string]any{
					"app": "my-app",
				},
			},
		},
	}
	c := &tclient.FakeClient{
		ListFn: func(ctx context.Context, _ int, list client.ObjectList, opts ...client.ListOption) error {
			t.Helper()
			<-ctx.Done()
			return errors.New("read failed")
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	operation := New(apis.DefaultCompilers, c, expected, nil, false)
	logger := &mocks.Logger{}
	_, err := operation.Exec(logging.WithLogger(ctx, logger), nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "read failed")
	assert.Contains(t, err.Error(), "context deadline exceeded")
}
