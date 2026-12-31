package templating

import "fmt"

func convertSlice(in any) ([]any, error) {
	data, ok := in.([]any)
	if !ok {
		return nil, nil
	}
	out := []any{}
	for _, v := range data {
		converted, err := convert(v)
		if err != nil {
			return nil, err
		}
		out = append(out, converted)
	}
	return out, nil
}

func convertMap(in any) (map[string]any, error) {
	data, ok := in.(map[any]any)
	if !ok {
		return nil, nil
	}
	out := map[string]any{}
	for k, v := range data {
		key := fmt.Sprint(k)
		if _, exists := out[key]; exists {
			return nil, fmt.Errorf("duplicate key %q after conversion", key)
		}
		converted, err := convert(v)
		if err != nil {
			return nil, err
		}
		out[key] = converted
	}
	return out, nil
}

func convert(in any) (any, error) {
	switch data := in.(type) {
	case []any:
		return convertSlice(data)
	case map[any]any:
		return convertMap(data)
	case map[string]any:
		if data == nil {
			return data, nil
		}
		// Recurse into nested string-key maps, copying them so the
		// caller's map is not mutated, so that any map[any]any values
		// inside are converted too.
		out := make(map[string]any, len(data))
		for k, v := range data {
			converted, err := convert(v)
			if err != nil {
				return nil, err
			}
			out[k] = converted
		}
		return out, nil
	default:
		return in, nil
	}
}
