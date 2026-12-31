package mutate

import (
	"context"
	"fmt"
	"reflect"

	"github.com/kyverno/chainsaw/pkg/apis"
	"github.com/kyverno/kyverno-json/pkg/core/compilers"
	reflectutils "github.com/kyverno/kyverno-json/pkg/utils/reflect"
	"k8s.io/apimachinery/pkg/util/validation/field"
)

func Parse(ctx context.Context, mutation any) Mutation {
	switch reflectutils.GetKind(mutation) {
	case reflect.Slice:
		node := sliceNode{}
		valueOf := reflect.ValueOf(mutation)
		for i := 0; i < valueOf.Len(); i++ {
			node = append(node, Parse(ctx, valueOf.Index(i).Interface()))
		}
		return node
	case reflect.Map:
		node := mapNode{}
		iter := reflect.ValueOf(mutation).MapRange()
		for iter.Next() {
			node[iter.Key().Interface()] = Parse(ctx, iter.Value().Interface())
		}
		return node
	default:
		return scalarNode{mutation}
	}
}

// mapNode is used to represent a map of mutations. Keys are not necessarily
// strings (for example when decoded from YAML) and are converted later.
type mapNode map[any]Mutation

func (m mapNode) mutate(ctx context.Context, compilers compilers.Compilers, path *field.Path, value any, bindings apis.Bindings) (any, error) {
	out := map[any]any{}
	for k, v := range m {
		var existing any
		if value != nil {
			mapValue := mapIndex(value, k)
			if mapValue.IsValid() {
				existing = mapValue.Interface()
			}
		}
		mutated, err := v.mutate(ctx, compilers, path.Key(fmt.Sprint(k)), existing, bindings)
		if err != nil {
			return nil, err
		}
		out[k] = mutated
	}
	return out, nil
}

// mapIndex looks k up in value, which is expected to be a map. When the
// existing map has string keys and k is not a string, the stringified key
// is used, matching the key conversion applied to the mutation result, so
// a non-string template key does not panic in MapIndex.
func mapIndex(value any, k any) reflect.Value {
	valueOf := reflect.ValueOf(value)
	if valueOf.Kind() != reflect.Map || k == nil {
		return reflect.Value{}
	}
	key := reflect.ValueOf(k)
	if valueOf.Type().Key().Kind() == reflect.String {
		if key.Kind() != reflect.String {
			key = reflect.ValueOf(fmt.Sprint(k))
		}
		key = key.Convert(valueOf.Type().Key())
	}
	if !key.Type().AssignableTo(valueOf.Type().Key()) {
		return reflect.Value{}
	}
	return valueOf.MapIndex(key)
}

// sliceNode is used to represent a slice of mutations. When a slice is
// mutated, the result is a slice with the same length as the mutation,
// where each element is the result of mutating the corresponding element.
type sliceNode []Mutation

func (s sliceNode) mutate(ctx context.Context, compilers compilers.Compilers, path *field.Path, value any, bindings apis.Bindings) (any, error) {
	out := make([]any, 0, len(s))
	for i, v := range s {
		var existing any
		if valueOf := reflect.ValueOf(value); valueOf.Kind() == reflect.Slice && i < valueOf.Len() {
			existing = valueOf.Index(i).Interface()
		}
		mutated, err := v.mutate(ctx, compilers, path.Index(i), existing, bindings)
		if err != nil {
			return nil, err
		}
		out = append(out, mutated)
	}
	return out, nil
}

// scalarNode is used to represent a scalar mutation. When a scalar is
// mutated, the result is the scalar itself, after evaluating any
// expression it contains.
type scalarNode struct {
	value any
}

func (s scalarNode) mutate(ctx context.Context, compilers compilers.Compilers, path *field.Path, _ any, bindings apis.Bindings) (any, error) {
	return Evaluate(ctx, compilers, path, s.value, bindings)
}
