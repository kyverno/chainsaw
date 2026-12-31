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

type sliceNode []Mutation

func (s sliceNode) mutate(ctx context.Context, compilers compilers.Compilers, path *field.Path, value any, bindings apis.Bindings) (any, error) {
	var descendants []any
	if value != nil {
		valueOf := reflect.ValueOf(value)
		if valueOf.Kind() == reflect.Slice {
			for i := 0; i < valueOf.Len(); i++ {
				descendants = append(descendants, valueOf.Index(i).Interface())
			}
		}
	}
	var out []any
	for i, node := range s {
		var existing any
		if i < len(descendants) {
			existing = descendants[i]
		}
		mutated, err := node.mutate(ctx, compilers, path.Index(i), existing, bindings)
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

func (s scalarNode) mutate(ctx context.Context, compilers compilers.Compilers, path *field.Path, value any, bindings apis.Bindings) (any, error) {
	if s.rhs == nil {
		return value, nil
	}
	evaluated, err := evaluate(ctx, compilers, path, s.rhs, value, bindings)
	if err != nil {
		return nil, err
	}
	return evaluated, nil
}
