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
	case reflect.Slice, reflect.Array:
		// a projection, slice of expressions
		node := sliceNode{}
		valueOf := reflect.ValueOf(mutation)
		for i := 0; i < valueOf.Len(); i++ {
			node = append(node, Parse(ctx, valueOf.Index(i).Interface()))
		}
		return node
	case reflect.Map:
		// a projection, map of expressions
		node := mapNode{}
		iter := reflect.ValueOf(mutation).MapRange()
		for iter.Next() {
			node[iter.Key().Interface()] = Parse(ctx, iter.Value().Interface())
		}
		return node
	default:
		return &scalarNode{mutation}
	}
}

type mapNode map[any]Mutation

func (n mapNode) mutate(ctx context.Context, compilers compilers.Compilers, path *field.Path, value any, bindings apis.Bindings) (any, error) {
	out := map[any]any{}
	for k, v := range n {
		var inner any
		if value != nil {
			mapValue := mapIndex(value, k)
			if mapValue.IsValid() {
				inner = mapValue.Interface()
			}
		}
		mutated, err := v.mutate(ctx, compilers, path.Child(fmt.Sprint(k)), inner, bindings)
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

type sliceNode []Mutation

func (n sliceNode) mutate(ctx context.Context, compilers compilers.Compilers, path *field.Path, value any, bindings apis.Bindings) (any, error) {
	kind := reflectutils.GetKind(value)
	if kind != reflect.Slice && kind != reflect.Array {
		return nil, field.TypeInvalid(path, value, "expected slice or array")
	}
	valueOf := reflect.ValueOf(value)
	out := []any{}
	for i, projection := range n {
		var inner any
		if i < valueOf.Len() {
			inner = valueOf.Index(i).Interface()
		}
		mutated, err := projection.mutate(ctx, compilers, path.Index(i), inner, bindings)
		if err != nil {
			return nil, err
		}
		out = append(out, mutated)
	}
	return out, nil
}

type scalarNode struct {
	rhs any
}

func (n *scalarNode) mutate(ctx context.Context, c compilers.Compilers, path *field.Path, value any, bindings apis.Bindings) (any, error) {
	if n.rhs == nil {
		return value, nil
	}
	return evaluate(ctx, c, path, n.rhs, value, bindings)
}
