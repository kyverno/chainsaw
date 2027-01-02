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
		return &scalarNode{rhs: mutation}
	}
}

// mapNode is used to represent a map of mutations. Keys are not necessarily
// strings (for example when decoded from YAML) and are converted later.
type mapNode map[any]Mutation

func (n mapNode) mutate(ctx context.Context, c compilers.Compilers, path *field.Path, value any, bindings apis.Bindings) (any, error) {
	out := map[any]any{}
	for k, projection := range n {
		var inner any
		if value != nil {
			mapValue := mapIndex(value, k)
			if mapValue.IsValid() {
				inner = mapValue.Interface()
			}
		}
		inner, err := projection.mutate(ctx, c, path.Child(fmt.Sprint(k)), inner, bindings)
		if err != nil {
			return nil, err
		}
		out[k] = inner
	}
	return out, nil
}

// mapIndex looks k up in value, which is expected to be a map. When the
// existing map has string keys and k is not a string, the stringified key
// is used, matching the key conversion applied to the mutation result, so
// a non-string template key does not panic in MapIndex.
func mapIndex(value any, k any) reflect.Value {
	valueOf := reflect.ValueOf(value)
	if valueOf.Kind() != reflect.Map {
		return reflect.Value{}
	}
	key := reflect.ValueOf(k)
	if valueOf.Type().Key().Kind() == reflect.String {
		if key.Kind() != reflect.String {
			key = reflect.ValueOf(fmt.Sprint(k))
		}
		key = key.Convert(valueOf.Type().Key())
	}
	if !key.IsValid() || !key.Type().AssignableTo(valueOf.Type().Key()) {
		return reflect.Value{}
	}
	return valueOf.MapIndex(key)
}

// sliceNode is used to represent a slice of mutations. When a slice is
// mutated, the result is a slice with the same length as the mutation,
// where each element is the result of mutating the corresponding element.
type sliceNode []Mutation

func (n sliceNode) mutate(ctx context.Context, c compilers.Compilers, path *field.Path, value any, bindings apis.Bindings) (any, error) {
	if value != nil && reflectutils.GetKind(value) != reflect.Slice && reflectutils.GetKind(value) != reflect.Array {
		return nil, field.TypeInvalid(path, value, "expected a slice or array")
	} else {
		var out []any
		for i := range n {
			var projection any
			if value != nil {
				valueOf := reflect.ValueOf(value)
				if i < valueOf.Len() {
					projection = valueOf.Index(i).Interface()
				}
			}
			inner, err := n[i].mutate(ctx, c, path.Index(i), projection, bindings)
			if err != nil {
				return nil, err
			}
			out = append(out, inner)
		}
		return out, nil
	}
}

// scalarNode is used to represent a scalar mutation. When a scalar is
// mutated, the result is the scalar itself, after evaluating any
// expression it contains.
type scalarNode struct {
	rhs any
}

func (n *scalarNode) mutate(ctx context.Context, c compilers.Compilers, path *field.Path, value any, bindings apis.Bindings) (any, error) {
	rhs := n.rhs
	expression := parseExpression(ctx, rhs)
	if expression != nil {
		// evaluate the expression
		if compiler := c.Compiler(expression.Engine); compiler != nil {
			projected, err := compilers.Execute(expression.Statement, value, bindings, compiler)
			if err != nil {
				return nil, field.InternalError(path, err)
			}
			rhs = projected
		}
	}
	return rhs, nil
}
